// Command devserver runs the /api/check function on your own computer, so
// local development needs no Vercel account. Vercel does not use this file.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	handler "softcheck/api"
)

// main serves the same handler Vercel runs, on 127.0.0.1 only. The Vite dev
// server forwards /api requests here. Set API_PORT to use another port.
func main() {
	port := os.Getenv("API_PORT")
	if port == "" {
		port = "8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/check", handler.Handler)
	server := &http.Server{
		Addr:              "127.0.0.1:" + port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API listening on http://%s/api/check", server.Addr)
	log.Fatal(server.ListenAndServe())
}
