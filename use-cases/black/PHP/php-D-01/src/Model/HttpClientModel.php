<?php
namespace App\Model;

use App\Config\HttpConfig;

class HttpClientModel
{
    private $config;

    public function __construct()
    {
        $this->config = HttpConfig::getDefaultOptions();
    }

    
    public function get($url, $headers = [], $maxRetries = 1)
    {

        $context = $this->buildContext('GET', $headers, []);

        error_log("HTTP GET: " . $url);

        $response = $this->executeRequest($url, $context, $maxRetries);

        return $response;
    }

    
    private function executeRequest($url, $context, $maxRetries)
    {
        $attempt = 0;
        $lastError = null;

        while ($attempt < $maxRetries) {
            $attempt++;

            try {

                $responseBody = @file_get_contents($url, false, $context);

                if ($responseBody === false) {
                    $error = error_get_last();
                    $lastError = $error['message'] ?? 'Unknown error';

                    error_log("Request failed (attempt {$attempt}): " . $lastError);

                    if ($attempt < $maxRetries) {

                        usleep(500000);
                        continue;
                    }

                    return [
                        'success' => false,
                        'error' => $lastError,
                        'url' => $url
                    ];
                }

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

    
    private function buildContext($method, $headers, $content)
    {
        $options = [
            'http' => [
                'method' => $method,
                'header' => $this->buildHeaderString($headers),
                'timeout' => $this->config['timeout'],
                'follow_location' => $this->config['follow_location'],
                'max_redirects' => $this->config['max_redirects'],
                'user_agent' => $this->config['user_agent'],
                'ignore_errors' => true
            ]
        ];

        if ($content !== null) {
            $options['http']['content'] = $content;
        }

        return stream_context_create($options);
    }

    
    private function buildHeaderString($headers)
    {
        $headerLines = [];
        foreach ($headers as $key => $value) {
            $headerLines[] = "{$key}: {$value}";
        }
        return implode("\r\n", $headerLines);
    }

    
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
