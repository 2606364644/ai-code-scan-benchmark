package client

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"healthprobe03d/internal/util"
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

func (h *HTTPClient) FetchWithWhitelist(rawURL string) ([]byte, error) {
	if !util.ValidateURLWhitelist(rawURL) {
		return nil, fmt.Errorf("URL not in allowed whitelist: %s", rawURL)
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

func (h *HTTPClient) PostWithValidation(rawURL string, body []byte) ([]byte, error) {
	if !util.ValidateURLWhitelist(rawURL) {
		return nil, fmt.Errorf("URL not in allowed whitelist: %s", rawURL)
	}
	resp, err := h.client.Post(rawURL, "application/json", nil)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}
