<?php
namespace App\Service;

use App\Config\SecurityConfig;

/**
 * URL Validation Service - INSUFFICIENT Protection
 *
 * VULNERABILITY: Uses blacklist approach which can be easily bypassed
 *
 * Bypass techniques:
 * 1. IP encoding: 0x7f000001 (hex), 2130706433 (decimal), 0177.0.0.1 (octal)
 * 2. Alternative localhost: 0, 0.0.0.0, 127.1, [::1]
 * 3. DNS rebinding: domain that resolves to internal IP
 * 4. URL redirects: external URL that redirects to internal
 * 5. Case variations: LocalHost, LOCALHOST
 * 6. URL encoding: %6c%6f%63%61%6c%68%6f%73%74
 */
class UrlValidationService
{
    /**
     * Check if URL is safe - INSUFFICIENT validation
     *
     * VULNERABILITY: Blacklist can be bypassed
     */
    public function isUrlSafe($url)
    {
        // Parse URL
        $parsed = parse_url($url);
        if (!$parsed) {
            return false;
        }

        // Check protocol (INSUFFICIENT: only checks common ones)
        $scheme = strtolower($parsed['scheme'] ?? '');
        if (!in_array($scheme, SecurityConfig::ALLOWED_PROTOCOLS)) {
            return false;
        }

        // Extract host
        $host = $parsed['host'] ?? '';
        if (empty($host)) {
            return false;
        }

        // INSUFFICIENT: Check against blacklist
        // VULNERABILITY: Doesn't check encoded IPs, DNS resolution, etc.
        if ($this->isBlacklistedHost($host)) {
            error_log("Blocked blacklisted host: " . $host);
            return false;
        }

        // INSUFFICIENT: Basic IP range check
        // VULNERABILITY: Only checks decimal notation
        if ($this->isPrivateIp($host)) {
            error_log("Blocked private IP: " . $host);
            return false;
        }

        // Passed all (insufficient) checks
        return true;
    }

    /**
     * Check if host is blacklisted - INSUFFICIENT
     *
     * VULNERABILITY: Only checks exact matches and lowercase
     * Bypasses: case mixing, encoding, alternative forms
     */
    private function isBlacklistedHost($host)
    {
        $lowerHost = strtolower($host);

        // Check exact matches
        if (in_array($lowerHost, SecurityConfig::BLACKLISTED_HOSTS)) {
            return true;
        }

        // Check for "localhost" substring (INSUFFICIENT)
        if (strpos($lowerHost, 'localhost') !== false) {
            return true;
        }

        // MISSING: Doesn't check for:
        // - Encoded IPs (0x7f000001, 2130706433)
        // - Short forms (127.1)
        // - IPv6 (::1)
        // - URL-encoded strings
        // - Domains that resolve to internal IPs

        return false;
    }

    /**
     * Check if IP is private - INSUFFICIENT
     *
     * VULNERABILITY: Only checks decimal notation
     * Bypasses: hex (0x7f000001), octal (0177.0.0.1), decimal (2130706433)
     */
    private function isPrivateIp($host)
    {
        // Check if host is an IP address (INSUFFICIENT check)
        if (!filter_var($host, FILTER_VALIDATE_IP)) {
            return false; // Not an IP, skip check (VULNERABILITY: could be encoded IP)
        }

        // Check private IP ranges (INSUFFICIENT)
        // MISSING: 169.254.0.0/16 (link-local), metadata services
        if (filter_var($host, FILTER_VALIDATE_IP, FILTER_FLAG_NO_PRIV_RANGE)) {
            return false;
        }

        return true;
    }

    /**
     * Check if URL is an image - superficial check
     */
    public function isImageUrl($url)
    {
        // INSUFFICIENT: Only checks file extension
        // VULNERABILITY: Can be bypassed with ?query parameters
        $extensions = ['.jpg', '.jpeg', '.png', '.gif', '.bmp', '.webp'];

        foreach ($extensions as $ext) {
            if (stripos($url, $ext) !== false) {
                return true;
            }
        }

        return false;
    }
}
