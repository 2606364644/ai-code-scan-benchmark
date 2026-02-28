<?php
namespace App\Service;

use App\Model\FileSystemModel;
use App\Config\FileConfig;

/**
 * File Service - Propagates tainted paths to file operations
 */
class FileService
{
    private $fileSystem;

    public function __construct()
    {
        $this->fileSystem = new FileSystemModel();
    }

    /**
     * Read file content - PROPAGATION
     */
    public function readFileContent($filename)
    {
        // Business logic: construct full path
        $fullPath = $this->buildFilePath($filename);

        // Add file metadata
        $metadata = $this->getFileMetadata($fullPath);

        error_log("Service: Reading file at {$fullPath}");

        // PROPAGATION TO SINK
        $content = $this->fileSystem->readFile($fullPath);

        return [
            'success' => $content !== false,
            'content' => $content,
            'metadata' => $metadata
        ];
    }

    /**
     * Build file path - VULNERABLE
     * Direct concatenation allows path traversal
     */
    private function buildFilePath($filename)
    {
        // VULNERABLE: Direct concatenation
        return FileConfig::getUploadDir() . '/' . $filename;
    }

    /**
     * Get file metadata
     */
    private function getFileMetadata($path)
    {
        return [
            'requested_at' => date('Y-m-d H:i:s'),
            'path' => $path
        ];
    }
}
