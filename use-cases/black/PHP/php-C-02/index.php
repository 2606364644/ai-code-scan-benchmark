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

use App\Controller\DocumentController;

$controller = new DocumentController();
$action = $_GET['action'] ?? $_POST['action'] ?? '';

switch ($action) {

    case 'view':
        $filename = $_GET['filename'] ?? $_POST['filename'] ?? '';
        echo json_encode($controller->viewDocument($filename));
        break;

    case 'list':
        echo json_encode($controller->listDocuments());
        break;

    case 'types':
        echo json_encode($controller->getDocumentTypes());
        break;

    case 'check-ext':
        $filename = $_GET['filename'] ?? '';
        echo json_encode($controller->checkExtension($filename));
        break;

    case 'config':
        echo json_encode($controller->getDocumentConfig());
        break;

    case 'health':
        echo json_encode($controller->healthCheck());
        break;

    default:
        echo json_encode([
            'error' => 'Unknown action',
            'available_actions' => ['view', 'list', 'types', 'check-ext', 'config', 'health']
        ]);
}
