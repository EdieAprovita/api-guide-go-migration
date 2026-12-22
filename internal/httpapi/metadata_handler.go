package httpapi

import (
	_ "embed"
	"net/http"
)

//go:embed openapi.yaml
var openAPISpec []byte

const apiDocsHTML = `<!doctype html><html lang="en"><head><meta charset="utf-8"><title>API Guide Go</title></head><body><h1>API Guide Go</h1><p><a href="/api-docs/openapi.yaml">OpenAPI specification</a></p></body></html>`

func (h *Handler) apiRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		writeError(w, http.StatusNotFound, "route not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"message": "Vegan Guide API",
		"version": "v1",
		"endpoints": map[string]string{
			"health": "/health",
			"api":    "/api/v1",
			"docs":   "/api-docs",
		},
	})
}

func (h *Handler) apiDocs(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/api-docs":
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(apiDocsHTML))
	case "/api-docs/openapi.yaml":
		w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(openAPISpec)
	default:
		writeError(w, http.StatusNotFound, "route not found")
	}
}

func (h *Handler) apiVersion(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("API running"))
}
