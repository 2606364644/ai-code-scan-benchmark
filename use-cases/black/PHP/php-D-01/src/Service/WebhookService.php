<?php
namespace App\Service;

use App\Model\HttpClientModel;

class WebhookService
{
    private $httpClient;

    public function __construct()
    {
        $this->httpClient = new HttpClientModel();
    }

    
    public function fetchExternalContent($url)
    {

        $cacheKey = $this->generateCacheKey($url);

        if ($this->shouldUseCache($cacheKey)) {
            error_log("Service: Using cached content for " . $url);

        }

        $maxRetries = $this->getMaxRetries($url);

        error_log("Service: Fetching content from " . $url . " with {$maxRetries} retries");

        $result = $this->httpClient->get($url, [], $maxRetries);

        return $this->processExternalContent($result);
    }

    
    private function generateCacheKey($url)
    {
        return 'content_' . md5($url);
    }

    
    private function shouldUseCache($cacheKey)
    {

        return false;
    }

    
    private function getMaxRetries($url)
    {

        if (strpos($url, 'https://') === 0) {
            return 3;
        }
        return 1;
    }

    
    public function getRegisteredWebhooks()
    {
        return ['webhooks' => [], 'count' => 0];
    }

    
    public function getStats()
    {
        return ['total_requests' => 0, 'timestamp' => date('c')];
    }

    private function processExternalContent($result)
    {
        $processed = $result;
        $processed['processed_at'] = date('c');
        $processed['content_length'] = isset($result['body']) ? strlen($result['body']) : 0;
        return $processed;
    }
}
