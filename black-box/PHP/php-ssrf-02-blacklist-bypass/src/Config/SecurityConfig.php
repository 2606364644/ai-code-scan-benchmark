<?php
namespace App\Config;

/**
 * Security Configuration - URL Blacklist (INSUFFICIENT)
 *
 * This configuration demonstrates a common but flawed approach to SSRF prevention:
 * Using blacklists instead of whitelists.
 *
 * VULNERABILITIES: Multiple bypass techniques exist
 */
class SecurityConfig
{
    /**
     * Blacklisted hostnames (INSUFFICIENT - can be bypassed)
     */
    const BLACKLISTED_HOSTS = [
        'localhost',
        '127.0.0.1',
        '0.0.0.0',
        '::1'
    ];

    /**
     * Blacklisted IP ranges (INSUFFICIENT - incomplete list)
     */
    const BLACKLISTED_IP_RANGES = [
        '10.0.0.0/8',
        '172.16.0.0/12',
        '192.168.0.0/16'
    ];

    /**
     * Blacklisted protocols (INSUFFICIENT - doesn't block all dangerous ones)
     */
    const BLACKLISTED_PROTOCOLS = [
        'file',
        'gopher',
        'php'
    ];

    /**
     * Allowed protocols (seems restrictive but still vulnerable)
     */
    const ALLOWED_PROTOCOLS = [
        'http',
        'https'
    ];
}
