package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	store := NewStore()

	mux.HandleFunc("GET /healthz", HealthHandler)
	mux.HandleFunc("GET /kv/{key}", store.GetHandler)
	mux.HandleFunc("PUT /kv/{key}", store.PutHandler)
	mux.HandleFunc("DELETE /kv/{key}", store.DeleteHandler)

	addr := fmt.Sprintf(":%s", port)
	log.Printf("listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
