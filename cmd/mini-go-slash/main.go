package main

import (
	"flag"
	"log"
	"net"
	"net/http"

	"github.com/mrngls/mini-go-slash/internal/handler"
	"github.com/mrngls/mini-go-slash/internal/links"
	"github.com/mrngls/mini-go-slash/internal/storage"
)

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()
	store := storage.NewMemoryStore()
	service := links.NewService(store)

	if err := service.Create("docs", "https://go.dev/doc/"); err != nil {
		log.Fatal(err)
	}

	h := handler.NewHandler(service)

	listener, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("Mini Go Slash : http://%s", listener.Addr())
	log.Fatal(http.Serve(listener, h.Routes()))
}
