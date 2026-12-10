package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type LinkService interface {
	Resolve(alias string) (string, error)
	Create(alias, destination string) error
}

type Handler struct {
	links LinkService
}

func NewHandler(links LinkService) *Handler {
	return &Handler{links: links}
}

func (h *Handler) Routes() http.Handler {
	r := chi.NewRouter()

	r.Get("/{alias}", h.redirect)
	r.Post("/api/links/{alias}", h.create)
	r.Get("/", h.home)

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

type createLinkRequest struct {
	URL string `json:"url"`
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
