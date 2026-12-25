package fetch

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// kiwivmServiceInfoURL is the read-only service info endpoint. Tests replace it.
var kiwivmServiceInfoURL = "https://api.64clouds.com/v1/getServiceInfo"

// GetKiwivmServiceInfo calls the read-only KiwiVM getServiceInfo method.
// The API key is sent as a query parameter because that is what this endpoint
// accepts. Errors omit the request URL so the key is not written to logs.
func GetKiwivmServiceInfo(ctx context.Context, veid, apiKey string) ([]byte, error) {
	query := url.Values{}
	query.Set("veid", veid)
	query.Set("api_key", apiKey)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, kiwivmServiceInfoURL+"?"+query.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("kiwivm: create request: %w", withoutURL(err))
	}
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: DefaultTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("kiwivm: request failed: %w", withoutURL(err))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("kiwivm: read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("kiwivm: HTTP status %d", resp.StatusCode)
	}
	return body, nil
}
