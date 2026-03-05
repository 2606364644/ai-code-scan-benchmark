<?php
namespace App\Config;

class FileConfig
{

    const BASE_DIR = '/var/www/uploads';

    const DOCS_DIR = '/var/www/documents';

    const TEMP_DIR = '/tmp';

    const MAX_FILE_SIZE = 10485760;

    
    public static function getUploadDir()
    {
        return self::BASE_DIR;
    }

    
    public static function getDocsDir()
    {
        return self::DOCS_DIR;
    }
}
