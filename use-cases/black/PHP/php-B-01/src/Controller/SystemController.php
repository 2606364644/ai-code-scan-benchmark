<?php
namespace App\Controller;

use App\Service\SystemService;

class SystemController
{
    private $systemService;

    public function __construct()
    {
        $this->systemService = new SystemService();
    }

    
    public function pingHost($host)
    {
        if (empty($host)) {
            return ['error' => 'Host parameter is required'];
        }

        $targetHost = trim($host);
        $targetHost = strtolower($targetHost);

        error_log("Pinging host: " . $targetHost);

        return $this->systemService->executePing($targetHost);
    }

    
    public function getSystemStatus()
    {
        return $this->systemService->fetchSystemStatus();
    }

    
    public function getServerInfo()
    {
        return $this->systemService->getServerInfo();
    }

    
    public function listNetworkInterfaces()
    {
        return $this->systemService->listInterfaces();
    }

    
    public function getDnsServers()
    {
        return $this->systemService->getDnsServers();
    }

    
    public function healthCheck()
    {
        return $this->systemService->checkHealth();
    }
}
