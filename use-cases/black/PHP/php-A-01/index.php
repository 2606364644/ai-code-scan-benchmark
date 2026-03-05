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

use App\Controller\UserController;

$controller = new UserController();
$action = $_GET['action'] ?? $_POST['action'] ?? '';

switch ($action) {

    case 'search':
        $username = $_GET['username'] ?? $_POST['username'] ?? '';
        echo json_encode($controller->searchUsers($username));
        break;

    case 'count':
        echo json_encode($controller->getUserCount());
        break;

    case 'roles':
        echo json_encode($controller->listRoles());
        break;

    case 'departments':
        echo json_encode($controller->listDepartments());
        break;

    case 'validate':
        $username = $_GET['username'] ?? '';
        echo json_encode($controller->validateUsernameFormat($username));
        break;

    case 'health':
        echo json_encode($controller->healthCheck());
        break;

    default:
        echo json_encode([
            'error' => 'Unknown action',
            'available_actions' => ['search', 'count', 'roles', 'departments', 'validate', 'health']
        ]);
}
