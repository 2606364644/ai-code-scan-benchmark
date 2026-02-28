package service

import (
	"fmt"
	"net/url"
	"ssrf02/internal/model"
	"ssrf02/internal/util"
	"strings"
)

// ProxyService handles business logic for proxying HTTP requests
type ProxyService struct {
	httpClient *util.HTTPClient
}

// NewProxyService creates a new instance of ProxyService
func NewProxyService() *ProxyService {
	return &ProxyService{
		httpClient: util.NewHTTPClient(),
	}
}

// INCOMPLETE PROTECTION: This validation has multiple bypass techniques
func (s *ProxyService) validateURL(targetURL string) error {
	// Parse the URL
	parsedURL, err := url.Parse(targetURL)
	if err != nil {
		return fmt.Errorf("invalid URL format: %v", err)
	}

	// INCOMPLETE PROTECTION: Protocol whitelist using case-sensitive comparison
	// Bypass: Use mixed case like "hTTp://" or "hTtPs://"
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("only HTTP and HTTPS protocols are allowed")
	}

	// INCOMPLETE PROTECTION: Domain whitelist using Contains instead of exact match
	// Bypass: Register a domain like "evil.com/api.trusted.com" or "api.trusted.com.evil.com"
	trustedDomains := []string{
		"api.trusted.com",
		"service.example.com",
		"external-api.partner.com",
	}

	hostname := parsedURL.Hostname()
	isDomainTrusted := false
	for _, trusted := range trustedDomains {
		// VULNERABILITY: Using Contains allows subdomain bypass
		if strings.Contains(hostname, trusted) {
			isDomainTrusted = true
			break
		}
	}

	// If domain is not in trusted list, check if it's a private IP
	if !isDomainTrusted {
		// INCOMPLETE PROTECTION: Incomplete private IP blacklist
		// Missing checks for:
		// - 127.1 (decimal notation without full octets)
		// - 0x7f000001 (hexadecimal notation)
		// - [::1] (IPv6 localhost)
		// - 0.0.0.0
		// - Link-local addresses (169.254.x.x)
		// - Private class B and C networks
		privateIPPrefixes := []string{
			"127.0.0.1",
			"localhost",
			"10.",      // Only checking prefix, not full range
			"192.168.", // Only checking prefix
		}

		for _, privateIP := range privateIPPrefixes {
			if strings.HasPrefix(hostname, privateIP) || hostname == privateIP {
				return fmt.Errorf("access to private IP addresses is not allowed")
			}
		}
	}

	return nil
}

// ProxyRequest forwards an HTTP request to the target URL with validation
// PROPAGATION: URL flows from input through validation to HTTP client
func (s *ProxyService) ProxyRequest(req *model.ProxyRequest) (*model.ProxyResponse, error) {
	// Validate the target URL
	// INCOMPLETE PROTECTION: Validation can be bypassed
	if err := s.validateURL(req.TargetURL); err != nil {
		return &model.ProxyResponse{
			Success: false,
			Error:   err.Error(),
		}, nil
	}

	// Normalize HTTP method
	method := strings.ToUpper(req.Method)
	if method != "GET" && method != "POST" && method != "PUT" && method != "DELETE" {
		return &model.ProxyResponse{
			Success: false,
			Error:   "unsupported HTTP method",
		}, nil
	}

	// PROPAGATION: Tainted URL flows to HTTP client
	resp, err := s.httpClient.ExecuteRequest(
		method,
		req.TargetURL, // PROPAGATION: User-controlled URL
		[]byte(req.Body),
		req.Headers,
		req.Timeout,
	)

	if err != nil {
		return &model.ProxyResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to execute request: %v", err),
		}, nil
	}

	// Read response body
	bodyStr, err := s.httpClient.ReadResponseBody(resp)
	if err != nil {
		return &model.ProxyResponse{
			Success: false,
			Error:   fmt.Sprintf("failed to read response: %v", err),
		}, nil
	}

	// Build response
	return &model.ProxyResponse{
		StatusCode: resp.StatusCode,
		Body:       bodyStr,
		Headers:    s.httpClient.BuildHeadersMap(resp.Header),
		Success:    true,
	}, nil
}

// BatchProxyRequest handles multiple proxy requests in sequence
func (s *ProxyService) BatchProxyRequest(requests []*model.ProxyRequest) ([]*model.ProxyResponse, error) {
	responses := make([]*model.ProxyResponse, 0, len(requests))

	for _, req := range requests {
		// PROPAGATION: Each request flows through the same vulnerable path
		resp, err := s.ProxyRequest(req)
		if err != nil {
			return nil, err
		}
		responses = append(responses, resp)
	}

	return responses, nil
}
