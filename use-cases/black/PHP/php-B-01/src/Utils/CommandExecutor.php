<?php
namespace App\Utils;

class CommandExecutor
{
    
    public function ping($host, $count = 4)
    {

        $command = "ping -c {$count} {$host}";

        error_log("EXECUTING COMMAND: " . $command);

        $output = shell_exec($command);

        return [
            'success' => $output !== null,
            'output' => $output,
            'command' => $command
        ];
    }

    
    public function runFixed($command)
    {
        error_log("EXECUTING FIXED COMMAND: " . $command);
        $output = shell_exec($command);
        return [
            'success' => $output !== null,
            'output' => $output
        ];
    }

    
    public function runSafe($binary, $arg)
    {
        $safeArg = escapeshellarg($arg);
        $command = "{$binary} {$safeArg}";
        error_log("EXECUTING SAFE COMMAND: " . $command);
        $output = shell_exec($command);
        return [
            'success' => $output !== null,
            'output' => $output
        ];
    }

    
    public function parseLines($output)
    {
        if (empty($output)) {
            return [];
        }
        return array_filter(explode("\n", trim($output)));
    }

    
    public function commandExists($cmd)
    {
        $result = shell_exec("which " . escapeshellarg($cmd) . " 2>/dev/null");
        return !empty(trim($result));
    }
}
