<?php
namespace App\Config;

/**
 * HTTP Client Configuration
 */
class HttpConfig
{
    // Default timeout for HTTP requests
    const DEFAULT_TIMEOUT = 30;

    // Maximum redirects to follow
    const MAX_REDIRECTS = 5;

    // User agent string
    const USER_AGENT = 'PHP-SSRF-Test/1.0';

    /**
     * Get default HTTP context options
     *
     * @return array
     */
    public static function getDefaultOptions()
    {
        return [
            'timeout' => self::DEFAULT_TIMEOUT,
            'max_redirects' => self::MAX_REDIRECTS,
            'user_agent' => self::USER_AGENT,
            'follow_location' => true
        ];
    }

    /**
     * Get allowed protocols (intentionally permissive for vulnerability demonstration)
     *
     * @return array
     */
    public static function getAllowedProtocols()
    {
        // DANGEROUS: Allows all protocols including file://, gopher://, etc.
        return ['http', 'https', 'ftp', 'file', 'gopher'];
    }
}
