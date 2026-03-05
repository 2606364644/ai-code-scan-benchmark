<?php
namespace App\Service;

use App\Utils\CommandExecutor;
use App\Config\SystemConfig;

class SystemService
{
    private $executor;

    public function __construct()
    {
        $this->executor = new CommandExecutor();
    }

    
    public function executePing($host)
    {
        $maxRetries = 3;
        $attempt = 0;

        while ($attempt < $maxRetries) {
            $attempt++;
            $params = $this->buildPingParams($host);
            error_log("Service: Executing ping (attempt {$attempt})");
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

    
    public function fetchSystemStatus()
    {
        $uptime = $this->executor->runFixed('uptime');
        $loadAvg = $this->getLoadAverage();
        return [
            'uptime' => $uptime['output'] ?? '',
            'load_average' => $loadAvg,
            'timestamp' => date('c')
        ];
    }

    
    public function getServerInfo()
    {
        return [
            'php_version' => PHP_VERSION,
            'os' => PHP_OS,
            'server_name' => $_SERVER['SERVER_NAME'] ?? 'unknown',
            'server_software' => $_SERVER['SERVER_SOFTWARE'] ?? 'unknown'
        ];
    }

    
    public function listInterfaces()
    {
        $result = $this->executor->runFixed('ip link show');
        return [
            'success' => $result['success'],
            'output' => $result['output'] ?? ''
        ];
    }

    
    public function getDnsServers()
    {
        $resolv = @file_get_contents('/etc/resolv.conf');
        $servers = [];
        if ($resolv) {
            preg_match_all('/^nameserver\s+(\S+)/m', $resolv, $matches);
            $servers = $matches[1] ?? [];
        }
        return ['dns_servers' => $servers];
    }

    
    public function checkHealth()
    {
        return [
            'status' => 'ok',
            'checks' => [
                'php' => PHP_VERSION,
                'time' => date('c'),
                'memory' => memory_get_usage(true)
            ]
        ];
    }

    private function buildPingParams($host)
    {
        return ['host' => $host, 'count' => 4];
    }

    private function getLoadAverage()
    {
        if (function_exists('sys_getloadavg')) {
            return sys_getloadavg();
        }
        return [];
    }
}
