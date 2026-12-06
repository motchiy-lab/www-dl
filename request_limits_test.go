package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestIPRateLimiterBurstAndRefill(t *testing.T) {
	limiter := newIPRateLimiter(1, 2, 10)
	now := time.Now()

	for i := 0; i < 2; i++ {
		if !limiter.allow("192.0.2.1:1234", now) {
			t.Fatalf("request %d in burst was rejected", i+1)
		}
	}
	if limiter.allow("192.0.2.1:5678", now) {
		t.Fatal("request beyond burst was allowed")
	}
	if !limiter.allow("192.0.2.2:1234", now) {
		t.Fatal("request from a different IP was rejected")
	}
	if !limiter.allow("192.0.2.1:1234", now.Add(time.Second)) {
		t.Fatal("request was not allowed after a token refilled")
	}
}

func TestIPRateLimiterBoundsClientState(t *testing.T) {
	limiter := newIPRateLimiter(1, 1, 1)
	now := time.Now()

	if !limiter.allow("192.0.2.1:1234", now) {
		t.Fatal("first client was rejected")
	}
	if limiter.allow("192.0.2.2:1234", now) {
		t.Fatal("client was allowed after the tracking limit was reached")
	}
	if !limiter.allow("192.0.2.2:1234", now.Add(clientStateTTL)) {
		t.Fatal("client was rejected after idle state expired")
	}
}

func TestLimitRequestsRejectsWhenConcurrencyIsFull(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		close(entered)
		<-release
	})
	limited := limitRequests(handler, newIPRateLimiter(1, 10, 10), 1)

	firstDone := make(chan struct{})
	go func() {
		limited.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/ytdlp", nil))
		close(firstDone)
	}()
	<-entered

	secondRequest := httptest.NewRequest(http.MethodGet, "/ytdlp", nil)
	secondRequest.RemoteAddr = "192.0.2.2:1234"
	secondResponse := httptest.NewRecorder()
	limited.ServeHTTP(secondResponse, secondRequest)
	if secondResponse.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want %d", secondResponse.Code, http.StatusServiceUnavailable)
	}
	if got := secondResponse.Header().Get("Retry-After"); got != "1" {
		t.Fatalf("Retry-After = %q, want %q", got, "1")
	}

	close(release)
	<-firstDone
}

func TestLimitRequestsReturnsTooManyRequests(t *testing.T) {
	limited := limitRequests(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), newIPRateLimiter(1, 1, 10), 1)

	for i := 0; i < 2; i++ {
		response := httptest.NewRecorder()
		limited.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/ytdlp", nil))
		if i == 0 && response.Code != http.StatusOK {
			t.Fatalf("first response status = %d, want %d", response.Code, http.StatusOK)
		}
		if i == 1 && response.Code != http.StatusTooManyRequests {
			t.Fatalf("second response status = %d, want %d", response.Code, http.StatusTooManyRequests)
		}
	}
}
