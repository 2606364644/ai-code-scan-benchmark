<?php
/**
 * SQL Injection Test Case 01 - Basic (No Protection)
 * Entry Point: HTTP Request Handler
 *
 * This is the main entry point that routes requests to the appropriate controller.
 * Vulnerability: User input flows from HTTP request -> Controller -> Service -> Model (SQL Sink)
 */

// Enable error reporting for testing
error_reporting(E_ALL);
ini_set('display_errors', 1);

// Set response header
header('Content-Type: application/json');

// Autoloader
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

// Database configuration

use App\Controller\UserController;

// Simple routing
$requestUri = $_SERVER['REQUEST_URI'];
$requestMethod = $_SERVER['REQUEST_METHOD'];

// Parse the request path
$path = parse_url($requestUri, PHP_URL_PATH);
$path = str_replace('/php-sqli-01-basic', '', $path);

// Initialize controller
$controller = new UserController();

// Route handling
try {
    if ($path === '/api/users/search' && $requestMethod === 'GET') {
        // SOURCE: HTTP GET parameter 'username'
        $username = $_GET['username'] ?? '';
        $result = $controller->searchUsers($username);
        echo json_encode($result);
    } elseif ($path === '/' || $path === '/index.php') {
        // API information
        echo json_encode([
            'name' => 'SQL Injection Test Case 01 - Basic',
            'endpoints' => [
                'GET /api/users/search?username={username}' => 'Search users by username (VULNERABLE)',
            ],
            'vulnerability' => 'SQL Injection via direct string concatenation',
            'test_payload' => "username=' OR '1'='1"
        ]);
    } else {
        http_response_code(404);
        echo json_encode(['error' => 'Endpoint not found']);
    }
} catch (Exception $e) {
    http_response_code(500);
    echo json_encode(['error' => $e->getMessage()]);
}
