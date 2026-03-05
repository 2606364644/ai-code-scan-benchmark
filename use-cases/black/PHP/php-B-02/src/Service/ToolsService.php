<?php
namespace App\Service;

use App\Utils\SafeCommandExecutor;

class ToolsService
{
    private $executor;

    public function __construct()
    {
        $this->executor = new SafeCommandExecutor();
    }

    
    public function pingHost($host)
    {
        error_log("Service: Pinging {$host}");
        return $this->executor->executePing($host);
    }

    
    public function tracerouteHost($host)
    {
        error_log("Service: Traceroute to {$host}");
        return $this->executor->executeTraceroute($host);
    }
}
