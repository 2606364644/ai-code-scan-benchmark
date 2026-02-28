package util

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

// Fetcher handles HTTP requests to external URLs
// SINK POINT: This is where actual HTTP requests are made
// NO PROTECTION: Directly makes requests to any URL provided
type Fetcher struct {
	client *http.Client
}

func NewFetcher() *Fetcher {
	return &Fetcher{
		client: &http.Client{
			Timeout: 30 * time.Second,
			// No restrictions on redirect following
			CheckRedirect: nil,
		},
	}
}

// Fetch makes an HTTP request to the specified URL
// SINK POINT - SSRF VULNERABILITY
// This function will make requests to ANY URL including:
// - Internal services: http://localhost:8080/admin
// - Cloud metadata: http://169.254.169.254/latest/meta-data/
// - Private networks: http://192.168.1.1/
// - File protocol: file:///etc/passwd (if supported)
func (f *Fetcher) Fetch(url, method string, headers map[string]string, timeout int) (string, int, map[string]string, error) {
	// Create request with user-provided URL - NO VALIDATION!
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		return "", 0, nil, fmt.Errorf("failed to create request: %v", err)
	}

	// Add custom headers from user
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Set timeout
	client := &http.Client{
		Timeout: time.Duration(timeout) * time.Second,
	}

	// Make the request - SSRF HAPPENS HERE!
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, nil, fmt.Errorf("request failed: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", resp.StatusCode, nil, fmt.Errorf("failed to read response: %v", err)
	}

	// Convert headers to map
	respHeaders := make(map[string]string)
	for key, values := range resp.Header {
		if len(values) > 0 {
			respHeaders[key] = values[0]
		}
	}

	return string(body), resp.StatusCode, respHeaders, nil
}
