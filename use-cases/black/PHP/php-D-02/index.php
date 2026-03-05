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

use App\Controller\ApiProxyController;

$controller = new ApiProxyController();
$action = $_GET['action'] ?? $_POST['action'] ?? '';

switch ($action) {

    case 'proxy':
        $url = $_GET['url'] ?? $_POST['url'] ?? '';
        echo json_encode($controller->fetchUrl($url));
        break;

    case 'image':
        $url = $_GET['url'] ?? $_POST['url'] ?? '';
        echo json_encode($controller->fetchImage($url));
        break;

    case 'rules':
        echo json_encode($controller->getBlockRules());
        break;

    case 'logs':
        echo json_encode($controller->getRequestLogs());
        break;

    case 'check-url':
        $url = $_GET['url'] ?? '';
        echo json_encode($controller->checkUrlFormat($url));
        break;

    case 'health':
        echo json_encode($controller->healthCheck());
        break;

    default:
        echo json_encode([
            'error' => 'Unknown action',
            'available_actions' => ['proxy', 'image', 'rules', 'logs', 'check-url', 'health']
        ]);
}
