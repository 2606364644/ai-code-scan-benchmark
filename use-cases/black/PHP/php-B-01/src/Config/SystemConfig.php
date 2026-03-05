<?php
namespace App\Config;

class SystemConfig
{

    const COMMAND_TIMEOUT = 30;

    const WORK_DIR = '/tmp';

    const PING_PATH = 'ping';
    const NSLOOKUP_PATH = 'nslookup';
    const DIG_PATH = 'dig';
    const CONVERT_PATH = 'convert';

    
    public static function getPingCommand()
    {
        return self::PING_PATH . ' -c 4';
    }

    
    public static function getDnsCommand()
    {
        return self::NSLOOKUP_PATH;
    }
}
