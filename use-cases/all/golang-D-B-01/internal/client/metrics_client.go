package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"cdnproxy01d/internal/util"
)

type MetricPoint struct {
	Name      string            `json:"name"`
	Value     float64           `json:"value"`
	Tags      map[string]string `json:"tags"`
	Timestamp time.Time         `json:"timestamp"`
}

type MetricsClient struct {
	baseURL    string
	httpClient *http.Client
	mu         sync.Mutex
	buffer     []MetricPoint
	bufferSize int
}

func NewMetricsClient(baseURL string) (*MetricsClient, error) {
	if !util.ValidateInternalURL(baseURL) {
		return nil, fmt.Errorf("invalid metrics endpoint: %s", baseURL)
	}
	return &MetricsClient{
		baseURL: baseURL,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		buffer:     make([]MetricPoint, 0, 64),
		bufferSize: 64,
	}, nil
}

func (m *MetricsClient) Report(name string, value float64, tags map[string]string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.buffer = append(m.buffer, MetricPoint{
		Name:      name,
		Value:     value,
		Tags:      tags,
		Timestamp: time.Now(),
	})
	if len(m.buffer) >= m.bufferSize {
		go m.flush(m.buffer)
		m.buffer = make([]MetricPoint, 0, m.bufferSize)
	}
}

func (m *MetricsClient) Flush() error {
	m.mu.Lock()
	pending := m.buffer
	m.buffer = make([]MetricPoint, 0, m.bufferSize)
	m.mu.Unlock()
	if len(pending) == 0 {
		return nil
	}
	return m.flush(pending)
}

func (m *MetricsClient) flush(points []MetricPoint) error {
	body, err := json.Marshal(points)
	if err != nil {
		return fmt.Errorf("failed to marshal metrics: %w", err)
	}
	endpoint := m.baseURL + "/v1/metrics/ingest"
	resp, err := m.httpClient.Post(endpoint, "application/json", bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to send metrics: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("metrics endpoint returned %d", resp.StatusCode)
	}
	return nil
}

func (m *MetricsClient) Ping() error {
	endpoint := m.baseURL + "/v1/health"
	resp, err := m.httpClient.Get(endpoint)
	if err != nil {
		return fmt.Errorf("metrics ping failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("metrics health check returned %d", resp.StatusCode)
	}
	return nil
}
