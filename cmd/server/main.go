package main

import (
	"log"
	"net/http"

	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/api"
	"github.com/ellen7788/SchemaDrivenDevelopmentDemo/internal/handler"
)

func main() {
	srv, err := api.NewServer(&handler.Handler{})
	if err != nil {
		log.Fatal(err)
	}

	const addr = "127.0.0.1:8080"
	log.Printf("Listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, srv))
}
