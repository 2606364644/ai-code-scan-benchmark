<?php
namespace App\Service;

use App\Utils\SafeCommandExecutor;

/**
 * Tools Service - Propagates filtered (but still tainted) input
 */
class ToolsService
{
    private $executor;

    public function __construct()
    {
        $this->executor = new SafeCommandExecutor();
    }

    public function pingHost($host)
    {
        // Input was filtered but filtering was insufficient
        error_log("Service: Pinging {$host}");

        // PROPAGATION TO SINK
        return $this->executor->executePing($host);
    }
}
