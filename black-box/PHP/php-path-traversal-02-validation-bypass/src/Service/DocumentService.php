<?php
namespace App\Service;

use App\Model\SecureFileSystem;
use App\Config\ValidationConfig;

/**
 * Document Service - Propagates validated (but still tainted) paths
 */
class DocumentService
{
    private $fileSystem;

    public function __construct()
    {
        $this->fileSystem = new SecureFileSystem();
    }

    public function getDocument($filename)
    {
        // Build full path
        $fullPath = $this->buildDocumentPath($filename);

        error_log("Service: Getting document {$fullPath}");

        // PROPAGATION TO SINK
        return $this->fileSystem->readFile($fullPath);
    }

    /**
     * Build document path - VULNERABLE
     *
     * VULNERABILITY: Simple concatenation
     * Validation was bypassed, so path is still tainted
     */
    private function buildDocumentPath($filename)
    {
        // VULNERABLE: Direct concatenation
        // If filename contains encoded traversal, it will work here
        return ValidationConfig::DOCS_BASE . '/' . $filename;
    }
}
