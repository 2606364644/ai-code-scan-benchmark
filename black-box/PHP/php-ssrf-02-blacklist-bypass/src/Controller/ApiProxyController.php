<?php
namespace App\Controller;

use App\Service\UrlValidationService;
use App\Service\ProxyService;

/**
 * API Proxy Controller with Insufficient Validation
 *
 * VULNERABILITY: SSRF with bypassable blacklist protection
 * Attempts to validate URLs but uses insufficient blacklist approach
 */
class ApiProxyController
{
    private $validationService;
    private $proxyService;

    public function __construct()
    {
        $this->validationService = new UrlValidationService();
        $this->proxyService = new ProxyService();
    }

    /**
     * Fetch URL with validation - VULNERABLE (bypassable validation)
     */
    public function fetchUrl($url)
    {
        if (empty($url)) {
            return ['error' => 'URL is required'];
        }

        // INSUFFICIENT: Blacklist validation can be bypassed
        if (!$this->validationService->isUrlSafe($url)) {
            return ['error' => 'URL is not allowed'];
        }

        error_log("Fetching validated URL: " . $url);

        // PROPAGATION: Pass tainted URL (validation was insufficient)
        return $this->proxyService->fetchRemoteContent($url);
    }
}
