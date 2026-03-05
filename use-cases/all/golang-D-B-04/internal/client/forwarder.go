package client

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"apigateway04d/internal/util"
)

type Forwarder struct {
	httpClient *http.Client
}

func NewForwarder() *Forwarder {
	return &Forwarder{
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (f *Forwarder) RequestDirect(targetURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (f *Forwarder) RequestWithValidation(targetURL string) ([]byte, error) {
	if !util.ValidateTargetURLSafe(targetURL) {
		return nil, fmt.Errorf("URL validation failed: not in allowed list")
	}
	req, err := http.NewRequest("GET", targetURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	resp, err := f.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func (f *Forwarder) RequestWithRateLimit(targetURL string) ([]byte, error) {
	if util.IsPrivateNetwork(targetURL) {
		return nil, fmt.Errorf("private network access denied")
	}
	return f.RequestWithValidation(targetURL)
}
