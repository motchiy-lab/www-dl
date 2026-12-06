package main

import (
	"net/http"
)

func server(mux *http.ServeMux) {
	limiter := newIPRateLimiter(requestsPerSecond, requestBurst, maxTrackedClients)
	handler := limitRequests(http.HandlerFunc(ytdlpHandler), limiter, maxConcurrentRequests)
	mux.Handle("/ytdlp", handler)
}
