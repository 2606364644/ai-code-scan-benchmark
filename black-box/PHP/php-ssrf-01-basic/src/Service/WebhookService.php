<?php
namespace App\Service;

use App\Model\HttpClientModel;

/**
 * Webhook Service - Business Logic Layer (Propagation)
 *
 * PROPAGATION LAYER: Receives tainted URLs from controller
 * and applies business logic before passing to HTTP client model.
 *
 * This service demonstrates common patterns where developers
 * focus on business logic but forget to validate URLs for SSRF.
 */
class WebhookService
{
    private $httpClient;

    public function __construct()
    {
        $this->httpClient = new HttpClientModel();
    }

    /**
     * Fetch external content - PROPAGATION METHOD
     *
     * @param string $url - Tainted URL from controller
     * @return array
     */
    public function fetchExternalContent($url)
    {
        // Business logic: add caching key
        $cacheKey = $this->generateCacheKey($url);

        // Check if we should use cache (business logic)
        if ($this->shouldUseCache($cacheKey)) {
            error_log("Service: Using cached content for " . $url);
            // Return cached content (simplified for demo)
        }

        // Apply retry logic (business rule)
        $maxRetries = $this->getMaxRetries($url);

        error_log("Service: Fetching content from " . $url . " with {$maxRetries} retries");

        // PROPAGATION: Pass tainted URL to HTTP client (FLOWS TO SINK)
        $result = $this->httpClient->get($url, [], $maxRetries);

        // Post-process the result
        return $this->processExternalContent($result);
    }

    /**
     * Generate cache key for URL
     *
     * @param string $url
     * @return string
     */
    private function generateCacheKey($url)
    {
        return 'content_' . md5($url);
    }

    /**
     * Check if cache should be used
     *
     * @param string $cacheKey
     * @return bool
     */
    private function shouldUseCache($cacheKey)
    {
        // Simplified: always false for demo
        return false;
    }

    /**
     * Get max retries based on URL
     * Business logic to determine retry count
     *
     * @param string $url
     * @return int
     */
    private function getMaxRetries($url)
    {
        // Business rule: external URLs get more retries
        if (strpos($url, 'https://') === 0) {
            return 3;
        }
        return 1;
    }

    /**
     * Process external content
     * Post-processing after fetching
     *
     * @param array $result
     * @return array
     */
    private function processExternalContent($result)
    {
        // Add processing metadata
        $processed = $result;
        $processed['processed_at'] = date('c');
        $processed['content_length'] = isset($result['body']) ? strlen($result['body']) : 0;

        return $processed;
    }
}
