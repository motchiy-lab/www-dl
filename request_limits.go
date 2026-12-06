package main

import (
	"net"
	"net/http"
	"sync"
	"time"
)

const (
	requestsPerSecond     = 1.0
	requestBurst          = 10
	maxTrackedClients     = 10_000
	maxConcurrentRequests = 20
	clientStateTTL        = time.Minute
)

type clientRate struct {
	tokens     float64
	lastRefill time.Time
	lastSeen   time.Time
}

type ipRateLimiter struct {
	mu          sync.Mutex
	clients     map[string]clientRate
	rate        float64
	burst       float64
	maxClients  int
	lastCleanup time.Time
}

func newIPRateLimiter(rate float64, burst, maxClients int) *ipRateLimiter {
	return &ipRateLimiter{
		clients:    make(map[string]clientRate),
		rate:       rate,
		burst:      float64(burst),
		maxClients: maxClients,
	}
}

func (l *ipRateLimiter) allow(remoteAddr string, now time.Time) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		remoteAddr = host
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if now.Sub(l.lastCleanup) >= clientStateTTL {
		for client, state := range l.clients {
			if now.Sub(state.lastSeen) >= clientStateTTL {
				delete(l.clients, client)
			}
		}
		l.lastCleanup = now
	}

	state, exists := l.clients[remoteAddr]
	if !exists {
		if len(l.clients) >= l.maxClients {
			return false
		}
		state = clientRate{tokens: l.burst, lastRefill: now}
	}

	if elapsed := now.Sub(state.lastRefill).Seconds(); elapsed > 0 {
		state.tokens += elapsed * l.rate
		if state.tokens > l.burst {
			state.tokens = l.burst
		}
		state.lastRefill = now
	}
	state.lastSeen = now

	if state.tokens < 1 {
		l.clients[remoteAddr] = state
		return false
	}

	state.tokens--
	l.clients[remoteAddr] = state
	return true
}

func limitRequests(next http.Handler, limiter *ipRateLimiter, maxConcurrent int) http.Handler {
	concurrent := make(chan struct{}, maxConcurrent)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !limiter.allow(r.RemoteAddr, time.Now()) {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "too many requests", http.StatusTooManyRequests)
			return
		}

		select {
		case concurrent <- struct{}{}:
			defer func() { <-concurrent }()
		default:
			w.Header().Set("Retry-After", "1")
			http.Error(w, "server is busy", http.StatusServiceUnavailable)
			return
		}

		next.ServeHTTP(w, r)
	})
}
