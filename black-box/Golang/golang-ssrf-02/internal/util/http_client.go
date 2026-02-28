package util

import (
	"bytes"
	"io"
	"net/http"
	"time"
)

// HTTPClient provides HTTP client functionality with custom configurations
type HTTPClient struct {
	client *http.Client
}

// NewHTTPClient creates a new HTTP client with default settings
func NewHTTPClient() *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: 30 * time.Second,
			// Note: Not disabling redirect following, which can be exploited
			CheckRedirect: nil,
		},
	}
}

// ExecuteRequest performs an HTTP request to the specified URL
// SINK POINT: Actual HTTP request execution happens here
func (c *HTTPClient) ExecuteRequest(method, url string, body []byte, headers map[string]string, timeout int) (*http.Response, error) {
	// Create request with body if provided
	var req *http.Request
	var err error

	if len(body) > 0 {
		req, err = http.NewRequest(method, url, bytes.NewBuffer(body))
	} else {
		req, err = http.NewRequest(method, url, nil)
	}

	if err != nil {
		return nil, err
	}

	// Add custom headers
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// Set default User-Agent if not provided
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", "ProxyService/1.0")
	}

	// Override timeout if specified
	if timeout > 0 {
		c.client.Timeout = time.Duration(timeout) * time.Second
	}

	// SINK POINT: Execute the HTTP request
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}

	return resp, nil
}

// ReadResponseBody reads the entire response body and closes it
func (c *HTTPClient) ReadResponseBody(resp *http.Response) (string, error) {
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(bodyBytes), nil
}

// BuildHeadersMap converts http.Header to a simple map
func (c *HTTPClient) BuildHeadersMap(headers http.Header) map[string]string {
	result := make(map[string]string)
	for key, values := range headers {
		if len(values) > 0 {
			result[key] = values[0]
		}
	}
	return result
}
