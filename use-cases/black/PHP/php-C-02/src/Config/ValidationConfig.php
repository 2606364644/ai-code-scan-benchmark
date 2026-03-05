<?php
namespace App\Config;

class ValidationConfig
{
    
    const ALLOWED_EXTENSIONS = [
        'txt',
        'pdf',
        'doc',
        'docx',
        'jpg',
        'png'
    ];

    
    const DOCS_BASE = '/var/www/documents';

    
    const BLOCKED_PATTERNS = [
        '../',
        '..\\',
        '/etc/',
        '/var/',
        '/usr/'
    ];
}
