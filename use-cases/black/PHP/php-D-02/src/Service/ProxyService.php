<?php
namespace App\Service;

use App\Model\HttpClient;

class ProxyService
{
    private $httpClient;

    public function __construct()
    {
        $this->httpClient = new HttpClient();
    }

    public function fetchRemoteContent($url)
    {

        error_log("Service: Fetching " . $url);

        return $this->httpClient->get($url);
    }
}
