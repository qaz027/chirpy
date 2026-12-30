package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("/app/", http.StripPrefix("/app", http.FileServer(http.Dir("."))))
	mux.HandleFunc("/healthz", handlerReadiness)
	server := &http.Server{Addr: ":8080", Handler: mux}

	err := server.ListenAndServe()
	if err != nil {
		log.Fatalf("issue with server setup: %v", err)
	}

}

func handlerReadiness(rw http.ResponseWriter, req *http.Request) {
	rw.Header().Set("Content-Type", "text/plain; charset=utf-8")
	rw.WriteHeader(http.StatusOK)
	_, err := rw.Write([]byte("OK"))
	if err != nil {
		log.Printf("issue with write: %v", err)
	}
}
