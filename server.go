package main

import (
	"net/http"
)

func server(mux *http.ServeMux) {
	mux.HandleFunc("/ytdlp", ytdlpHandler)
}
