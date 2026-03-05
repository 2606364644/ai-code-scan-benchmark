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

use App\Controller\WebhookController;

$controller = new WebhookController();
$action = $_GET['action'] ?? $_POST['action'] ?? '';

switch ($action) {

    case 'fetch':
        $url = $_GET['url'] ?? $_POST['url'] ?? '';
        echo json_encode($controller->fetchContent($url));
        break;

    case 'list':
        echo json_encode($controller->listWebhooks());
        break;

    case 'protocols':
        echo json_encode($controller->getSupportedProtocols());
        break;

    case 'stats':
        echo json_encode($controller->getRequestStats());
        break;

    case 'validate-url':
        $url = $_GET['url'] ?? '';
        echo json_encode($controller->validateUrlFormat($url));
        break;

    case 'health':
        echo json_encode($controller->healthCheck());
        break;

    default:
        echo json_encode([
            'error' => 'Unknown action',
            'available_actions' => ['fetch', 'list', 'protocols', 'stats', 'validate-url', 'health']
        ]);
}
