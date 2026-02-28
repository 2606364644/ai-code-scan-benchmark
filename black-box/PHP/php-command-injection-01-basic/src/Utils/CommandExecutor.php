<?php
namespace App\Utils;

/**
 * Command Executor - COMMAND INJECTION SINK
 *
 * VULNERABILITY: Executes shell commands with user-controlled input
 * Uses shell_exec() with string concatenation
 */
class CommandExecutor
{
    /**
     * Execute ping command - COMMAND INJECTION SINK
     *
     * VULNERABILITY: Direct string concatenation in shell command
     */
    public function ping($host, $count = 4)
    {
        // VULNERABLE: User input directly concatenated into shell command
        $command = "ping -c {$count} {$host}";

        error_log("EXECUTING COMMAND: " . $command);

        // SINK: shell_exec() with user-controlled command
        $output = shell_exec($command);

        return [
            'success' => $output !== null,
            'output' => $output,
            'command' => $command
        ];
    }
}
