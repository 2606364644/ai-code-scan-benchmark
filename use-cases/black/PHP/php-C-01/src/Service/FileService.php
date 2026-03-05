<?php
namespace App\Service;

use App\Model\FileSystemModel;
use App\Config\FileConfig;

class FileService
{
    private $fileSystem;

    public function __construct()
    {
        $this->fileSystem = new FileSystemModel();
    }

    
    public function readFileContent($filename)
    {
        $fullPath = $this->buildFilePath($filename);

        $metadata = $this->getFileMetadata($fullPath);

        error_log("Service: Reading file at {$fullPath}");

        $content = $this->fileSystem->readFile($fullPath);

        return [
            'success' => $content !== false,
            'content' => $content,
            'metadata' => $metadata
        ];
    }

    
    public function listUploadedFiles()
    {
        $dir = FileConfig::getUploadDir();
        $files = [];
        if (is_dir($dir)) {
            foreach (scandir($dir) as $f) {
                if ($f !== '.' && $f !== '..') {
                    $files[] = $f;
                }
            }
        }
        return ['files' => $files, 'dir' => $dir];
    }

    
    public function getMetadata($filename)
    {
        $fullPath = FileConfig::getUploadDir() . '/' . $filename;
        return [
            'filename' => $filename,
            'exists'   => file_exists($fullPath),
            'size'     => file_exists($fullPath) ? filesize($fullPath) : null,
            'mtime'    => file_exists($fullPath) ? date('c', filemtime($fullPath)) : null
        ];
    }

    
    public function checkExists($filename)
    {
        $fullPath = FileConfig::getUploadDir() . '/' . $filename;
        return ['filename' => $filename, 'exists' => file_exists($fullPath)];
    }

    private function buildFilePath($filename)
    {

        return FileConfig::getUploadDir() . '/' . $filename;
    }

    private function getFileMetadata($path)
    {
        return [
            'requested_at' => date('Y-m-d H:i:s'),
            'path' => $path
        ];
    }
}
