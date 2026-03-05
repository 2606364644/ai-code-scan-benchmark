<?php
namespace App\Utils;

class SafeCommandExecutor
{
    
    public function executePing($host)
    {

        $command = "ping -c 4 {$host}";

        error_log("EXECUTING: " . $command);

        $output = shell_exec($command);

        return [
            'success' => $output !== null,
            'output' => $output
        ];
    }

    
    public function executeTraceroute($host)
    {
        $safeHost = escapeshellarg($host);
        $command = "traceroute {$safeHost}";
        error_log("EXECUTING SAFE: " . $command);
        $output = shell_exec($command);
        return [
            'success' => $output !== null,
            'output' => $output
        ];
    }

    
    public function parseOutput($output)
    {
        if (empty($output)) {
            return [];
        }
        return array_values(array_filter(explode("\n", trim($output))));
    }

    
    public function isCommandAvailable($cmd)
    {
        $result = shell_exec("which " . escapeshellarg($cmd) . " 2>/dev/null");
        return !empty(trim($result ?? ''));
    }

    
    public function getTimeout()
    {
        return 30;
    }
}
