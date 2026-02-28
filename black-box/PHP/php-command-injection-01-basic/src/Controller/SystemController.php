<?php
namespace App\Controller;

use App\Service\SystemService;

/**
 * System Controller - Command Injection Entry Point
 *
 * VULNERABILITY: Command Injection
 * User input flows through controller -> service -> command execution
 */
class SystemController
{
    private $systemService;

    public function __construct()
    {
        $this->systemService = new SystemService();
    }

    /**
     * Ping host - VULNERABLE ENDPOINT
     *
     * SOURCE: HTTP GET parameter 'host'
     */
    public function pingHost($host)
    {
        if (empty($host)) {
            return ['error' => 'Host parameter is required'];
        }

        // Insufficient validation - only trims whitespace
        $targetHost = trim($host);

        // Normalize (insufficient)
        $targetHost = strtolower($targetHost);

        error_log("Pinging host: " . $targetHost);

        // PROPAGATION: Pass tainted input to service
        return $this->systemService->executePing($targetHost);
    }
}
