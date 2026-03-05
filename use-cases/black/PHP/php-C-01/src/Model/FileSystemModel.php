<?php
namespace App\Model;

class FileSystemModel
{
    
    public function readFile($path)
    {
        error_log("READING FILE: " . $path);

        if (!file_exists($path)) {
            return false;
        }

        $content = @file_get_contents($path);

        return $content;
    }
}
