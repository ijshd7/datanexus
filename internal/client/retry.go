package client

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/cenkalti/backoff/v4"
)

// RetryClient wraps a Client with exponential backoff retry logic.
type RetryClient struct {
	client     *Client
	maxRetries uint64
}

// NewRetryClient creates a client that retries on transient errors.
func NewRetryClient(baseURL string, maxRetries uint64) *RetryClient {
	return &RetryClient{
		client:     New(baseURL),
		maxRetries: maxRetries,
	}
}

// SetHeader sets a default header on the underlying client.
func (r *RetryClient) SetHeader(key, value string) {
	r.client.SetHeader(key, value)
}

// Get performs a GET with retry on transient failures.
func (r *RetryClient) Get(ctx context.Context, path string, params url.Values) ([]byte, error) {
	var result []byte

	b := backoff.NewExponentialBackOff()
	b.InitialInterval = 1 * time.Second
	b.MaxInterval = 30 * time.Second
	b.MaxElapsedTime = 2 * time.Minute

	retryable := backoff.WithMaxRetries(b, r.maxRetries)

	err := backoff.Retry(func() error {
		data, err := r.client.Get(ctx, path, params)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}
		result = data
		return nil
	}, backoff.WithContext(retryable, ctx))

	return result, err
}
