<?php
namespace App\Model;

use App\Config\HttpConfig;

/**
 * HTTP Client Model - SSRF SINK POINT
 *
 * VULNERABILITY: Server-Side Request Forgery (SSRF)
 * This model makes HTTP requests to user-controlled URLs without validation.
 *
 * The tainted URL data reaches this point and is used to make actual HTTP requests,
 * allowing attackers to:
 * - Access internal services
 * - Scan internal network ports
 * - Access cloud metadata services
 * - Bypass firewall rules
 * - Read local files via file:// protocol
 *
 * SINK POINT: Lines where HTTP requests are made with user-controlled URLs
 */
class HttpClientModel
{
    private $config;

    public function __construct()
    {
        $this->config = HttpConfig::getDefaultOptions();
    }

    /**
     * Make HTTP GET request - SSRF SINK
     *
     * VULNERABILITY: Uses user-controlled URL directly in file_get_contents()
     * No validation of URL scheme, host, or port
     *
     * @param string $url - TAINTED: User-controlled URL
     * @param array $headers - Request headers
     * @param int $maxRetries - Maximum retry attempts
     * @return array Response data
     */
    public function get($url, $headers = [], $maxRetries = 1)
    {
        // Build HTTP context with headers
        $context = $this->buildContext('GET', $headers, []);

        error_log("HTTP GET: " . $url);

        // VULNERABLE: Direct use of user-controlled URL
        // file_get_contents() supports multiple protocols: http://, https://, file://, ftp://, etc.
        // This allows SSRF attacks
        $response = $this->executeRequest($url, $context, $maxRetries);

        return $response;
    }

    /**
     * Execute HTTP request - MAIN SSRF SINK POINT
     *
     * VULNERABILITY: Direct use of file_get_contents() with user URL
     * No validation of:
     * - URL scheme (allows file://, gopher://, etc.)
     * - Hostname (allows localhost, 127.0.0.1, internal IPs, cloud metadata)
     * - Port (allows scanning any port)
     *
     * @param string $url - TAINTED: User-controlled URL
     * @param resource $context - HTTP context
     * @param int $maxRetries - Retry count
     * @return array Response data
     */
    private function executeRequest($url, $context, $maxRetries)
    {
        $attempt = 0;
        $lastError = null;

        while ($attempt < $maxRetries) {
            $attempt++;

            try {
                // VULNERABLE: file_get_contents() with user-controlled URL
                // This is the critical SSRF sink point
                // Allows access to:
                // - http://localhost - Internal services
                // - http://169.254.169.254/latest/meta-data/ - AWS metadata
                // - http://metadata.google.internal/ - GCP metadata
                // - file:///etc/passwd - Local file system
                // - gopher://internal:9000 - Protocol smuggling
                $responseBody = @file_get_contents($url, false, $context);

                if ($responseBody === false) {
                    $error = error_get_last();
                    $lastError = $error['message'] ?? 'Unknown error';

                    error_log("Request failed (attempt {$attempt}): " . $lastError);

                    if ($attempt < $maxRetries) {
                        // Wait before retry
                        usleep(500000); // 0.5 seconds
                        continue;
                    }

                    return [
                        'success' => false,
                        'error' => $lastError,
                        'url' => $url
                    ];
                }

                // Parse response headers
                $headers = $this->parseResponseHeaders($http_response_header ?? []);

                return [
                    'success' => true,
                    'body' => $responseBody,
                    'headers' => $headers,
                    'url' => $url,
                    'length' => strlen($responseBody)
                ];

            } catch (\Exception $e) {
                $lastError = $e->getMessage();
                error_log("Exception in request (attempt {$attempt}): " . $lastError);

                if ($attempt >= $maxRetries) {
                    return [
                        'success' => false,
                        'error' => $lastError,
                        'url' => $url
                    ];
                }
            }
        }

        return [
            'success' => false,
            'error' => $lastError ?? 'Max retries exceeded',
            'url' => $url
        ];
    }

    /**
     * Build HTTP context for request
     *
     * @param string $method - HTTP method
     * @param array $headers - Headers
     * @param string|null $content - Request body
     * @return resource HTTP context
     */
    private function buildContext($method, $headers, $content)
    {
        $options = [
            'http' => [
                'method' => $method,
                'header' => $this->buildHeaderString($headers),
                'timeout' => $this->config['timeout'],
                'follow_location' => $this->config['follow_location'], // DANGEROUS: Follows redirects
                'max_redirects' => $this->config['max_redirects'],
                'user_agent' => $this->config['user_agent'],
                'ignore_errors' => true // Get response even on HTTP errors
            ]
        ];

        if ($content !== null) {
            $options['http']['content'] = $content;
        }

        return stream_context_create($options);
    }

    /**
     * Build header string for HTTP context
     *
     * @param array $headers
     * @return string
     */
    private function buildHeaderString($headers)
    {
        $headerLines = [];
        foreach ($headers as $key => $value) {
            $headerLines[] = "{$key}: {$value}";
        }
        return implode("\r\n", $headerLines);
    }

    /**
     * Parse response headers
     *
     * @param array $headerArray
     * @return array
     */
    private function parseResponseHeaders($headerArray)
    {
        $headers = [];
        foreach ($headerArray as $header) {
            $parts = explode(':', $header, 2);
            if (count($parts) === 2) {
                $headers[trim($parts[0])] = trim($parts[1]);
            }
        }
        return $headers;
    }
}
