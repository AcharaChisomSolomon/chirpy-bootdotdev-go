package main

import (
	"log"
	"net/http"
)

func main() {
	port         := "8080"
	filepathRoot := "."

	mux := &http.ServeMux{}
	mux.Handle("/", http.FileServer(http.Dir(filepathRoot)))
	mux.Handle("/assets/logo.png", http.FileServer(http.Dir(filepathRoot)))

	server := &http.Server{
		Handler: mux,
		Addr:    ":" + port,
	}

	log.Printf("Serving files from %s on port: %s\n", filepathRoot, port)
	log.Fatal(server.ListenAndServe())
}
