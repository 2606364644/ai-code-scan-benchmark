<?php
namespace App\Model;

/**
 * "Secure" File System - STILL VULNERABLE
 *
 * VULNERABILITY: Despite validation attempts, encoded paths reach here
 * and PHP functions automatically decode them.
 *
 * SINK POINT: File operations with bypassed validation
 */
class SecureFileSystem
{
    /**
     * Read file - PATH TRAVERSAL SINK
     *
     * VULNERABILITY: Validation was bypassed
     * PHP automatically handles URL-encoded paths
     */
    public function readFile($path)
    {
        error_log("READING FILE: " . $path);

        // Additional "security" check (too late, too insufficient)
        if (!$this->quickSecurityCheck($path)) {
            return ['success' => false, 'error' => 'Security check failed'];
        }

        if (!file_exists($path)) {
            return ['success' => false, 'error' => 'File not found'];
        }

        // SINK: file_get_contents() with path that bypassed validation
        // URL-encoded sequences get automatically decoded
        $content = @file_get_contents($path);

        return [
            'success' => $content !== false,
            'content' => $content,
            'path' => $path
        ];
    }

    /**
     * Quick security check - INSUFFICIENT
     *
     * VULNERABILITY: Only checks decoded path
     * But by this time, encoding has served its purpose
     */
    private function quickSecurityCheck($path)
    {
        // Check for obvious traversal in DECODED path
        // But validation was already bypassed at controller level
        if (strpos($path, '..') !== false) {
            error_log("Late detection of path traversal");
            return false; // Too late!
        }

        return true;
    }
}
