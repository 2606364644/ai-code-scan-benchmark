<?php
/**
 * Command Injection Test Case 01 - Basic (No Protection)
 * Entry Point: HTTP Request Handler
 *
 * This case demonstrates command injection where user input is directly
 * used in shell commands without sanitization.
 *
 * Vulnerability: User input flows from HTTP -> Controller -> Service -> System Command (SINK)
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

use App\Controller\SystemController;

$requestUri = $_SERVER['REQUEST_URI'];
$requestMethod = $_SERVER['REQUEST_METHOD'];
$path = parse_url($requestUri, PHP_URL_PATH);
$path = str_replace('/php-command-injection-01-basic', '', $path);

$controller = new SystemController();

try {
    if ($path === '/api/system/ping' && $requestMethod === 'GET') {
        // SOURCE: User-provided hostname
        $host = $_GET['host'] ?? '';
        $result = $controller->pingHost($host);
        echo json_encode($result);
    } elseif ($path === '/' || $path === '/index.php') {
        echo json_encode([
            'name' => 'Command Injection Test Case 01 - Basic',
            'endpoints' => [
                'GET /api/system/ping?host={hostname}' => 'Ping host (VULNERABLE)',
            ],
            'vulnerability' => 'Command Injection via shell_exec()',
            'test_payloads' => [
                'host=localhost;whoami',
                'host=localhost`id`',
                'host=localhost$(cat /etc/passwd)',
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
