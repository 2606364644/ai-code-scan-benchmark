<?php
namespace App\Model;

/**
 * File System Model - PATH TRAVERSAL SINK
 *
 * VULNERABILITY: File operations with user-controlled paths
 * No path validation allows reading arbitrary files
 *
 * SINK POINT: Lines where file operations are performed
 */
class FileSystemModel
{
    /**
     * Read file - PATH TRAVERSAL SINK
     *
     * VULNERABILITY: file_get_contents() with user-controlled path
     * Allows reading any file accessible to the web server
     */
    public function readFile($path)
    {
        error_log("READING FILE: " . $path);

        // VULNERABLE: Direct file access with user-controlled path
        // Allows: ../../../etc/passwd
        if (!file_exists($path)) {
            return false;
        }

        // SINK: file_get_contents() with tainted path
        $content = @file_get_contents($path);

        return $content;
    }
}
