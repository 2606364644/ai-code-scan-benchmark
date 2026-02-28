<?php
namespace App\Controller;

use App\Service\WebhookService;

/**
 * Webhook Controller - Entry Point for SSRF Vulnerability
 *
 * VULNERABILITY: SSRF (Server-Side Request Forgery)
 * This controller accepts user-provided URLs and passes them to services
 * that make HTTP requests without proper validation.
 *
 * Attack scenarios:
 * 1. Access internal services (http://localhost:8080/admin)
 * 2. Cloud metadata services (http://169.254.169.254/latest/meta-data/)
 * 3. Port scanning (http://internal-server:3306)
 * 4. File system access (file:///etc/passwd)
 */
class WebhookController
{
    private $webhookService;

    public function __construct()
    {
        $this->webhookService = new WebhookService();
    }

    /**
     * Fetch content from user-provided URL - VULNERABLE ENDPOINT
     *
     * SOURCE: HTTP GET parameter 'url'
     * PROPAGATION: url -> service layer
     *
     * @param string $url - Tainted: User-controlled URL
     * @return array
     */
    public function fetchContent($url)
    {
        // Minimal validation (insufficient)
        if (empty($url)) {
            return ['error' => 'URL parameter is required'];
        }

        // Basic normalization (still tainted)
        $normalizedUrl = $this->normalizeUrl($url);

        error_log("Fetching content from: " . $normalizedUrl);

        // PROPAGATION: Pass tainted URL to service
        return $this->webhookService->fetchExternalContent($normalizedUrl);
    }

    /**
     * Normalize URL - INSUFFICIENT protection
     * Only does basic formatting, doesn't prevent SSRF
     *
     * @param string $url - Tainted URL
     * @return string - Still tainted
     */
    private function normalizeUrl($url)
    {
        // Remove whitespace
        $normalized = trim($url);

        // Convert to lowercase (insufficient for security)
        $normalized = strtolower($normalized);

        // STILL VULNERABLE: No validation of scheme, host, or port
        return $normalized;
    }
}
