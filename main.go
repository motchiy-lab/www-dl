package main

import (
	"crypto/tls"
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

	if cfg.Debug {
		log.Printf("Debug mode server listening on http://%s", addr)
		if err := srv.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
		return
	}

	if cfg.CertFile == "" || cfg.KeyFile == "" {
		log.Fatal("SSL_CERT_FILE and SSL_KEY_FILE are required when DEBUG is false")
	}

	cert, err := tls.LoadX509KeyPair(cfg.CertFile, cfg.KeyFile)
	if err != nil {
		log.Fatalf("Failed to load tls key pair: %v", err)
	}
	srv.TLSConfig = &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	}
	log.Printf("HTTPS server listening on https://%s", addr)
	if err := srv.ListenAndServeTLS("", ""); err != nil {
		log.Fatal(err)
	}
}
