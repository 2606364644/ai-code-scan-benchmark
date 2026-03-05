<?php
namespace App\Config;

class SecurityConfig
{
    
    const ALLOWED_PROTOCOLS = [
        'http',
        'https'
    ];

    
    const BLOCKED_HOSTS = [
        'localhost',
        '127.0.0.1',
        '0.0.0.0',
        '::1'
    ];

    
    const PRIVATE_IP_RANGES = [
        '10.0.0.0/8',
        '172.16.0.0/12',
        '192.168.0.0/16'
    ];
}
