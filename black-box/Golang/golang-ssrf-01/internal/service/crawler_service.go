package service

import (
	"fmt"
	"ssrf01/internal/model"
	"ssrf01/internal/util"
	"strings"
)

// CrawlerService handles business logic for web crawling
// DATA FLOW: Receives URLs from controller, processes them, passes to fetcher
// NO PROTECTION: This layer performs no URL validation
type CrawlerService struct {
	fetcher *util.Fetcher
}

func NewCrawlerService(fetcher *util.Fetcher) *CrawlerService {
	return &CrawlerService{
		fetcher: fetcher,
	}
}

// FetchURL fetches content from a URL
// PROPAGATION: Passes unsanitized URL to fetcher utility
func (cs *CrawlerService) FetchURL(url, method string, headers map[string]string, timeout int) (*model.FetchResponse, error) {
	// No URL validation - direct pass to fetcher
	// Attacker can provide internal URLs like http://localhost:8080/admin
	// Or cloud metadata URLs like http://169.254.169.254/latest/meta-data/

	body, statusCode, respHeaders, err := cs.fetcher.Fetch(url, method, headers, timeout)
	if err != nil {
		return nil, err
	}

	return &model.FetchResponse{
		URL:        url,
		StatusCode: statusCode,
		Headers:    respHeaders,
		Body:       body,
		Length:     len(body),
	}, nil
}

// GetPreview generates a preview of the website
// PROPAGATION: Fetches URL without validation
func (cs *CrawlerService) GetPreview(url string) (map[string]interface{}, error) {
	// Fetch the URL - NO VALIDATION
	body, statusCode, _, err := cs.fetcher.Fetch(url, "GET", nil, 30)
	if err != nil {
		return nil, err
	}

	// Extract basic information
	title := cs.extractTitle(body)
	description := cs.extractDescription(body)

	return map[string]interface{}{
		"url":         url,
		"title":       title,
		"description": description,
		"statusCode":  statusCode,
		"preview":     body[:min(len(body), 500)],
	}, nil
}

// BatchFetch fetches multiple URLs
// PROPAGATION: Fetches each URL without validation
func (cs *CrawlerService) BatchFetch(urls []string, timeout int) ([]map[string]interface{}, error) {
	var results []map[string]interface{}

	for _, url := range urls {
		// No validation on each URL
		body, statusCode, _, err := cs.fetcher.Fetch(url, "GET", nil, timeout)

		result := map[string]interface{}{
			"url":        url,
			"statusCode": statusCode,
			"success":    err == nil,
		}

		if err != nil {
			result["error"] = err.Error()
		} else {
			result["length"] = len(body)
			result["preview"] = body[:min(len(body), 200)]
		}

		results = append(results, result)
	}

	return results, nil
}

// CaptureScreenshot captures a screenshot of the URL
// PROPAGATION: Passes URL to screenshot utility without validation
func (cs *CrawlerService) CaptureScreenshot(url, width, height string) ([]byte, error) {
	// No URL validation
	// Attacker can screenshot internal services
	return cs.fetcher.Screenshot(url, width, height)
}

// AnalyzeWebsite performs comprehensive analysis
// PROPAGATION: Fetches main URL and potentially additional URLs without validation
func (cs *CrawlerService) AnalyzeWebsite(req *model.AnalyzeRequest) (map[string]interface{}, error) {
	// Fetch main URL - NO VALIDATION
	body, statusCode, headers, err := cs.fetcher.Fetch(req.URL, "GET", nil, 30)
	if err != nil {
		return nil, err
	}

	analysis := map[string]interface{}{
		"url":        req.URL,
		"statusCode": statusCode,
		"headers":    headers,
		"size":       len(body),
	}

	// Extract links if requested
	if req.CheckLinks {
		links := cs.extractLinks(body)
		analysis["links"] = links
		analysis["linkCount"] = len(links)

		// If followRedirect, fetch each link - AMPLIFIES SSRF!
		if req.FollowRedirect {
			var linkResults []map[string]interface{}
			for _, link := range links {
				// Make absolute URL
				absoluteURL := cs.makeAbsoluteURL(req.URL, link)

				// Fetch each link - NO VALIDATION!
				linkBody, linkStatus, _, linkErr := cs.fetcher.Fetch(absoluteURL, "GET", nil, 10)

				linkResult := map[string]interface{}{
					"url":    absoluteURL,
					"status": linkStatus,
				}

				if linkErr != nil {
					linkResult["error"] = linkErr.Error()
				} else {
					linkResult["size"] = len(linkBody)
				}

				linkResults = append(linkResults, linkResult)
			}
			analysis["linkDetails"] = linkResults
		}
	}

	// Extract images if requested
	if req.CheckImages {
		images := cs.extractImages(body)
		analysis["images"] = images
		analysis["imageCount"] = len(images)
	}

	return analysis, nil
}

// ExtractMetadata extracts metadata from URL
// PROPAGATION: Fetches URL without validation
func (cs *CrawlerService) ExtractMetadata(url string) (map[string]interface{}, error) {
	// No URL validation
	body, _, headers, err := cs.fetcher.Fetch(url, "GET", nil, 30)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"url":         url,
		"title":       cs.extractTitle(body),
		"description": cs.extractDescription(body),
		"keywords":    cs.extractKeywords(body),
		"contentType": headers["Content-Type"],
	}, nil
}

// Helper functions for parsing HTML (simplified)
func (cs *CrawlerService) extractTitle(html string) string {
	// Simplified title extraction
	start := strings.Index(html, "<title>")
	if start == -1 {
		return ""
	}
	end := strings.Index(html[start:], "</title>")
	if end == -1 {
		return ""
	}
	return html[start+7 : start+end]
}

func (cs *CrawlerService) extractDescription(html string) string {
	// Simplified meta description extraction
	if idx := strings.Index(html, "name=\"description\""); idx != -1 {
		if contentIdx := strings.Index(html[idx:], "content=\""); contentIdx != -1 {
			start := idx + contentIdx + 9
			if end := strings.Index(html[start:], "\""); end != -1 {
				return html[start : start+end]
			}
		}
	}
	return ""
}

func (cs *CrawlerService) extractKeywords(html string) string {
	// Simplified keywords extraction
	return "keyword1, keyword2"
}

func (cs *CrawlerService) extractLinks(html string) []string {
	// Simplified link extraction
	var links []string
	parts := strings.Split(html, "href=\"")
	for i := 1; i < len(parts); i++ {
		if endIdx := strings.Index(parts[i], "\""); endIdx != -1 {
			link := parts[i][:endIdx]
			if link != "" && !strings.HasPrefix(link, "#") {
				links = append(links, link)
			}
		}
	}
	return links
}

func (cs *CrawlerService) extractImages(html string) []string {
	// Simplified image extraction
	var images []string
	parts := strings.Split(html, "src=\"")
	for i := 1; i < len(parts); i++ {
		if endIdx := strings.Index(parts[i], "\""); endIdx != -1 {
			images = append(images, parts[i][:endIdx])
		}
	}
	return images
}

func (cs *CrawlerService) makeAbsoluteURL(base, relative string) string {
	// Simplified URL resolution
	if strings.HasPrefix(relative, "http://") || strings.HasPrefix(relative, "https://") {
		return relative
	}
	return base + relative
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
