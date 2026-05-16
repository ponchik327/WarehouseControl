package httptransport

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/wb-go/wbf/logger"

	"github.com/ponchik327/WarehouseControl/internal/domain"
	"github.com/ponchik327/WarehouseControl/internal/service"
)

func NewRouter(h *Handler, auth service.AuthService, log logger.Logger, webDir string) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(requestLogger(log))

	r.Post("/api/login", h.Login)
	r.Get("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Route("/api", func(r chi.Router) {
		r.Use(authMiddleware(auth))
		r.Get("/me", h.Me)

		r.Get("/items", h.ListItems)
		r.Get("/items/{id}", h.GetItem)

		r.With(requireRoles(domain.RoleAdmin, domain.RoleManager)).Post("/items", h.CreateItem)
		r.With(requireRoles(domain.RoleAdmin, domain.RoleManager)).Put("/items/{id}", h.UpdateItem)
		r.With(requireRoles(domain.RoleAdmin)).Delete("/items/{id}", h.DeleteItem)

		r.Get("/history", h.ListHistory)
		r.Get("/history.csv", h.ExportHistoryCSV)
	})

	if webDir != "" {
		fs := http.FileServer(http.Dir(webDir))
		r.Handle("/*", fs)
	}
	return r
}
