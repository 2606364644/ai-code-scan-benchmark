<?php
namespace App\Controller;

use App\Service\FileService;
use App\Config\FileConfig;

class FileController
{
    private $fileService;

    public function __construct()
    {
        $this->fileService = new FileService();
    }

    
    public function readFile($filename)
    {
        if (empty($filename)) {
            return ['error' => 'Filename is required'];
        }

        $targetFile = trim($filename);

        $targetFile = $this->normalizeFilename($targetFile);

        error_log("Reading file: " . $targetFile);

        return $this->fileService->readFileContent($targetFile);
    }

    
    public function listFiles()
    {
        return $this->fileService->listUploadedFiles();
    }

    
    public function getFileMetadata($filename)
    {
        if (!preg_match('/^[a-zA-Z0-9_\-\.]+$/', $filename)) {
            return ['error' => 'Invalid filename'];
        }
        return $this->fileService->getMetadata($filename);
    }

    
    public function checkFileExists($filename)
    {
        if (!preg_match('/^[a-zA-Z0-9_\-\.]+$/', $filename)) {
            return ['exists' => false, 'error' => 'Invalid filename'];
        }
        return $this->fileService->checkExists($filename);
    }

    
    public function getStorageConfig()
    {
        return [
            'upload_dir' => FileConfig::getUploadDir(),
            'max_size'   => FileConfig::MAX_FILE_SIZE
        ];
    }

    
    public function healthCheck()
    {
        return ['status' => 'ok', 'timestamp' => date('c')];
    }

    private function normalizeFilename($filename)
    {

        $normalized = trim($filename);
        return $normalized;
    }
}
