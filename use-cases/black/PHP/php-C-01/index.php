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

use App\Controller\FileController;

$controller = new FileController();
$action = $_GET['action'] ?? $_POST['action'] ?? '';

switch ($action) {

    case 'read':
        $filename = $_GET['filename'] ?? $_POST['filename'] ?? '';
        echo json_encode($controller->readFile($filename));
        break;

    case 'list':
        echo json_encode($controller->listFiles());
        break;

    case 'metadata':
        $filename = $_GET['filename'] ?? '';
        echo json_encode($controller->getFileMetadata($filename));
        break;

    case 'exists':
        $filename = $_GET['filename'] ?? '';
        echo json_encode($controller->checkFileExists($filename));
        break;

    case 'config':
        echo json_encode($controller->getStorageConfig());
        break;

    case 'health':
        echo json_encode($controller->healthCheck());
        break;

    default:
        echo json_encode([
            'error' => 'Unknown action',
            'available_actions' => ['read', 'list', 'metadata', 'exists', 'config', 'health']
        ]);
}
