package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// TokenBucket implements a classic token bucket rate limiter backed by Redis.
type TokenBucket struct {
	client *redis.Client
	prefix string
	rate   float64 // tokens per second
	burst  int
}

func NewTokenBucket(client *redis.Client, prefix string, rate float64, burst int) *TokenBucket {
	return &TokenBucket{client: client, prefix: prefix, rate: rate, burst: burst}
}

// Allow consumes one token for key. Returns remaining tokens and whether allowed.
func (tb *TokenBucket) Allow(ctx context.Context, key string) (allowed bool, remaining int, err error) {
	now := time.Now().UnixNano()
	redisKey := fmt.Sprintf("%s:tb:%s", tb.prefix, key)

	script := redis.NewScript(`
		local key = KEYS[1]
		local rate = tonumber(ARGV[1])
		local burst = tonumber(ARGV[2])
		local now = tonumber(ARGV[3])

		local data = redis.call('HMGET', key, 'tokens', 'ts')
		local tokens = tonumber(data[1])
		local ts = tonumber(data[2])

		if tokens == nil then
			tokens = burst
			ts = now
		end

		local delta = math.max(0, now - ts)
		tokens = math.min(burst, tokens + (delta / 1e9) * rate)

		local allowed = 0
		if tokens >= 1 then
			tokens = tokens - 1
			allowed = 1
		end

		redis.call('HMSET', key, 'tokens', tokens, 'ts', now)
		redis.call('EXPIRE', key, math.ceil(burst / rate) + 1)
		return {allowed, math.floor(tokens)}
	`)

	res, err := script.Run(ctx, tb.client, []string{redisKey}, tb.rate, tb.burst, now).Int64Slice()
	if err != nil {
		return false, 0, err
	}
	return res[0] == 1, int(res[1]), nil
}
