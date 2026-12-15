package grafana

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type Config struct {
	GrafanaURL    string
	GrafanaToken  string
	FolderUID     string
	PostgresDSUID string
	OrgID         int
}

func LoadConfig() Config {
	return Config{
		GrafanaURL:    os.Getenv("GRAFANA_URL"),
		GrafanaToken:  os.Getenv("GRAFANA_TOKEN"),
		FolderUID:     os.Getenv("GRAFANA_FOLDER_UID"),
		PostgresDSUID: os.Getenv("GRAFANA_PG_DS_UID"),
		OrgID:         1,
	}
}

func CreatePriceAlert(
	productName string,
	alertFolderName string,
	qty int,
) error {

	cfg := LoadConfig()

	payload := buildAlertPayload(
		cfg,
		productName,
		alertFolderName,
		qty,
	)

	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal alert payload failed: %w", err)
	}

	req, err := http.NewRequest(
		http.MethodPost,
		cfg.GrafanaURL+"/api/v1/provisioning/alert-rules",
		bytes.NewBuffer(body),
	)
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+cfg.GrafanaToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Disable-Provenance", "true")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf(
			"grafana alert creation failed: %d — %s",
			resp.StatusCode,
			string(b),
		)
	}

	return nil
}

func buildAlertPayload(
	cfg Config,
	product string,
	group string,
	qty int,
) map[string]interface{} {

	return map[string]interface{}{
		"title":        product,
		"ruleGroup":    group,
		"folderUID":    cfg.FolderUID,
		"noDataState":  "NoData",
		"execErrState": "Error",
		"for":          "0s",
		"orgId":        cfg.OrgID,
		"condition":    "DIFF",
		"annotations": map[string]interface{}{
			"summary": fmt.Sprintf("Price changed for %s", product),
		},
		"labels": map[string]interface{}{
			"source": "argos",
		},
		"data": []interface{}{
			sqlPriceDiff(cfg, product, qty),
			sqlPrice(cfg, product, qty),
			exprReduce("DIFF", "PRICE_DIFF"),
			exprCurrentPrice("CURRENT_PRICE", "PRICE"),
		},
	}
}

func sqlPriceDiff(cfg Config, product string, qty int) map[string]interface{} {
	m := baseData("PRICE_DIFF", cfg.PostgresDSUID, 7200, 0)

	m["model"] = map[string]interface{}{
		"refId":    "PRICE_DIFF",
		"format":   "time_series",
		"rawQuery": true,
		"rawSql": fmt.Sprintf(`SELECT
	time,
	price - LAG(price) OVER (ORDER BY time) AS diff
FROM prices
WHERE product = '%s'
	AND qty = %d
	AND $__timeFilter(time)
		`, product, qty),
		"datasource": map[string]interface{}{
			"type": "postgres",
			"uid":  cfg.PostgresDSUID,
		},
	}

	return m
}

func sqlPrice(cfg Config, product string, qty int) map[string]interface{} {
	m := baseData("PRICE", cfg.PostgresDSUID, 3900, 0)

	m["model"] = map[string]interface{}{
		"refId":    "PRICE",
		"format":   "time_series",
		"rawQuery": true,
		"rawSql": fmt.Sprintf(`
SELECT
  time,
  price
FROM prices
WHERE product = '%s'
  AND qty = %d
  AND $__timeFilter(time)
ORDER BY time DESC
LIMIT 1
`, product, qty),
		"datasource": map[string]interface{}{
			"type": "postgres",
			"uid":  cfg.PostgresDSUID,
		},
	}

	return m
}

func baseData(refId, dsUid string, from, to int) map[string]interface{} {
	return map[string]interface{}{
		"refId": refId,
		"relativeTimeRange": map[string]int{
			"from": from,
			"to":   to,
		},
		"datasourceUid": dsUid,
	}
}

func exprCurrentPrice(refId, input string) map[string]interface{} {
	m := baseData(refId, "__expr__", 3900, 0)

	m["model"] = map[string]interface{}{
		"type":       "reduce",
		"expression": input,
		"reducer":    "last",
		"refId":      refId,
		"datasource": map[string]interface{}{
			"type": "__expr__",
			"uid":  "__expr__",
		},
	}

	return m
}

func exprReduce(refId, input string) map[string]interface{} {
	m := baseData(refId, "__expr__", 3900, 0)

	m["model"] = map[string]interface{}{
		"type":       "reduce",
		"expression": input,
		"reducer":    "last",
		"refId":      refId,
		"datasource": map[string]interface{}{
			"type": "__expr__",
			"uid":  "__expr__",
		},
	}

	return m
}
