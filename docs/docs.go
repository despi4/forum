// Package docs serves the embedded OpenAPI specification and Swagger UI page.
package docs

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.json
var specification []byte

//go:embed index.html
var swaggerUI []byte

// RegisterRoutes exposes documentation without requiring a session.
func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /openapi.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method != http.MethodHead {
			_, _ = w.Write(specification)
		}
	})
	mux.HandleFunc("GET /docs", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if r.Method != http.MethodHead {
			_, _ = w.Write(swaggerUI)
		}
	})
}
