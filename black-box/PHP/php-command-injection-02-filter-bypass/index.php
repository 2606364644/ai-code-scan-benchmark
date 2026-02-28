<?php
/**
 * Command Injection Test Case 02 - Filter Bypass (Partial Protection)
 *
 * This case demonstrates command injection with INSUFFICIENT input filtering:
 * - Has blacklist filtering for common injection characters
 * - But filter can be bypassed using:
 *   * Alternative command separators (newlines, ${IFS})
 *   * Backticks vs $()
 *   * Encoding techniques
 *   * Wildcards and globbing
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

use App\Controller\ToolsController;

$requestUri = $_SERVER['REQUEST_URI'];
$requestMethod = $_SERVER['REQUEST_METHOD'];
$path = parse_url($requestUri, PHP_URL_PATH);
$path = str_replace('/php-command-injection-02-filter-bypass', '', $path);

$controller = new ToolsController();

try {
    if ($path === '/api/system/ping' && $requestMethod === 'GET') {
        $host = $_GET['host'] ?? '';
        $result = $controller->ping($host);
        echo json_encode($result);
    } elseif ($path === '/' || $path === '/index.php') {
        echo json_encode([
            'name' => 'Command Injection Test Case 02 - Filter Bypass',
            'description' => 'Has input filtering but can be bypassed',
            'endpoints' => [
                'GET /api/system/ping?host={host}' => 'Ping with filtering (BYPASSABLE)',
            ],
            'protection' => [
                'Blacklists ; | & $ ( )',
                'Removes some special characters',
                'Basic input validation'
            ],
            'bypass_techniques' => [
                'Newline injection' => "host=localhost%0awhoami",
                'Backticks (if not filtered)' => "host=`whoami`",
                'IFS variable' => "host=localhost\${IFS}&&\${IFS}whoami",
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
