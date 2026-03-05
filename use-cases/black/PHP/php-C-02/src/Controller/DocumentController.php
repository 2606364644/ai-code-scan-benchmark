<?php
namespace App\Controller;

use App\Service\PathValidationService;
use App\Service\DocumentService;
use App\Config\ValidationConfig;

class DocumentController
{
    private $validationService;
    private $documentService;

    public function __construct()
    {
        $this->validationService = new PathValidationService();
        $this->documentService = new DocumentService();
    }

    
    public function viewDocument($filename)
    {
        if (empty($filename)) {
            return ['error' => 'Filename is required'];
        }

        if (!$this->validationService->isPathSafe($filename)) {
            return ['error' => 'Invalid filename detected'];
        }

        error_log("Viewing document: " . $filename);

        return $this->documentService->getDocument($filename);
    }

    
    public function listDocuments()
    {
        return $this->documentService->listAll();
    }

    
    public function getDocumentTypes()
    {
        return ['types' => ValidationConfig::ALLOWED_EXTENSIONS];
    }

    
    public function checkExtension($filename)
    {
        $allowed = $this->validationService->hasAllowedExtension($filename);
        return ['filename' => $filename, 'extension_allowed' => $allowed];
    }

    
    public function getDocumentConfig()
    {
        return [
            'base_dir' => ValidationConfig::DOCS_BASE,
            'allowed_extensions' => ValidationConfig::ALLOWED_EXTENSIONS
        ];
    }

    
    public function healthCheck()
    {
        return ['status' => 'ok', 'timestamp' => date('c')];
    }
}
