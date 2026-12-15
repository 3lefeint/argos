package fetch

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

// fakeGalaxus serves a product page that names currentHash and a gateway that
// only knows currentHash.
func fakeGalaxus(t *testing.T, currentHash string, pageHits, gatewayHits *int32) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/de/s1/product/"):
			atomic.AddInt32(pageHits, 1)
			fmt.Fprintf(w, `<html><body><script id="__NEXT_DATA__" type="application/json">`+
				`{"props":{"pageProps":{"preloadedQuery":{"params":{"id":%q,"name":"productDetailPageQuery"}}}}}`+
				`</script></body></html>`, currentHash)
		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/graphql/o/"):
			atomic.AddInt32(gatewayHits, 1)
			if r.Header.Get("X-Dg-Portal") == "" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			parts := strings.Split(r.URL.Path, "/")
			if parts[3] != currentHash || parts[4] != "productDetailPageQuery" {
				w.WriteHeader(http.StatusBadRequest)
				io.WriteString(w, `{"errors":[{"message":"The specified persisted operation key is invalid.","extensions":{"code":"HC0020"}}]}`)
				return
			}
			var body struct {
				Variables map[string]interface{} `json:"variables"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Fatalf("bad request body: %v", err)
			}
			offer, _ := body.Variables["offer"].(map[string]interface{})
			if offer["id"] != "406802" || offer["type"] != "RETAIL" {
				t.Errorf("offer variable = %v, want the Galaxus retail offer", body.Variables["offer"])
			}
			switch body.Variables["slug"] {
			case "/de/s1/product/x-5829175":
				io.WriteString(w, `{"data":{"product":{"databaseId":5829175,"offer":{"shopOfferId":406802,"shopOfferType":"RETAIL"},"price":{"amountInclusive":7.90},`+
					`"volumeDiscountPrices":[{"minAmount":2,"price":{"amountInclusive":7.30}},`+
					`{"minAmount":3,"price":{"amountInclusive":7.00}},{"minAmount":4,"price":{"amountInclusive":6.70}}]}}}`)
			case "/de/s1/product/x-23967061":
				// No Galaxus offer: the gateway falls back to a marketplace offer.
				io.WriteString(w, `{"data":{"product":{"databaseId":23967061,"offer":{"shopOfferId":9999,"shopOfferType":"MARKETPLACE"},"price":{"amountInclusive":26.95},"volumeDiscountPrices":[]}}}`)
			default:
				io.WriteString(w, `{"data":{"product":null}}`)
			}
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func resetHash(h string) {
	pdpHashMu.Lock()
	pdpHash = h
	pdpHashMu.Unlock()
}

func TestGraphReqPriceAllTiers(t *testing.T) {
	var pageHits, gatewayHits int32
	srv := fakeGalaxus(t, "hash-a", &pageHits, &gatewayHits)
	defer srv.Close()
	t.Setenv("GALAXUS_URL", srv.URL)
	resetHash("")

	ok, prices, err := GraphReq_price(5829175)
	if err != nil || !ok {
		t.Fatalf("GraphReq_price: ok=%v err=%v", ok, err)
	}
	want := map[int]float64{1: 7.90, 2: 7.30, 3: 7.00, 4: 6.70}
	if len(prices) != len(want) {
		t.Fatalf("prices = %v, want %v", prices, want)
	}
	for q, p := range want {
		if prices[q] != p {
			t.Errorf("prices[%d] = %v, want %v", q, prices[q], p)
		}
	}
	if pageHits != 1 {
		t.Errorf("product page read %d times, want 1", pageHits)
	}

	// The stored hash is reused.
	if _, _, err := GraphReq_price(5829175); err != nil {
		t.Fatal(err)
	}
	if pageHits != 1 {
		t.Errorf("product page read %d times after second call, want 1", pageHits)
	}
}

func TestGraphReqPriceRefreshesStaleHash(t *testing.T) {
	var pageHits, gatewayHits int32
	srv := fakeGalaxus(t, "hash-new", &pageHits, &gatewayHits)
	defer srv.Close()
	t.Setenv("GALAXUS_URL", srv.URL)
	resetHash("hash-old")

	ok, prices, err := GraphReq_price(5829175)
	if err != nil || !ok {
		t.Fatalf("GraphReq_price: ok=%v err=%v", ok, err)
	}
	if prices[1] != 7.90 {
		t.Errorf("prices[1] = %v, want 7.90", prices[1])
	}
	if pageHits != 1 || gatewayHits != 2 {
		t.Errorf("page hits %d, gateway hits %d; want 1 and 2", pageHits, gatewayHits)
	}
}

func TestGraphReqPriceUnknownProduct(t *testing.T) {
	var pageHits, gatewayHits int32
	srv := fakeGalaxus(t, "hash-a", &pageHits, &gatewayHits)
	defer srv.Close()
	t.Setenv("GALAXUS_URL", srv.URL)
	resetHash("hash-a")

	ok, _, err := GraphReq_price(1)
	if ok || err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("ok=%v err=%v, want a not-found error", ok, err)
	}
}

func TestGraphReqPriceSkipsMarketplaceOnlyProduct(t *testing.T) {
	var pageHits, gatewayHits int32
	srv := fakeGalaxus(t, "hash-a", &pageHits, &gatewayHits)
	defer srv.Close()
	t.Setenv("GALAXUS_URL", srv.URL)
	resetHash("hash-a")

	ok, prices, err := GraphReq_price(23967061)
	if ok || prices != nil || !errors.Is(err, ErrNoGalaxusOffer) {
		t.Fatalf("ok=%v prices=%v err=%v, want ErrNoGalaxusOffer and no prices", ok, prices, err)
	}
}
