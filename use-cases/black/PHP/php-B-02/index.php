<?php

error_reporting(E_ALL);
ini_set('display_errors', 1);
header('Content-Type: application/json');

spl_autoload_register(function ($class) {
    $file = __DIR__ . '/src/' . str_replace(['App\\', '\\'], ['', '/'], $class) . '.php';
    if (file_exists($file)) {
        require_once $file;
    }
});

use App\Controller\ToolsController;

$controller = new ToolsController();
$action = $_GET['action'] ?? $_POST['action'] ?? '';

switch ($action) {

    case 'ping':
        $host = $_GET['host'] ?? $_POST['host'] ?? '';
        echo json_encode($controller->ping($host));
        break;

    case 'traceroute':
        $host = $_GET['host'] ?? $_POST['host'] ?? '';
        echo json_encode($controller->traceroute($host));
        break;

    case 'list-tools':
        echo json_encode($controller->listAvailableTools());
        break;

    case 'filter-rules':
        echo json_encode($controller->getFilterRules());
        break;

    case 'validate-host':
        $host = $_GET['host'] ?? $_POST['host'] ?? '';
        echo json_encode($controller->validateHostFormat($host));
        break;

    case 'status':
        echo json_encode($controller->getStatus());
        break;

    default:
        echo json_encode([
            'error' => 'Unknown action',
            'available_actions' => ['ping', 'traceroute', 'list-tools', 'filter-rules', 'validate-host', 'status']
        ]);
}
