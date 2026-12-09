package handler

import (
	"errors"
	"net/http"

	"github.com/mrngls/mini-go-slash/internal/links"
)

func writeLinkError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, links.ErrInvalidAlias):
		http.Error(w, "invalid alias", http.StatusBadRequest)

	case errors.Is(err, links.ErrInvalidDestination):
		http.Error(w, "invalid destination", http.StatusBadRequest)

	case errors.Is(err, links.ErrAliasAlreadyUsed):
		http.Error(w, "alias already used", http.StatusConflict)

	case errors.Is(err, links.ErrLinkNotFound):
		http.Error(w, "link not found", http.StatusNotFound)

	case errors.Is(err, ErrInvalidJSON):
		http.Error(w, "invalid json", http.StatusBadRequest)

	default:
		// log.Printf("unexpected error: %v", err)
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}
