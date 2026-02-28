<?php
namespace App\Config;

/**
 * File Configuration
 */
class FileConfig
{
    // Base directory for file operations (intentionally permissive for demo)
    const BASE_DIR = '/var/www/uploads';

    // Documents directory
    const DOCS_DIR = '/var/www/documents';

    // Temp directory
    const TEMP_DIR = '/tmp';

    // Maximum file size
    const MAX_FILE_SIZE = 10485760; // 10MB

    /**
     * Get upload directory
     */
    public static function getUploadDir()
    {
        return self::BASE_DIR;
    }

    /**
     * Get documents directory
     */
    public static function getDocsDir()
    {
        return self::DOCS_DIR;
    }
}
