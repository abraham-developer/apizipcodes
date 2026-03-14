package handler

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/go-chi/chi/v5"
)

//go:embed swagger-ui.html
var swaggerUI []byte

//go:embed api/openapi.yaml
var openapiSpec []byte

//go:embed static
var staticFiles embed.FS

// RegisterDocs monta las rutas de documentación en el router dado.
//
//	GET  /docs          → Swagger UI
//	GET  /docs/openapi.yaml → spec OpenAPI 3.0
//	GET  /docs/static/* → assets (JS, CSS) embebidos en el binario
func RegisterDocs(r chi.Router) {
	staticFS, _ := fs.Sub(staticFiles, "static")
	fileServer := http.FileServer(http.FS(staticFS))

	r.Get("/docs", docsUI)
	r.Get("/docs/openapi.yaml", docsSpec)
	r.Handle("/docs/static/*", http.StripPrefix("/docs/static/", fileServer))
}

func docsUI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(swaggerUI)
}

func docsSpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml; charset=utf-8")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(openapiSpec)
}
