<?php
namespace App\Controller;

use App\Service\FileService;

/**
 * File Controller - Path Traversal Entry Point
 *
 * VULNERABILITY: Path Traversal
 * User-controlled filenames flow to file operations without validation
 */
class FileController
{
    private $fileService;

    public function __construct()
    {
        $this->fileService = new FileService();
    }

    /**
     * Read file - VULNERABLE ENDPOINT
     *
     * SOURCE: HTTP GET parameter 'file'
     */
    public function readFile($filename)
    {
        if (empty($filename)) {
            return ['error' => 'Filename is required'];
        }

        // Insufficient validation - only trims
        $targetFile = trim($filename);

        // Some processing (insufficient)
        $targetFile = $this->normalizeFilename($targetFile);

        error_log("Reading file: " . $targetFile);

        // PROPAGATION: Pass tainted filename to service
        return $this->fileService->readFileContent($targetFile);
    }

    /**
     * Normalize filename - INSUFFICIENT
     * Only does basic formatting
     */
    private function normalizeFilename($filename)
    {
        // Remove leading/trailing whitespace
        $normalized = trim($filename);

        // Convert backslashes to forward slashes (doesn't prevent traversal!)
        $normalized = str_replace('\\', '/', $normalized);

        // STILL VULNERABLE: Allows ../
        return $normalized;
    }
}
