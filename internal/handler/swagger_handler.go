package handler

import (
	_ "embed"
	"net/http"

	httpSwagger "github.com/swaggo/http-swagger/v2"
)

// swaggerSpecYAML contains the OpenAPI definition served to Swagger UI.
//
//go:embed swagger/openapi.yaml
var swaggerSpecYAML []byte

// SwaggerHTTPHandler serves OpenAPI and Swagger UI routes.
type SwaggerHTTPHandler struct{}

// NewSwaggerHTTPHandler creates a Swagger HTTP handler instance.
func NewSwaggerHTTPHandler() *SwaggerHTTPHandler {
	return &SwaggerHTTPHandler{}
}

// RegisterRoutes registers Swagger UI and OpenAPI document routes.
func (h *SwaggerHTTPHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("GET /swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/openapi.yaml"),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DeepLinking(true),
	))

	mux.HandleFunc("GET /swagger/openapi.yaml", h.getOpenAPISpec)
}

func (h *SwaggerHTTPHandler) getOpenAPISpec(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(swaggerSpecYAML)
}
