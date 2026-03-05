package client

import (
	"context"
	"net/url"

	"golang.org/x/time/rate"
)

// RateLimitedClient wraps a RetryClient with a token bucket rate limiter.
type RateLimitedClient struct {
	client  *RetryClient
	limiter *rate.Limiter
}

// NewRateLimitedClient creates a client with rate limiting.
// rps is the maximum requests per second.
func NewRateLimitedClient(baseURL string, rps float64, maxRetries uint64) *RateLimitedClient {
	return &RateLimitedClient{
		client:  NewRetryClient(baseURL, maxRetries),
		limiter: rate.NewLimiter(rate.Limit(rps), 1),
	}
}

// SetHeader sets a default header on the underlying client.
func (r *RateLimitedClient) SetHeader(key, value string) {
	r.client.SetHeader(key, value)
}

// Get waits for rate limit allowance then performs the request.
func (r *RateLimitedClient) Get(ctx context.Context, path string, params url.Values) ([]byte, error) {
	if err := r.limiter.Wait(ctx); err != nil {
		return nil, err
	}
	return r.client.Get(ctx, path, params)
}
