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

use App\Controller\ReportController;

$controller = new ReportController();
$action = $_GET['action'] ?? $_POST['action'] ?? '';

switch ($action) {

    case 'report':
        $table  = $_GET['table']  ?? $_POST['table']  ?? 'users';
        $sortBy = $_GET['sortBy'] ?? $_POST['sortBy'] ?? 'id';
        $order  = $_GET['order']  ?? $_POST['order']  ?? 'ASC';
        echo json_encode($controller->getUserReport($table, $sortBy, $order));
        break;

    case 'summary':
        $table = $_GET['table'] ?? 'users';
        echo json_encode($controller->getSummaryStats($table));
        break;

    case 'columns':
        $table = $_GET['table'] ?? 'users';
        echo json_encode($controller->getTableColumns($table));
        break;

    case 'formats':
        echo json_encode($controller->getExportFormats());
        break;

    case 'templates':
        echo json_encode($controller->listReportTemplates());
        break;

    default:
        echo json_encode([
            'error' => 'Unknown action',
            'available_actions' => ['report', 'summary', 'columns', 'formats', 'templates']
        ]);
}
