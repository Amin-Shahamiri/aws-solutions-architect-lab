package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

func main() {
	summary()
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleRoot)
	mux.HandleFunc("/health", handleHealth)

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	log.Printf("Starting HTTP server on :%s", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func handleRoot(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	fmt.Fprintln(w, "Hello, World!")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

func init() {
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
func summary() {
	log.Println("This is a simple HTTP server written in Go.")
	log.Println("It listens on a specified port (default 8080) and has two endpoints:")
	log.Println("1. '/' - Returns 'Hello, World!'")
	log.Println("2. '/health' - Returns 'ok' for health checks.")
	log.Println("The server has read, write, and idle timeouts configured for better performance.")
}
