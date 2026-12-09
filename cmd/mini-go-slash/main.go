package main

import (
	"log"
	"net/http"

	"github.com/mrngls/mini-go-slash/internal/handler"
	"github.com/mrngls/mini-go-slash/internal/links"
)

func main() {
	store := links.NewMemoryStore()
	service := links.NewService(store)

	if err := service.Create("docs", "https://go.dev/doc/"); err != nil {
		log.Fatal(err)
	}

	h := handler.NewHandler(service)

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", h.Routes()))
}
