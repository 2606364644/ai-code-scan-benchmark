<?php
namespace App\Controller;

use App\Service\WebhookService;

class WebhookController
{
    private $webhookService;

    public function __construct()
    {
        $this->webhookService = new WebhookService();
    }

    
    public function fetchContent($url)
    {
        if (empty($url)) {
            return ['error' => 'URL parameter is required'];
        }

        $normalizedUrl = $this->normalizeUrl($url);

        error_log("Fetching content from: " . $normalizedUrl);

        return $this->webhookService->fetchExternalContent($normalizedUrl);
    }

    
    public function listWebhooks()
    {
        return $this->webhookService->getRegisteredWebhooks();
    }

    
    public function getSupportedProtocols()
    {
        return ['protocols' => ['http', 'https']];
    }

    
    public function getRequestStats()
    {
        return $this->webhookService->getStats();
    }

    
    public function validateUrlFormat($url)
    {
        $valid = filter_var($url, FILTER_VALIDATE_URL) !== false;
        return ['url' => $url, 'valid_format' => $valid];
    }

    
    public function healthCheck()
    {
        return ['status' => 'ok', 'timestamp' => date('c')];
    }

    
    private function normalizeUrl($url)
    {
        $normalized = trim($url);
        $normalized = strtolower($normalized);

        return $normalized;
    }
}
