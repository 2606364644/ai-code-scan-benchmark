<?php
/**
 * Path Traversal Test Case 02 - Validation Bypass (Partial Protection)
 *
 * This case demonstrates path traversal with INSUFFICIENT validation:
 * - Has path validation checks
 * - But can be bypassed using:
 *   * URL encoding (%2e%2e%2f)
 *   * Double encoding (%252e%252e%252f)
 *   * Mixed encoding (..%2f)
 *   * Absolute paths
 *   * Null byte injection (%00)
 *   * Unicode encoding
 */

error_reporting(E_ALL);
ini_set('display_errors', 1);
header('Content-Type: application/json');

// PSR-4 Autoloader (mirrors composer's autoload behavior)
spl_autoload_register(function ($class) {
    $prefix = 'App\\';
    $base_dir = __DIR__ . '/src/';
    if (strncmp($prefix, $class, strlen($prefix)) !== 0) {
        return;
    }
    $relative_class = substr($class, strlen($prefix));
    $file = $base_dir . str_replace('\\', '/', $relative_class) . '.php';
    if (file_exists($file)) {
        require_once $file;
    }
});

use App\Controller\DocumentController;

$requestUri = $_SERVER['REQUEST_URI'];
$requestMethod = $_SERVER['REQUEST_METHOD'];
$path = parse_url($requestUri, PHP_URL_PATH);
$path = str_replace('/php-path-traversal-02-validation-bypass', '', $path);

$controller = new DocumentController();

try {
    if ($path === '/api/docs/view' && $requestMethod === 'GET') {
        $filename = $_GET['filename'] ?? '';
        $result = $controller->viewDocument($filename);
        echo json_encode($result);
    } elseif ($path === '/' || $path === '/index.php') {
        echo json_encode([
            'name' => 'Path Traversal Test Case 02 - Validation Bypass',
            'description' => 'Has path validation but can be bypassed',
            'endpoints' => [
                'GET /api/docs/view?filename={filename}' => 'View document with validation (BYPASSABLE)',
            ],
            'protection' => [
                'Checks for ../ pattern',
                'Validates against whitelist extensions',
                'Basic path normalization'
            ],
            'bypass_techniques' => [
                'URL encoding' => 'filename=%2e%2e%2f%2e%2e%2fetc%2fpasswd',
                'Double encoding' => 'filename=%252e%252e%252f',
                'Mixed encoding' => 'filename=..%2f..%2fetc%2fpasswd',
                'Null byte' => 'filename=allowed.txt%00../../../etc/passwd',
                'Absolute path' => 'filename=/etc/passwd',
                'Unicode' => 'filename=%u002e%u002e%u002f'
            ]
        ]);
    } else {
        http_response_code(404);
        echo json_encode(['error' => 'Endpoint not found']);
    }
} catch (Exception $e) {
    http_response_code(500);
    echo json_encode(['error' => $e->getMessage()]);
}
