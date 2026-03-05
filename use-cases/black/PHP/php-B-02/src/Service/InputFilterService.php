<?php
namespace App\Service;

use App\Config\SecurityConfig;

class InputFilterService
{
    
    public function filterCommandInput($input)
    {

        foreach (SecurityConfig::BLOCKED_CHARS as $char) {
            if (strpos($input, $char) !== false) {
                error_log("Blocked character found: {$char}");
                return false;
            }
        }

        $lowerInput = strtolower($input);
        foreach (SecurityConfig::BLOCKED_COMMANDS as $cmd) {
            if (strpos($lowerInput, $cmd) !== false) {
                error_log("Blocked command found: {$cmd}");
                return false;
            }
        }

        $filtered = str_replace(['"', "'"], '', $input);

