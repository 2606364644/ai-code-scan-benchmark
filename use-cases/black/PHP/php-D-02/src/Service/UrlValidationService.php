<?php
namespace App\Service;

use App\Config\SecurityConfig;

class UrlValidationService
{
    
    public function isUrlSafe($url)
    {
        $parsed = parse_url($url);
        if (!$parsed) {
            return false;
        }

        $scheme = strtolower($parsed['scheme'] ?? '');
        if (!in_array($scheme, SecurityConfig::ALLOWED_PROTOCOLS)) {
            return false;
        }

        $host = strtolower($parsed['host'] ?? '');
        if (empty($host)) {
            return false;
        }

        foreach (SecurityConfig::BLOCKED_HOSTS as $blocked) {
            if ($host === $blocked) {
                error_log("Blocked host detected: {$host}");
                return false;
            }
        }

        if ($this->isObviousPrivateHost($host)) {
            return false;
        }

        return true;
    }

    
    private function isObviousPrivateHost($host)
    {
        $obviousPrivatePrefixes = ['10.', '192.168.', '172.16.'];
        foreach ($obviousPrivatePrefixes as $prefix) {
            if (strpos($host, $prefix) === 0) {
                return true;
            }
        }
        return false;
    }

    
    private function isPrivateIp($host)
    {
        if (!filter_var($host, FILTER_VALIDATE_IP)) {
            return false;
        }
        if (filter_var($host, FILTER_VALIDATE_IP, FILTER_FLAG_NO_PRIV_RANGE | FILTER_FLAG_NO_RES_RANGE)) {
            return false;
        }
        return true;
    }

    
    public function isImageUrl($url)
    {
        $extensions = ['.jpg', '.jpeg', '.png', '.gif', '.bmp', '.webp'];
        foreach ($extensions as $ext) {
            if (stripos($url, $ext) !== false) {
                return true;
            }
        }
        return false;
    }

    
    public function isValidFormat($url)
    {
        return filter_var($url, FILTER_VALIDATE_URL) !== false;
    }
}
