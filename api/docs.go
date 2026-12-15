// Package api holds the OpenAPI specification of the HTTP API and the page that shows it.
package api

import (
	_ "embed"
	"net/http"
)

//go:embed openapi-spec/openapi.yml
var spec []byte

const docsPage = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Argos API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>SwaggerUIBundle({url: "/api/openapi.yml", dom_id: "#swagger-ui"});</script>
</body>
</html>
`

// Spec returns the OpenAPI document.
func Spec() []byte { return spec }

// SpecHandler serves the OpenAPI document.
func SpecHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	_, _ = w.Write(spec)
}

// DocsHandler serves a Swagger UI page for the OpenAPI document.
func DocsHandler(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(docsPage))
}
