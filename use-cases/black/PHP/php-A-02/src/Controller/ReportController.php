<?php
namespace App\Controller;

use App\Service\ReportService;

class ReportController
{
    private $reportService;

    private static $ALLOWED_TABLES = ['users', 'orders', 'products'];

    public function __construct()
    {
        $this->reportService = new ReportService();
    }

    
    public function getUserReport($table, $sortBy, $order)
    {

        $validatedOrder = $this->validateOrderDirection($order);

        error_log("Report request - Table: $table, Sort: $sortBy, Order: $validatedOrder");

        $validatedTable = $this->validateTableName($table);
        if ($validatedTable === null) {
            return ['error' => 'Invalid table name'];
        }

        return $this->reportService->generateReport($validatedTable, $sortBy, $validatedOrder);
    }

    
    public function getSummaryStats($table)
    {
        $validatedTable = $this->validateTableName($table);
        if ($validatedTable === null) {
            return ['error' => 'Invalid table name'];
        }
        return $this->reportService->getSummaryStats($validatedTable);
    }

    
    public function getTableColumns($table)
    {
        $validatedTable = $this->validateTableName($table);
        if ($validatedTable === null) {
            return ['error' => 'Invalid table name'];
        }
        return $this->reportService->getTableColumns($validatedTable);
    }

    
    public function getExportFormats()
    {
        return $this->reportService->getAvailableFormats();
    }

    
    public function listReportTemplates()
    {
        return $this->reportService->listTemplates();
    }

    
    private function validateOrderDirection($order)
    {
        $order = strtoupper(trim($order));
        return ($order === 'DESC') ? 'DESC' : 'ASC';
    }

    
    private function validateTableName($table)
    {
        $table = strtolower(trim($table));
        if (in_array($table, self::$ALLOWED_TABLES, true)) {
            return $table;
        }
        error_log("Table name not in whitelist: {$table}");
        return null;
    }
}
