<?php
namespace App\Config;

/**
 * System Configuration
 */
class SystemConfig
{
    // Command timeouts
    const COMMAND_TIMEOUT = 30;

    // Working directory for file operations
    const WORK_DIR = '/tmp';

    // Paths to system utilities
    const PING_PATH = 'ping';
    const NSLOOKUP_PATH = 'nslookup';
    const DIG_PATH = 'dig';
    const CONVERT_PATH = 'convert'; // ImageMagick

    /**
     * Get ping command template
     */
    public static function getPingCommand()
    {
        return self::PING_PATH . ' -c 4';
    }

    /**
     * Get DNS lookup command template
     */
    public static function getDnsCommand()
    {
        return self::NSLOOKUP_PATH;
    }
}
