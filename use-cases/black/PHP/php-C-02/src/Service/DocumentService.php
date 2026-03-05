<?php
namespace App\Service;

use App\Model\SecureFileSystem;
use App\Config\ValidationConfig;

class DocumentService
{
    private $fileSystem;

    public function __construct()
    {
        $this->fileSystem = new SecureFileSystem();
    }

    
    public function getDocument($filename)
    {
        $fullPath = $this->buildDocumentPath($filename);

        error_log("Service: Getting document {$fullPath}");

        return $this->fileSystem->readFile($fullPath);
    }

    
    public function listAll()
    {
        $dir = ValidationConfig::DOCS_BASE;
        $files = [];
        if (is_dir($dir)) {
            foreach (scandir($dir) as $f) {
                if ($f !== '.' && $f !== '..') {
                    $files[] = $f;
                }
            }
        }
        return ['documents' => $files];
    }

    private function buildDocumentPath($filename)
    {

        return ValidationConfig::DOCS_BASE . '/' . $filename;
    }
}
