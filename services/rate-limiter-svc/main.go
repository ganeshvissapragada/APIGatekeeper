// services/rate-limiter-svc/main.go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()
var rdb *redis.Client

const (
	requestLimit    = 10
	windowInSeconds = 60
)

type CheckRequest struct {
	UserID string `json:"userId"`
}

func checkHandler(w http.ResponseWriter, r *http.Request) {
	var req CheckRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	if req.UserID == "" {
		http.Error(w, "UserID is required", http.StatusBadRequest)
		return
	}

	key := fmt.Sprintf("rate-limit:%s", req.UserID)

	pipe := rdb.Pipeline()
	countCmd := pipe.Incr(ctx, key)
	pipe.ExpireNX(ctx, key, windowInSeconds*time.Second)
	_, err := pipe.Exec(ctx)
	if err != nil {
		log.Printf("ERROR: Could not execute Redis commands for user %s: %v", req.UserID, err)
		http.Error(w, "Could not execute Redis commands", http.StatusInternalServerError)
		return
	}

	currentCount, _ := countCmd.Result()
	log.Printf("[Rate Limiter] User: %s, Count: %d\n", req.UserID, currentCount)

	if currentCount > requestLimit {
		log.Printf("[Rate Limiter] User %s DENIED. Limit exceeded.\n", req.UserID)
		http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
		return
	}

	log.Printf("[Rate Limiter] User %s ALLOWED.\n", req.UserID)
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "OK")
}

func main() {
	redisURL := os.Getenv("REDIS_URL")
	opt, err := redis.ParseURL(redisURL)
	if err != nil {
		log.Fatalf("could not parse Redis URL: %v", err)
	}
	rdb = redis.NewClient(opt)

	// --- THIS IS THE NEW, RESILIENT CONNECTION LOGIC ---
	// Try to connect to Redis with a retry loop
	maxRetries := 5
	for i := 0; i < maxRetries; i++ {
		_, err := rdb.Ping(ctx).Result()
		if err == nil {
			log.Println("[Rate Limiter] Successfully connected to Redis.")
			break // Success!
		}
		log.Printf("[Rate Limiter] Could not connect to Redis, retrying in 2 seconds... (%d/%d)", i+1, maxRetries)
		time.Sleep(2 * time.Second)
		if i == maxRetries-1 {
			log.Fatalf("Could not connect to Redis after %d retries. Exiting.", maxRetries)
		}
	}

	http.HandleFunc("/check", checkHandler)

	port := "8081"
	log.Printf("[Rate Limiter] Server starting on port %s\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("could not start server: %s\n", err)
	}
}
