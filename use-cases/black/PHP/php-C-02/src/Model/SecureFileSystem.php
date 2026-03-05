<?php
namespace App\Model;

class SecureFileSystem
{
    
    public function readFile($path)
    {
        error_log("READING FILE: " . $path);

        if (!$this->quickSecurityCheck($path)) {
            return ['success' => false, 'error' => 'Security check failed'];
        }

        if (!file_exists($path)) {
            return ['success' => false, 'error' => 'File not found'];
        }

        $content = @file_get_contents($path);

        return [
            'success' => $content !== false,
            'content' => $content,
            'path' => $path
        ];
    }

    
    private function quickSecurityCheck($path)
    {

        if (strpos($path, '..') !== false) {
            error_log("Security check failed");
            return false;
        }

        return true;
    }
}
