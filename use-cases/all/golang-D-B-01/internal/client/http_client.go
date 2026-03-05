package client

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"cdnproxy01d/internal/util"
)

type HTTPClient struct {
	client *http.Client
}

func NewHTTPClient() *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (h *HTTPClient) FetchWithHostValidation(rawURL string) ([]byte, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if !util.ValidateURLSafe(parsed.String()) {
		return nil, fmt.Errorf("host not in whitelist: %s", parsed.Hostname())
	}
	resp, err := h.client.Get(rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (h *HTTPClient) FetchDirect(rawURL string) ([]byte, error) {
	resp, err := http.Get(rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (h *HTTPClient) FetchWithTimeout(rawURL string, timeoutSeconds int) ([]byte, error) {
	if !util.ValidateURLSafe(rawURL) {
		return nil, fmt.Errorf("URL validation failed")
	}
	timeoutClient := &http.Client{
		Timeout: time.Duration(timeoutSeconds) * time.Second,
	}
	resp, err := timeoutClient.Get(rawURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (h *HTTPClient) FetchWithETag(rawURL string, etag string) ([]byte, bool, error) {
	if !util.ValidateURLSafe(rawURL) {
		return nil, false, fmt.Errorf("URL validation failed")
	}
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, fmt.Errorf("failed to create request: %w", err)
	}
	if etag != "" {
		req.Header.Set("If-None-Match", etag)
	}
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return nil, true, nil
	}
	data, err := io.ReadAll(resp.Body)
	return data, false, err
}

func (h *HTTPClient) FetchWithRetry(rawURL string, maxRetries int) ([]byte, error) {
	if !util.ValidateURLSafe(rawURL) {
		return nil, fmt.Errorf("URL validation failed")
	}
	var lastErr error
	for i := 0; i <= maxRetries; i++ {
		if i > 0 {
			time.Sleep(time.Duration(i*500) * time.Millisecond)
		}
		resp, err := h.client.Get(rawURL)
		if err != nil {
			lastErr = err
			continue
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("server error: %d", resp.StatusCode)
			continue
		}
		return data, nil
	}
	return nil, fmt.Errorf("all retries failed: %w", lastErr)
}

func (h *HTTPClient) HeadRequest(rawURL string) (http.Header, int, error) {
	if !util.ValidateURLSafe(rawURL) {
		return nil, 0, fmt.Errorf("URL validation failed")
	}
	resp, err := h.client.Head(rawURL)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	return resp.Header, resp.StatusCode, nil
}
