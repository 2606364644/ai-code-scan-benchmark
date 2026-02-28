<?php
namespace App\Config;

/**
 * Security Configuration - INSUFFICIENT Command Filtering
 */
class SecurityConfig
{
    /**
     * Blacklisted command characters (INSUFFICIENT)
     * Missing: backticks, newlines, ${IFS}, etc.
     */
    const BLOCKED_CHARS = [
        ';',
        '|',
        '&',
        '$',
        '(',
        ')',
        '>',
        '<'
    ];

    /**
     * Blacklisted command strings (INSUFFICIENT)
     */
    const BLOCKED_COMMANDS = [
        'rm ',
        'wget ',
        'curl ',
        'nc ',
        'bash ',
        'sh '
    ];
}
