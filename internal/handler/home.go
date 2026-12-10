package handler

import (
	_ "embed"
	"net/http"
)

//go:embed web/index.html
var homePage []byte

func (h *Handler) home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(homePage)
}
