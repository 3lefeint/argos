package fetch

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Prices come from the persisted query productDetailPageQuery of the Galaxus
// GraphQL gateway. It is the only query that returns all volume discount tiers.
// Only offers sold by Galaxus itself (offer type RETAIL) are tracked: the query
// asks for the Galaxus offer, and because the gateway falls back to a
// marketplace offer when a product has no Galaxus offer, the offer type of the
// answer is checked as well.
// The gateway runs persisted operations only, addressed by a hash that changes
// when Galaxus changes the query. The current hash is read from the
// __NEXT_DATA__ block of a product page whenever the stored one is rejected.

const (
	galaxusDefaultURL  = "https://www.galaxus.ch"
	pdpOperationName   = "productDetailPageQuery"
	galaxusPortal      = "22"
	galaxusLanguage    = "de-CH"
	galaxusUserAgent   = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:134.0) Gecko/20100101 Firefox/134.0"
	galaxusSectorID    = "U2VjdG9yOjE=" // base64 of "Sector:1"
	galaxusShopOfferID = "406802"       // shop offer id of Galaxus' own retail offers
	retailOfferType    = "RETAIL"
	galaxusHTTPTimeout = 30 * time.Second
)

var (
	errUnknownOperation = errors.New("persisted operation not known to the gateway")

	// ErrNoGalaxusOffer means the product is currently sold by marketplace
	// sellers only; no price is returned for it.
	ErrNoGalaxusOffer = errors.New("no offer sold by Galaxus itself")

	pdpHashMu sync.Mutex
	pdpHash   string

	nextDataRe = regexp.MustCompile(`(?s)<script id="__NEXT_DATA__"[^>]*>(.*?)</script>`)

	galaxusClient = &http.Client{
		Timeout: galaxusHTTPTimeout,
		Transport: &http.Transport{
			ForceAttemptHTTP2: false,
		},
	}
)

type pdpResponse struct {
	Data struct {
		Product *struct {
			DatabaseID int `json:"databaseId"`
			Offer      *struct {
				ShopOfferID   int    `json:"shopOfferId"`
				ShopOfferType string `json:"shopOfferType"`
			} `json:"offer"`
			Price *struct {
				AmountInclusive float64 `json:"amountInclusive"`
			} `json:"price"`
			VolumeDiscountPrices []struct {
				MinAmount int `json:"minAmount"`
				Price     struct {
					AmountInclusive float64 `json:"amountInclusive"`
				} `json:"price"`
			} `json:"volumeDiscountPrices"`
		} `json:"product"`
	} `json:"data"`
	Errors []struct {
		Message    string `json:"message"`
		Extensions struct {
			Code string `json:"code"`
		} `json:"extensions"`
	} `json:"errors"`
}

func galaxusBaseURL() string {
	if u := strings.TrimRight(os.Getenv("GALAXUS_URL"), "/"); u != "" {
		return u
	}
	return galaxusDefaultURL
}

// GraphReq_price returns the price for quantity 1 and every volume discount
// tier (keyed by minimum quantity) of the offer Galaxus sells itself. Products
// without such an offer give an error wrapping ErrNoGalaxusOffer.
func GraphReq_price(productId int) (state bool, prices map[int]float64, err error) {
	base := galaxusBaseURL()

	hash, err := currentPDPHash(base, productId, false)
	if err != nil {
		return false, nil, err
	}

	res, err := queryPDP(base, hash, productId)
	if errors.Is(err, errUnknownOperation) {
		if hash, err = currentPDPHash(base, productId, true); err != nil {
			return false, nil, err
		}
		res, err = queryPDP(base, hash, productId)
	}
	if err != nil {
		return false, nil, err
	}

	p := res.Data.Product
	if p == nil {
		return false, nil, fmt.Errorf("product %d not found", productId)
	}
	if p.Offer == nil || p.Offer.ShopOfferType != retailOfferType {
		return false, nil, fmt.Errorf("product %d: %w", productId, ErrNoGalaxusOffer)
	}
	if p.Price == nil {
		return false, nil, fmt.Errorf("product %d has no price", productId)
	}

	prices = make(map[int]float64, 1+len(p.VolumeDiscountPrices))
	prices[1] = p.Price.AmountInclusive
	for _, vdp := range p.VolumeDiscountPrices {
		prices[vdp.MinAmount] = vdp.Price.AmountInclusive
	}

	return true, prices, nil
}

func productSlug(productId int) string {
	// The gateway resolves any slug that ends in the product id.
	return fmt.Sprintf("/de/s1/product/x-%d", productId)
}

func queryPDP(base, hash string, productId int) (*pdpResponse, error) {
	slug := productSlug(productId)
	payload, err := json.Marshal(map[string]interface{}{
		"variables": map[string]interface{}{
			"slug":                                 slug,
			"path":                                 slug,
			"offer":                                map[string]string{"id": galaxusShopOfferID, "type": retailOfferType},
			"shopArea":                             "RETAIL",
			"sectorId":                             galaxusSectorID,
			"tagIds":                               []int{},
			"olderThan3MonthTimestamp":             time.Now().UTC().AddDate(0, -3, 0).Format(time.RFC3339),
			"isSSR":                                false,
			"hasTrustLevelLowAndIsNotEProcurement": false,
			"zipCodeInput":                         nil,
		},
	})
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request data: %v", err)
	}

	url := fmt.Sprintf("%s/graphql/o/%s/%s", base, hash, pdpOperationName)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %v", err)
	}
	setGalaxusHeaders(req, base)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/graphql-response+json, application/json")
	req.Header.Set("X-Dg-Portal", galaxusPortal)
	req.Header.Set("X-Dg-Language", galaxusLanguage)

	res, err := galaxusClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to perform request: %v", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	var out pdpResponse
	jsonErr := json.Unmarshal(body, &out)
	for _, e := range out.Errors {
		if e.Extensions.Code == "HC0020" {
			return nil, errUnknownOperation
		}
	}
	if res.StatusCode == http.StatusNotFound {
		return nil, errUnknownOperation
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("received non-200 response: %d, body: %s", res.StatusCode, truncate(body, 500))
	}
	if jsonErr != nil {
		return nil, fmt.Errorf("failed to unmarshal response data: %v", jsonErr)
	}
	if len(out.Errors) > 0 && out.Data.Product == nil {
		return nil, fmt.Errorf("graphql error: %s", out.Errors[0].Message)
	}
	return &out, nil
}

// currentPDPHash returns the stored hash of productDetailPageQuery, or reads
// it from a product page when none is stored or refresh is set.
func currentPDPHash(base string, productId int, refresh bool) (string, error) {
	pdpHashMu.Lock()
	defer pdpHashMu.Unlock()

	if pdpHash != "" && !refresh {
		return pdpHash, nil
	}
	hash, err := discoverPDPHash(base, productId)
	if err != nil {
		return "", fmt.Errorf("failed to read the %s hash: %w", pdpOperationName, err)
	}
	pdpHash = hash
	return hash, nil
}

func discoverPDPHash(base string, productId int) (string, error) {
	req, err := http.NewRequest("GET", base+productSlug(productId), nil)
	if err != nil {
		return "", err
	}
	setGalaxusHeaders(req, base)
	req.Header.Set("Accept", "text/html")

	res, err := galaxusClient.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("product page answered %d", res.StatusCode)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return "", err
	}

	m := nextDataRe.FindSubmatch(body)
	if m == nil {
		return "", errors.New("no __NEXT_DATA__ block in the product page")
	}
	var next struct {
		Props struct {
			PageProps struct {
				PreloadedQuery struct {
					Params struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					} `json:"params"`
				} `json:"preloadedQuery"`
			} `json:"pageProps"`
		} `json:"props"`
	}
	if err := json.Unmarshal(m[1], &next); err != nil {
		return "", fmt.Errorf("failed to parse __NEXT_DATA__: %v", err)
	}
	params := next.Props.PageProps.PreloadedQuery.Params
	if params.Name != pdpOperationName || params.ID == "" {
		return "", fmt.Errorf("product page holds no %s (found %q)", pdpOperationName, params.Name)
	}
	return params.ID, nil
}

func setGalaxusHeaders(req *http.Request, base string) {
	req.Header.Set("User-Agent", galaxusUserAgent)
	req.Header.Set("Origin", base)
	req.Header.Set("Referer", base+"/")
	req.Header.Set("Accept-Language", "de-CH,de;q=0.9,en;q=0.5")
}

func truncate(b []byte, n int) string {
	if len(b) > n {
		return string(b[:n]) + "..."
	}
	return string(b)
}
