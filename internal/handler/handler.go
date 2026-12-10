package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/mrngls/mini-go-slash/internal/links"
)

type LinkService interface {
	Resolve(alias string) (string, error)
	Get(alias string) (links.Link, error)
	Create(alias, destination string) error
	List() ([]links.Link, error)
	Update(alias, destination string) error
	Delete(alias string) error
}

type Handler struct {
	links LinkService
}

func NewHandler(links LinkService) *Handler {
	return &Handler{links: links}
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()
	frontend := embeddedFrontend()

	r.Get("/{alias}", h.redirect)
	r.Post("/api/links/{alias}", h.create)
	r.Get("/api/links", h.list)
	r.Get("/api/links/{alias}", h.get)
	r.Put("/api/links/{alias}", h.update)
	r.Delete("/api/links/{alias}", h.delete)
	r.Get("/", frontend.ServeHTTP)
	r.Get("/assets/*", frontend.ServeHTTP)

	return r
}

func (h *Handler) redirect(w http.ResponseWriter, r *http.Request) {
	alias := r.PathValue("alias")
	destination, err := h.links.Resolve(alias)
	if err != nil {
		writeLinkError(w, err)
		return
	}

	http.Redirect(w, r, destination, http.StatusFound)

}

var ErrInvalidJSON = errors.New("bad request")

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	alias := r.PathValue("alias")
	var input createLinkRequest

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeLinkError(w, ErrInvalidJSON)
		return
	}

	if err := h.links.Create(alias, input.URL); err != nil {
		writeLinkError(w, err)
		return
	}
	w.WriteHeader(http.StatusCreated)
}

func (h *Handler) update(w http.ResponseWriter, r *http.Request) {
	alias := r.PathValue("alias")

	var input createLinkRequest

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeLinkError(w, ErrInvalidJSON)
		return
	}

	if err := h.links.Update(alias, input.URL); err != nil {
		writeLinkError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) delete(w http.ResponseWriter, r *http.Request) {
	alias := r.PathValue("alias")

	if err := h.links.Delete(alias); err != nil {
		writeLinkError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	items, err := h.links.List()
	if err != nil {
		writeLinkError(w, err)
		return
	}
	linkResponseItems := make([]linkResponse, 0, len(items))
	for _, link := range items {
		linkResponseItems = append(linkResponseItems, toLinkResponse(link))
	}
	writeJSON(w, linkResponseItems)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	alias := r.PathValue("alias")
	link, err := h.links.Get(alias)
	if err != nil {
		writeLinkError(w, err)
		return
	}
	writeJSON(w, toLinkResponse(link))
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("write JSON response: %v", err)
	}
}
