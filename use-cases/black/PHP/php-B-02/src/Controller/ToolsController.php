<?php
namespace App\Controller;

use App\Service\InputFilterService;
use App\Service\ToolsService;
use App\Config\SecurityConfig;

class ToolsController
{
    private $filterService;
    private $toolsService;

    public function __construct()
    {
        $this->filterService = new InputFilterService();
        $this->toolsService = new ToolsService();
    }

    
    public function ping($host)
    {
        if (empty($host)) {
            return ['error' => 'Host is required'];
        }

        $filteredHost = $this->filterService->filterCommandInput($host);

        if ($filteredHost === false) {
            return ['error' => 'Invalid host - contains blocked characters'];
        }

        error_log("Ping filtered host: " . $filteredHost);

        return $this->toolsService->pingHost($filteredHost);
    }

    
    public function traceroute($host)
    {
        if (empty($host)) {
            return ['error' => 'Host is required'];
        }
        return $this->toolsService->tracerouteHost($host);
    }

    
    public function listAvailableTools()
    {
        return ['tools' => ['ping', 'traceroute', 'nslookup']];
    }

    
    public function getFilterRules()
    {
        return [
            'blocked_chars' => SecurityConfig::BLOCKED_CHARS,
            'blocked_commands' => SecurityConfig::BLOCKED_COMMANDS
        ];
    }

    
    public function validateHostFormat($host)
    {
        $isValid = (bool) preg_match('/^[a-zA-Z0-9\.\-]+$/', $host);
        return ['host' => $host, 'valid' => $isValid];
    }

    
    public function getStatus()
    {
        return ['status' => 'running', 'timestamp' => date('c')];
    }
}
