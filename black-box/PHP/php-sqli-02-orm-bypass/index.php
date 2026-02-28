<?php
/**
 * SQL Injection Test Case 02 - ORM Bypass (Partial Protection)
 * Entry Point: HTTP Request Handler
 *
 * This case demonstrates SQL injection in contexts where ORM/prepared statements cannot help:
 * - Table names
 * - Column names in ORDER BY
 * - Dynamic query building
 *
 * Vulnerability: Even with an ORM-style approach, table names and ORDER BY clauses
 * cannot be parameterized, leading to SQL injection vulnerabilities.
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


use App\Controller\ReportController;

$requestUri = $_SERVER['REQUEST_URI'];
$requestMethod = $_SERVER['REQUEST_METHOD'];

$path = parse_url($requestUri, PHP_URL_PATH);
$path = str_replace('/php-sqli-02-orm-bypass', '', $path);

$controller = new ReportController();

try {
    if ($path === '/api/reports/user' && $requestMethod === 'GET') {
        // SOURCE: table parameter for dynamic table selection
        $table = $_GET['table'] ?? 'users';
        $sortBy = $_GET['sort'] ?? 'id';
        $order = $_GET['order'] ?? 'ASC';

        $result = $controller->getUserReport($table, $sortBy, $order);
        echo json_encode($result);
    } elseif ($path === '/' || $path === '/index.php') {
        echo json_encode([
            'name' => 'SQL Injection Test Case 02 - ORM Bypass',
            'description' => 'Demonstrates SQL injection in contexts where prepared statements cannot help',
            'endpoints' => [
                'GET /api/reports/user?table={table}&sort={column}&order={ASC|DESC}' => 'Get sorted user report (VULNERABLE - table and ORDER BY)',
            ],
            'vulnerability_type' => 'SQL Injection in table names, column names, and ORDER BY clauses',
            'protection_bypass' => 'Uses prepared statements for values but not for identifiers',
            'test_payloads' => [
                "table=users WHERE 1=1 UNION SELECT 1,2,3,4,5--",
                "sort=id;DROP TABLE users--",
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
