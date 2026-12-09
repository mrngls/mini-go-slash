package handler

import "net/http"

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
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{alias}", h.redirect)
	return mux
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
