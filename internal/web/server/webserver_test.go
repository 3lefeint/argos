package web

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"sort"
	"strings"
	"testing"

	"argos/api"

	"github.com/gorilla/mux"
	"gopkg.in/yaml.v3"
)

// TestSpecMatchesRoutes fails when a route is added, removed or changed without updating the OpenAPI document.
func TestSpecMatchesRoutes(t *testing.T) {
	r := mux.NewRouter()
	registerRoutes(r, nil)

	pathVar := regexp.MustCompile(`\{(\w+):[^}]*\}`)
	routes := map[string]bool{}
	err := r.Walk(func(route *mux.Route, _ *mux.Router, _ []*mux.Route) error {
		tpl, err := route.GetPathTemplate()
		if err != nil {
			return err
		}
		methods, _ := route.GetMethods()
		for _, m := range methods {
			if m != http.MethodOptions {
				routes[strings.ToLower(m)+" "+pathVar.ReplaceAllString(tpl, "{$1}")] = true
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	var doc struct {
		Paths map[string]map[string]any `yaml:"paths"`
	}
	if err := yaml.Unmarshal(api.Spec(), &doc); err != nil {
		t.Fatalf("parse spec: %v", err)
	}
	documented := map[string]bool{}
	for path, ops := range doc.Paths {
		for m := range ops {
			documented[m+" "+path] = true
		}
	}

	if diff := difference(routes, documented); len(diff) > 0 {
		t.Errorf("routes missing in the spec: %v", diff)
	}
	if diff := difference(documented, routes); len(diff) > 0 {
		t.Errorf("spec entries without a route: %v", diff)
	}
}

func difference(a, b map[string]bool) []string {
	var out []string
	for k := range a {
		if !b[k] {
			out = append(out, k)
		}
	}
	sort.Strings(out)
	return out
}

func TestRateLimit(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	h := rateLimit(2, ok)

	get := func(path, addr string) int {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.RemoteAddr = addr
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}

	for i, want := range []int{200, 200, 429, 429} {
		if got := get("/api/v1/scrape/status", "10.0.0.1:1000"); got != want {
			t.Errorf("request %d: got %d, want %d", i+1, got, want)
		}
	}
	if got := get("/api/v1/scrape/status", "10.0.0.2:1000"); got != 200 {
		t.Errorf("other IP: got %d, want 200", got)
	}
	for i := 0; i < 5; i++ {
		if got := get("/healthz", "10.0.0.1:1000"); got != 200 {
			t.Errorf("/healthz request %d: got %d, want 200", i+1, got)
		}
	}
}
