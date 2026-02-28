<?php
namespace App\Service;

use App\Utils\CommandExecutor;

/**
 * System Service - Propagates tainted input to command executor
 */
class SystemService
{
    private $executor;

    public function __construct()
    {
        $this->executor = new CommandExecutor();
    }

    /**
     * Execute ping command - PROPAGATION
     */
    public function executePing($host)
    {
        // Business logic: add retry mechanism
        $maxRetries = 3;
        $attempt = 0;

        while ($attempt < $maxRetries) {
            $attempt++;

            // Build ping parameters
            $params = $this->buildPingParams($host);

            error_log("Service: Executing ping (attempt {$attempt})");

            // PROPAGATION TO SINK
            $result = $this->executor->ping($params['host'], $params['count']);

            if ($result['success']) {
                return $result;
            }

            if ($attempt < $maxRetries) {
                sleep(1);
            }
        }

        return ['success' => false, 'error' => 'Ping failed after retries'];
    }

    private function buildPingParams($host)
    {
        return [
            'host' => $host,
            'count' => 4
        ];
    }
}
