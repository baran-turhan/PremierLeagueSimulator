package handler

import "net/http"

// RouteRegistrar defines a handler component capable of registering its routes.
type RouteRegistrar interface {
	RegisterRoutes(mux *http.ServeMux)
}

// NewRouter wires all route registrars into a single HTTP handler.
func NewRouter(registrars ...RouteRegistrar) http.Handler {
	mux := http.NewServeMux()

	for _, registrar := range registrars {
		registrar.RegisterRoutes(mux)
	}

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	return loggingMiddleware(mux)
}

func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
