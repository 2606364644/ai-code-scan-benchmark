<?php
namespace App\Config;

/**
 * Validation Configuration - INSUFFICIENT Path Protection
 */
class ValidationConfig
{
    /**
     * Allowed file extensions (whitelist)
     */
    const ALLOWED_EXTENSIONS = [
        'txt',
        'pdf',
        'doc',
        'docx',
        'jpg',
        'png'
    ];

    /**
     * Base documents directory
     */
    const DOCS_BASE = '/var/www/documents';

    /**
     * Blocked patterns (INSUFFICIENT - can be bypassed)
     */
    const BLOCKED_PATTERNS = [
        '../',
        '..\\',
        '/etc/',
        '/var/',
        '/usr/'
    ];
}
