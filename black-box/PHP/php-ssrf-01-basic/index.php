<?php
/**
 * SSRF (Server-Side Request Forgery) Test Case 01 - Basic (No Protection)
 * Entry Point: HTTP Request Handler
 *
 * This case demonstrates SSRF vulnerability where user-controlled URLs are used
 * to make HTTP requests without validation, allowing attackers to:
 * - Access internal services
 * - Port scan internal network
 * - Access cloud metadata services (AWS, Azure, GCP)
 * - Bypass firewall restrictions
 *
 * Vulnerability: User input flows from HTTP request -> Controller -> Service -> HTTP Client (SINK)
 */

error_reporting(E_ALL);
ini_set('display_errors', 1);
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

use App\Controller\WebhookController;

$requestUri = $_SERVER['REQUEST_URI'];
$requestMethod = $_SERVER['REQUEST_METHOD'];

$path = parse_url($requestUri, PHP_URL_PATH);
$path = str_replace('/php-ssrf-01-basic', '', $path);

$controller = new WebhookController();

try {
    if ($path === '/api/fetch/content' && $requestMethod === 'GET') {
        // SOURCE: User-provided URL from GET parameter
        $url = $_GET['url'] ?? '';

        $result = $controller->fetchContent($url);
        echo json_encode($result);
    } elseif ($path === '/' || $path === '/index.php') {
        echo json_encode([
            'name' => 'SSRF Test Case 01 - Basic',
            'endpoints' => [
                'GET /api/fetch/content?url={url}' => 'Fetch content from URL (VULNERABLE)',
            ],
            'vulnerability' => 'SSRF - No URL validation',
            'test_payloads' => [
                'http://localhost:8080/admin',
                'http://169.254.169.254/latest/meta-data/',
                'http://127.0.0.1:22',
                'file:///etc/passwd'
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
