<?php
/**
 * SSRF Test Case 02 - Blacklist Bypass (Partial Protection)
 * Entry Point: HTTP Request Handler
 *
 * This case demonstrates SSRF vulnerability with INSUFFICIENT protection:
 * - Has URL validation with blacklist
 * - But blacklist can be bypassed using various techniques:
 *   * Different IP encodings (hex, octal, decimal)
 *   * DNS rebinding
 *   * URL redirects
 *   * Alternative notations (0.0.0.0, 0, ::1)
 *   * CRLF injection
 *
 * This shows why blacklisting is insufficient for SSRF protection.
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

use App\Controller\ApiProxyController;

$requestUri = $_SERVER['REQUEST_URI'];
$requestMethod = $_SERVER['REQUEST_METHOD'];

$path = parse_url($requestUri, PHP_URL_PATH);
$path = str_replace('/php-ssrf-02-blacklist-bypass', '', $path);

$controller = new ApiProxyController();

try {
    if ($path === '/api/fetch/url' && $requestMethod === 'POST') {
        // SOURCE: User-provided URL with validation attempt
        $input = json_decode(file_get_contents('php://input'), true);
        $url = $input['url'] ?? '';

        $result = $controller->fetchUrl($url);
        echo json_encode($result);
    } elseif ($path === '/' || $path === '/index.php') {
        echo json_encode([
            'name' => 'SSRF Test Case 02 - Blacklist Bypass',
            'description' => 'Has URL validation but can be bypassed',
            'endpoints' => [
                'POST /api/fetch/url' => 'Fetch URL with blacklist check (BYPASSABLE)',
            ],
            'protection' => [
                'Blacklists localhost, 127.0.0.1, and some internal IPs',
                'Blocks some dangerous protocols',
                'Basic hostname validation'
            ],
            'bypass_techniques' => [
                'IP encoding' => [
                    'http://0x7f000001/ (hex)',
                    'http://2130706433/ (decimal)',
                    'http://0177.0.0.1/ (octal)',
                    'http://127.1/ (short form)'
                ],
                'Alternative localhost' => [
                    'http://0.0.0.0/',
                    'http://[::1]/',
                    'http://localhost.localdomain/'
                ],
                'DNS rebinding' => 'Use a domain that resolves to internal IP',
                'URL redirect' => 'Use a redirect service to bypass initial check',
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
