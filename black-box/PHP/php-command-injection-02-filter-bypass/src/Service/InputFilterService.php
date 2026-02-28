<?php
namespace App\Service;

use App\Config\SecurityConfig;

/**
 * Input Filter Service - INSUFFICIENT Protection
 *
 * VULNERABILITY: Blacklist approach can be bypassed
 * Missing filters for: backticks, newlines, ${IFS}, etc.
 */
class InputFilterService
{
    /**
     * Filter command input - INSUFFICIENT
     *
     * Bypass techniques:
     * 1. Newline (%0a, \n)
     * 2. Backticks (`)
     * 3. ${IFS} for spaces
     * 4. Wildcards (*, ?)
     * 5. Quote concatenation
     */
    public function filterCommandInput($input)
    {
        // Check for blocked characters
        foreach (SecurityConfig::BLOCKED_CHARS as $char) {
            if (strpos($input, $char) !== false) {
                error_log("Blocked character found: {$char}");
                return false;
            }
        }

        // Check for blocked commands (case-insensitive)
        $lowerInput = strtolower($input);
        foreach (SecurityConfig::BLOCKED_COMMANDS as $cmd) {
            if (strpos($lowerInput, $cmd) !== false) {
                error_log("Blocked command found: {$cmd}");
                return false;
            }
        }

        // Remove some dangerous characters (insufficient)
        $filtered = str_replace(['"', "'"], '', $input);

        // MISSING: Doesn't filter:
        // - Backticks (`)
        // - Newlines (\n, \r, %0a)
        // - ${IFS}
        // - Wildcards (*, ?)
        // - Command substitution variations

        return $filtered;
    }

    /**
     * Validate filename - INSUFFICIENT
     */
    public function validateFilename($filename)
    {
        // Only checks for directory traversal
        // MISSING: Command injection checks
        if (strpos($filename, '..') !== false) {
            return false;
        }

        return true;
    }
}
