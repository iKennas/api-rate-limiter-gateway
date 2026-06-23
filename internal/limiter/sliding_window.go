package limiter

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// SlidingWindow counts requests in a rolling time window using Redis sorted sets.
type SlidingWindow struct {
	client *redis.Client
	prefix string
	limit  int
	window time.Duration
}

func NewSlidingWindow(client *redis.Client, prefix string, limit int, window time.Duration) *SlidingWindow {
	return &SlidingWindow{client: client, prefix: prefix, limit: limit, window: window}
}

func (sw *SlidingWindow) Allow(ctx context.Context, key string) (allowed bool, remaining int, err error) {
	now := time.Now()
	windowStart := now.Add(-sw.window).UnixMilli()
	redisKey := fmt.Sprintf("%s:sw:%s", sw.prefix, key)
	member := fmt.Sprintf("%d", now.UnixNano())

	script := redis.NewScript(`
		local key = KEYS[1]
		local window_start = tonumber(ARGV[1])
		local limit = tonumber(ARGV[2])
		local member = ARGV[3]
		local ttl = tonumber(ARGV[4])

		redis.call('ZREMRANGEBYSCORE', key, '-inf', window_start)
		local count = redis.call('ZCARD', key)

		if count < limit then
			redis.call('ZADD', key, ARGV[5], member)
			redis.call('EXPIRE', key, ttl)
			return {1, limit - count - 1}
		end
		return {0, 0}
	`)

	res, err := script.Run(ctx, sw.client, []string{redisKey},
		windowStart, sw.limit, member, int(sw.window.Seconds())+1, now.UnixMilli(),
	).Int64Slice()
	if err != nil {
		return false, 0, err
	}
	return res[0] == 1, int(res[1]), nil
}
