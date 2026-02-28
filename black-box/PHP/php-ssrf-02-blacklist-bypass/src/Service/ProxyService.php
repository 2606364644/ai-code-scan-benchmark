<?php
namespace App\Service;

use App\Model\HttpClient;

/**
 * Proxy Service - Propagates insufficiently validated URLs
 */
class ProxyService
{
    private $httpClient;

    public function __construct()
    {
        $this->httpClient = new HttpClient();
    }

    public function fetchRemoteContent($url)
    {
        // URL passed validation (but validation was insufficient)
        error_log("Service: Fetching " . $url);

        // PROPAGATION TO SINK: URL still tainted despite validation
        return $this->httpClient->get($url);
    }
}
