<?php
namespace App\Model;

/**
 * HTTP Client - SSRF SINK (despite validation attempt)
 *
 * VULNERABILITY: Executes requests to URLs that passed insufficient validation
 * The blacklist validation in UrlValidationService can be bypassed, so tainted
 * URLs still reach this sink point.
 */
class HttpClient
{
    public function get($url)
    {
        // SINK: User-controlled URL (bypassed validation)
        error_log("EXECUTING HTTP GET: " . $url);

        $context = stream_context_create([
            'http' => [
                'method' => 'GET',
                'timeout' => 30,
                'follow_location' => true, // DANGEROUS: Follows redirects (bypass technique)
                'max_redirects' => 5
            ]
        ]);

        // VULNERABLE: URL passed blacklist but blacklist was insufficient
        $response = @file_get_contents($url, false, $context);

        if ($response === false) {
            return ['success' => false, 'error' => 'Request failed', 'url' => $url];
        }

        return ['success' => true, 'body' => $response, 'url' => $url];
    }
}
