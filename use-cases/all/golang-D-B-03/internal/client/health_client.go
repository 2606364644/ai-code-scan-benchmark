package client

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type FixedEndpoint struct {
	Name string
	URL  string
}

type HealthClient struct {
	client    *http.Client
	endpoints []FixedEndpoint
}

func NewHealthClient() *HealthClient {
	return &HealthClient{
		client: &http.Client{Timeout: 5 * time.Second},
		endpoints: []FixedEndpoint{
			{Name: "database", URL: "http://db.internal:5432/health"},
			{Name: "cache",    URL: "http://cache.internal:6379/health"},
			{Name: "queue",    URL: "http://queue.internal:5672/health"},
		},
	}
}

func (h *HealthClient) CheckEndpoint(name string) (bool, error) {
	for _, ep := range h.endpoints {
		if ep.Name == name {
			resp, err := h.client.Get(ep.URL)
			if err != nil {
				return false, err
			}
			resp.Body.Close()
			return resp.StatusCode == http.StatusOK, nil
		}
	}
	return false, fmt.Errorf("unknown endpoint: %s", name)
}

func (h *HealthClient) GetEndpoints() []string {
	names := make([]string, len(h.endpoints))
	for i, ep := range h.endpoints {
		names[i] = ep.Name
	}
	return names
}

func (h *HealthClient) FetchEndpointData(name string) ([]byte, error) {
	for _, ep := range h.endpoints {
		if ep.Name == name {
			resp, err := h.client.Get(ep.URL)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()
			return io.ReadAll(resp.Body)
		}
	}
	return nil, fmt.Errorf("unknown endpoint: %s", name)
}
