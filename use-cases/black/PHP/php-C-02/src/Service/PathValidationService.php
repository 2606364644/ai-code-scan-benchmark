<?php
namespace App\Service;

use App\Config\ValidationConfig;

class PathValidationService
{
    
    public function isPathSafe($path)
    {

        if ($this->isAbsolutePath($path)) {
            error_log("Absolute path detected");
            return false;
        }

        return true;
    }

    
    private function isAbsolutePath($path)
    {

        if (strpos($path, '/') === 0) {
            return true;
        }

        if (preg_match('/^[a-zA-Z]:/', $path)) {
            return true;
        }

        return false;
    }

    
    public function hasAllowedExtension($filename)
    {
        $extension = strtolower(pathinfo($filename, PATHINFO_EXTENSION));

        if (in_array($extension, ValidationConfig::ALLOWED_EXTENSIONS)) {
            return true;
        }

        error_log("Extension not allowed: {$extension}");
        return false;
    }

    
    public function normalizePath($path)
    {

        $normalized = preg_replace('#/+#', '/', $path);

        $normalized = str_replace('\\', '/', $normalized);

        $normalized = str_replace("\0", '', $normalized);

        return $normalized;
    }

    
    public function sanitizeFilename($filename)
    {

        $sanitized = str_replace(['..', '/', '\\'], '', $filename);

        return $sanitized;
    }
}
