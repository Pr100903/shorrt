package api
import (
	"github.com/go-chi/chi/v5"
	"shortner/store" // Adjust 'go-url-shortener' to your module name
)
type Handler struct {
	Store *store.Store
}
func RegisterRoutes(r *chi.Mux, s *store.Store) {
	// Create a new Handler struct, injecting the database store
	h := &Handler{
		Store: s,
	}
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/user", h.CreateUser)       // POST /api/v1/user
		r.Post("/shorten", h.CreateShortURL) // POST /api/v1/shorten
	})
	r.Get("/{shortCode}", h.Redirect) // GET /aB1xY9
}