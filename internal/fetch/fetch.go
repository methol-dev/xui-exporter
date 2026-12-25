package fetch

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const (
	// DefaultTimeout is the default HTTP request timeout
	DefaultTimeout = 10 * time.Second
)

// withoutURL drops the request URL that net/http and net/url put into their
// errors. Subscription paths and query parameters are credentials, and these
// errors are written to the logs.
func withoutURL(err error) error {
	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		return urlErr.Err
	}
	return err
}

// GetHTML fetches HTML content from the given URL with a timeout.
// Returns the HTML bytes on success, or an error if the request fails or returns non-200 status.
func GetHTML(ctx context.Context, url string) ([]byte, error) {
	// Create HTTP client with timeout
	client := &http.Client{
		Timeout: DefaultTimeout,
	}

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", withoutURL(err))
	}

	// Set Accept header to request HTML content
	req.Header.Set("Accept", "text/html")

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", withoutURL(err))
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP status %d (expected 200)", resp.StatusCode)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	return body, nil
}
