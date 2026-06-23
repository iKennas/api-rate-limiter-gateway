package limiter

import (
	"context"
	"fmt"
)

// Composite applies token bucket (sustained rate) then sliding window (burst cap).
type Composite struct {
	bucket *TokenBucket
	window *SlidingWindow
}

func NewComposite(bucket *TokenBucket, window *SlidingWindow) *Composite {
	return &Composite{bucket: bucket, window: window}
}

func (c *Composite) Allow(ctx context.Context, key string) (allowed bool, remaining int, strategy string, err error) {
	ok, rem, err := c.bucket.Allow(ctx, key)
	if err != nil {
		return false, 0, "", err
	}
	if !ok {
		return false, rem, "token_bucket", nil
	}

	ok, rem, err = c.window.Allow(ctx, key)
	if err != nil {
		return false, 0, "", err
	}
	if !ok {
		return false, 0, "sliding_window", nil
	}
	return true, rem, "ok", nil
}

func RateLimitHeaders(remaining int, strategy string) map[string]string {
	return map[string]string{
		"X-RateLimit-Remaining": fmt.Sprintf("%d", remaining),
		"X-RateLimit-Strategy":  strategy,
	}
}
