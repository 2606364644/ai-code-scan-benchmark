<?php
namespace App\Config;

class SecurityConfig
{
    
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

    
    const BLOCKED_COMMANDS = [
        'rm ',
        'wget ',
        'curl ',
        'nc ',
        'bash ',
        'sh '
    ];
}
