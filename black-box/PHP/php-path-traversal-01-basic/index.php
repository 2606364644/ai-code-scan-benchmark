<?php
/**
 * Path Traversal Test Case 01 - Basic (No Protection)
 * Entry Point: HTTP Request Handler
 *
 * This case demonstrates path traversal vulnerability where user input
 * is used to construct file paths without validation.
 *
 * Vulnerability: User input flows from HTTP -> Controller -> Service -> File Operations (SINK)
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

use App\Controller\FileController;

$requestUri = $_SERVER['REQUEST_URI'];
$requestMethod = $_SERVER['REQUEST_METHOD'];
$path = parse_url($requestUri, PHP_URL_PATH);
$path = str_replace('/php-path-traversal-01-basic', '', $path);

$controller = new FileController();

try {
    if ($path === '/api/files/read' && $requestMethod === 'GET') {
        // SOURCE: User-provided filename
        $filename = $_GET['file'] ?? '';
        $result = $controller->readFile($filename);
        echo json_encode($result);
    } elseif ($path === '/' || $path === '/index.php') {
        echo json_encode([
            'name' => 'Path Traversal Test Case 01 - Basic',
            'endpoints' => [
                'GET /api/files/read?file={filename}' => 'Read file (VULNERABLE)',
            ],
            'vulnerability' => 'Path Traversal via file operations',
            'test_payloads' => [
                'file=../../../etc/passwd',
                'file=..\\..\\..\\windows\\system32\\config\\sam',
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
