<?php
namespace App\Service;

use App\Config\ValidationConfig;

/**
 * Path Validation Service - INSUFFICIENT Protection
 *
 * VULNERABILITY: Multiple bypass techniques
 * 1. URL encoding not decoded before check
 * 2. Null bytes not handled
 * 3. Absolute paths partially checked
 * 4. Case sensitivity issues
 */
class PathValidationService
{
    /**
     * Check if path is safe - INSUFFICIENT
     *
     * Bypasses:
     * - URL encoded: %2e%2e%2f
     * - Double encoded: %252e
     * - Null byte: %00
     * - Absolute paths with allowed extensions
     */
    public function isPathSafe($path)
    {
        // INSUFFICIENT: Checks against blocked patterns
        // But doesn't decode URL encoding first!
        foreach (ValidationConfig::BLOCKED_PATTERNS as $pattern) {
            if (stripos($path, $pattern) !== false) {
                error_log("Blocked pattern detected: {$pattern}");
                return false;
            }
        }

        // INSUFFICIENT: Only checks for obvious absolute paths
        // Doesn't handle all cases
        if ($this->isAbsolutePath($path)) {
            error_log("Absolute path detected");
            return false;
        }

        // Passed checks (but checks were insufficient)
        return true;
    }

    /**
     * Check if path is absolute - INSUFFICIENT
     *
     * VULNERABILITY: Only checks common patterns
     * Misses: \\server\share, file://, etc.
     */
    private function isAbsolutePath($path)
    {
        // Check for Unix absolute path
        if (strpos($path, '/') === 0) {
            return true;
        }

        // Check for Windows absolute path (C:\, D:\, etc.)
        if (preg_match('/^[a-zA-Z]:/', $path)) {
            return true;
        }

        // MISSING: UNC paths, file:// URLs, etc.
        return false;
    }

    /**
     * Check file extension - INSUFFICIENT
     *
     * VULNERABILITY: Null byte can bypass this check
     * Example: allowed.txt%00../../../etc/passwd
     */
    public function hasAllowedExtension($filename)
    {
        $extension = strtolower(pathinfo($filename, PATHINFO_EXTENSION));

        // Check against whitelist
        if (in_array($extension, ValidationConfig::ALLOWED_EXTENSIONS)) {
            return true;
        }

        error_log("Extension not allowed: {$extension}");
        return false;
    }

    /**
     * Normalize path - INSUFFICIENT
     *
     * VULNERABILITY: Normalization happens AFTER validation
     * Should be done BEFORE validation
     */
    public function normalizePath($path)
    {
        // Remove duplicate slashes
        $normalized = preg_replace('#/+#', '/', $path);

        // Convert backslashes to forward slashes
        $normalized = str_replace('\\', '/', $normalized);

        // Remove null bytes (too late if validation already passed!)
        $normalized = str_replace("\0", '', $normalized);

        // STILL VULNERABLE: URL decoding not performed
        return $normalized;
    }

    /**
     * Sanitize filename - INSUFFICIENT
     */
    public function sanitizeFilename($filename)
    {
        // Remove some dangerous characters
        $sanitized = str_replace(['..', '/', '\\'], '', $filename);

        // INSUFFICIENT: Can be bypassed with encoding
        return $sanitized;
    }
}
