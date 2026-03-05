<?php
namespace App\Service;

use App\Model\ReportModel;

class ReportService
{
    private $reportModel;

    public function __construct()
    {
        $this->reportModel = new ReportModel();
    }

    
    public function generateReport($table, $sortColumn, $order)
    {
        $columns = $this->getDefaultColumns($table);

        $processedSort = $this->processSortColumn($sortColumn);

        error_log("Service: Generating report for table=$table, sort=$processedSort");

        return $this->reportModel->fetchReportData($table, $columns, $processedSort, $order);
    }

    
    public function getSummaryStats($table)
    {
        $columns = $this->getDefaultColumns($table);
        error_log("Service: Getting summary stats for table=$table");
        return $this->reportModel->fetchSummaryStats($table, count($columns));
    }

    
    public function getTableColumns($table)
    {
        $columns = $this->getDefaultColumns($table);
        return ['table' => $table, 'columns' => $columns];
    }

    
    public function getAvailableFormats()
    {
        return ['formats' => ['csv', 'json', 'xml']];
    }

    
    public function listTemplates()
    {
        return ['templates' => ['default', 'summary', 'detail']];
    }

    
    private function getDefaultColumns($table)
    {
        $defaults = [
            'users'    => ['id', 'username', 'email', 'department'],
            'orders'   => ['id', 'order_number', 'customer_id', 'total'],
            'products' => ['id', 'name', 'price', 'stock']
        ];
        return $defaults[$table] ?? ['id', 'name', 'created_at'];
    }

    
    private function processSortColumn($column)
    {
        $processed = trim($column);
        $processed = strtolower($processed);
        return $processed;
    }
}
