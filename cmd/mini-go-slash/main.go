package main

import (
	"flag"
	"log"
	"net/http"

	"github.com/mrngls/mini-go-slash/internal/handler"
	"github.com/mrngls/mini-go-slash/internal/links"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()
	store := links.NewMemoryStore()
	service := links.NewService(store)

	if err := service.Create("docs", "https://go.dev/doc/"); err != nil {
		log.Fatal(err)
	}

	h := handler.NewHandler(service)

	log.Fatal(http.ListenAndServe(*addr, h.Routes()))
}
