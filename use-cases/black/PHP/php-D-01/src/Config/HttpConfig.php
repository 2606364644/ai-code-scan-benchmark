<?php
namespace App\Config;

class HttpConfig
{

    const DEFAULT_TIMEOUT = 30;

    const MAX_REDIRECTS = 5;

    const USER_AGENT = 'PHP-HttpClient/1.0';

    
    public static function getDefaultOptions()
    {
        return [
            'timeout' => self::DEFAULT_TIMEOUT,
            'max_redirects' => self::MAX_REDIRECTS,
            'user_agent' => self::USER_AGENT,
            'follow_location' => true
        ];
    }

    
    public static function getAllowedProtocols()
    {

        return ['http', 'https', 'ftp', 'file', 'gopher'];
    }
}
