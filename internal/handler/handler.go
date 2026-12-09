package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type LinkService interface {
	Resolve(alias string) (string, error)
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
