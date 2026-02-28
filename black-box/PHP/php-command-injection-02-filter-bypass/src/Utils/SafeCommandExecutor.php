<?php
namespace App\Utils;

/**
 * "Safe" Command Executor - STILL VULNERABLE
 *
 * VULNERABILITY: Despite filtering, commands are still constructed with
 * string concatenation, allowing filter bypass attacks.
 */
class SafeCommandExecutor
{
    /**
     * Execute ping - COMMAND INJECTION SINK
     *
     * VULNERABILITY: Input was filtered but filter was insufficient
     * Bypasses: newlines, backticks, ${IFS}
     */
    public function executePing($host)
    {
        // VULNERABLE: Still uses string concatenation
        // Filter missed: newlines, backticks, ${IFS}
        $command = "ping -c 4 {$host}";

        error_log("EXECUTING: " . $command);

        // SINK: Filtered input still vulnerable
        $output = shell_exec($command);

        return [
            'success' => $output !== null,
            'output' => $output
        ];
    }
}
