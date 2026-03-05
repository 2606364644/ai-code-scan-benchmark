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

use App\Controller\SystemController;

$controller = new SystemController();
$action = $_GET['action'] ?? $_POST['action'] ?? '';

switch ($action) {

    case 'ping':
        $host = $_GET['host'] ?? $_POST['host'] ?? '';
        echo json_encode($controller->pingHost($host));
        break;

    case 'status':
        echo json_encode($controller->getSystemStatus());
        break;

    case 'info':
        echo json_encode($controller->getServerInfo());
        break;

    case 'interfaces':
        echo json_encode($controller->listNetworkInterfaces());
        break;

    case 'dns-servers':
        echo json_encode($controller->getDnsServers());
        break;

    case 'health':
        echo json_encode($controller->healthCheck());
        break;

    default:
        echo json_encode([
            'error' => 'Unknown action',
            'available_actions' => ['ping', 'status', 'info', 'interfaces', 'dns-servers', 'health']
        ]);
}
