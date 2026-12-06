package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	cfg := readEnv()

	mux := http.NewServeMux()
	server(mux)
	addr := fmt.Sprintf("localhost:%d", cfg.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: time.Duration(cfg.TimeOut) * time.Second,
	}

	log.Printf("Server listening on http://%s", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
