<?php
namespace App\Model;

class HttpClient
{
    public function get($url)
    {

        error_log("EXECUTING HTTP GET: " . $url);

        $context = stream_context_create([
            'http' => [
                'method' => 'GET',
                'timeout' => 30,
                'follow_location' => true,
                'max_redirects' => 5
            ]
        ]);

        $response = @file_get_contents($url, false, $context);

        if ($response === false) {
            return ['success' => false, 'error' => 'Request failed', 'url' => $url];
        }

        return ['success' => true, 'body' => $response, 'url' => $url];
    }
}
