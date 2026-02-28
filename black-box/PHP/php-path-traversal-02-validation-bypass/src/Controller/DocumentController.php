<?php
namespace App\Controller;

use App\Service\PathValidationService;
use App\Service\DocumentService;

/**
 * Document Controller with Path Validation (INSUFFICIENT)
 */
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

        // INSUFFICIENT: Validation can be bypassed
        if (!$this->validationService->isPathSafe($filename)) {
            return ['error' => 'Invalid filename detected'];
        }

        error_log("Viewing document: " . $filename);

        // PROPAGATION: Validated but still vulnerable
        return $this->documentService->getDocument($filename);
    }
}
