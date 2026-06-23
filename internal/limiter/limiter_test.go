package limiter

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func redisClient(t *testing.T) *redis.Client {
	t.Helper()
	addr := "localhost:6379"
	if v := os.Getenv("REDIS_ADDR"); v != "" {
		addr = v
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		t.Skipf("redis not available: %v", err)
	}
	return client
}

func TestTokenBucketAllowsBurst(t *testing.T) {
	client := redisClient(t)
	tb := NewTokenBucket(client, "test", 10, 5)
	ctx := context.Background()
	key := "user-1"

	for i := 0; i < 5; i++ {
		ok, _, err := tb.Allow(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("expected allow on burst %d", i)
		}
	}
}

func TestSlidingWindowEnforcesLimit(t *testing.T) {
	client := redisClient(t)
	sw := NewSlidingWindow(client, "test", 3, time.Second)
	ctx := context.Background()
	key := "api-key"

	for i := 0; i < 3; i++ {
		ok, _, err := sw.Allow(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("expected allow %d", i)
		}
	}

	ok, _, err := sw.Allow(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected deny after window limit")
	}
}

func TestCompositeDeniesWhenEitherLimiterFails(t *testing.T) {
	client := redisClient(t)
	tb := NewTokenBucket(client, "test2", 100, 100)
	sw := NewSlidingWindow(client, "test2", 2, time.Second)
	c := NewComposite(tb, sw)
	ctx := context.Background()
	key := "composite"

	for i := 0; i < 2; i++ {
		ok, _, _, err := c.Allow(ctx, key)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("expected allow %d", i)
		}
	}

	ok, _, strategy, err := c.Allow(ctx, key)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("expected composite deny")
	}
	if strategy != "sliding_window" {
		t.Fatalf("expected sliding_window, got %s", strategy)
	}
}
