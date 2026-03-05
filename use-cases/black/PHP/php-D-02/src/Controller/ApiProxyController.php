<?php
namespace App\Controller;

use App\Service\UrlValidationService;
use App\Service\ProxyService;
use App\Config\SecurityConfig;

class ApiProxyController
{
    private $validationService;
    private $proxyService;

    public function __construct()
    {
        $this->validationService = new UrlValidationService();
        $this->proxyService = new ProxyService();
    }

    
    public function fetchUrl($url)
    {
        if (empty($url)) {
            return ['error' => 'URL is required'];
        }

        if (!$this->validationService->isUrlSafe($url)) {
            return ['error' => 'URL is not allowed'];
        }

        error_log("Fetching validated URL: " . $url);

        return $this->proxyService->fetchRemoteContent($url);
    }

    
    public function fetchImage($url)
    {
        if (empty($url)) {
            return ['error' => 'URL is required'];
        }

        if (!$this->validationService->isUrlSafe($url)) {
            return ['error' => 'URL is not allowed'];
        }

        if (!$this->validationService->isImageUrl($url)) {
            return ['error' => 'URL does not point to an image'];
        }

        return $this->proxyService->fetchRemoteContent($url);
    }

    
    public function getBlockRules()
    {
        return [
            'blocked_hosts'    => SecurityConfig::BLOCKED_HOSTS,
            'allowed_protocols' => SecurityConfig::ALLOWED_PROTOCOLS
        ];
    }

    
    public function getRequestLogs()
    {
        return ['logs' => [], 'count' => 0];
    }

    
    public function checkUrlFormat($url)
    {
        return ['url' => $url, 'valid' => $this->validationService->isValidFormat($url)];
    }

    
    public function healthCheck()
    {
        return ['status' => 'ok', 'timestamp' => date('c')];
    }
}
