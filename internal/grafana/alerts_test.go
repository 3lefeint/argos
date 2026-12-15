package grafana

import (
	"strings"
	"testing"
)

func testConfig() Config {
	return Config{
		GrafanaURL:    "http://grafana:3000",
		GrafanaToken:  "test-token",
		FolderUID:     "folder-uid",
		PostgresDSUID: "pg-ds-uid",
		OrgID:         1,
	}
}

func TestBuildAlertPayload_Structure(t *testing.T) {
	cfg := testConfig()
	payload := buildAlertPayload(cfg, "Test Product", "Galaxus", 2)

	if payload["title"] != "Test Product" {
		t.Errorf("title = %q, want %q", payload["title"], "Test Product")
	}
	if payload["ruleGroup"] != "Galaxus" {
		t.Errorf("ruleGroup = %q, want %q", payload["ruleGroup"], "Galaxus")
	}
	if payload["condition"] != "DIFF" {
		t.Errorf("condition = %q, want %q", payload["condition"], "DIFF")
	}
	if payload["folderUID"] != cfg.FolderUID {
		t.Errorf("folderUID = %q, want %q", payload["folderUID"], cfg.FolderUID)
	}

	data, ok := payload["data"].([]interface{})
	if !ok {
		t.Fatal("data field is not []interface{}")
	}
	if len(data) != 4 {
		t.Errorf("data has %d entries, want 4", len(data))
	}
}

func TestSQLPriceDiff_ContainsProductAndQty(t *testing.T) {
	cfg := testConfig()
	result := sqlPriceDiff(cfg, "My Product", 3)

	model, ok := result["model"].(map[string]interface{})
	if !ok {
		t.Fatal("model field missing or wrong type")
	}
	sql, ok := model["rawSql"].(string)
	if !ok {
		t.Fatal("rawSql field missing or wrong type")
	}
	if !strings.Contains(sql, "My Product") {
		t.Errorf("rawSql does not contain product name: %s", sql)
	}
	if !strings.Contains(sql, "3") {
		t.Errorf("rawSql does not contain qty=3: %s", sql)
	}
	if result["refId"] != "PRICE_DIFF" {
		t.Errorf("refId = %q, want %q", result["refId"], "PRICE_DIFF")
	}
}

func TestSQLPrice_ContainsProductAndQty(t *testing.T) {
	cfg := testConfig()
	result := sqlPrice(cfg, "My Product", 1)

	model, ok := result["model"].(map[string]interface{})
	if !ok {
		t.Fatal("model field missing or wrong type")
	}
	sql, ok := model["rawSql"].(string)
	if !ok {
		t.Fatal("rawSql field missing or wrong type")
	}
	if !strings.Contains(sql, "My Product") {
		t.Errorf("rawSql does not contain product name: %s", sql)
	}
	if result["refId"] != "PRICE" {
		t.Errorf("refId = %q, want %q", result["refId"], "PRICE")
	}
}
