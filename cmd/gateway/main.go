package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/iKennas/api-rate-limiter-gateway/internal/limiter"
	"github.com/redis/go-redis/v9"
)

func main() {
	redisAddr := env("REDIS_ADDR", "localhost:6379")
	upstreamURL := env("UPSTREAM_URL", "https://httpbin.org")
	port := env("PORT", "8080")

	rdb := redis.NewClient(&redis.Options{Addr: redisAddr})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("redis: %v", err)
	}

	tb := limiter.NewTokenBucket(rdb, "gw", 20, 40)
	sw := limiter.NewSlidingWindow(rdb, "gw", 100, time.Minute)
	composite := limiter.NewComposite(tb, sw)

	target, err := url.Parse(upstreamURL)
	if err != nil {
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		key := r.Header.Get("X-API-Key")
		if key == "" {
			key = r.RemoteAddr
		}

		ok, remaining, strategy, err := composite.Allow(r.Context(), key)
		if err != nil {
			http.Error(w, "rate limiter error", http.StatusInternalServerError)
			return
		}

		for k, v := range limiter.RateLimitHeaders(remaining, strategy) {
			w.Header().Set(k, v)
		}

		if !ok {
			w.Header().Set("Retry-After", "1")
			http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		proxy.ServeHTTP(w, r)
	})

	log.Printf("gateway listening on :%s → %s", port, upstreamURL)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

// unused but kept for future metrics endpoint
func parseInt(s string, def int) int {
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

var _ = io.Discard
