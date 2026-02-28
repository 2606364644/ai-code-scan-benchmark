<?php
namespace App\Service;

use App\Model\ReportModel;

/**
 * Report Service - Business Logic for Dynamic Reporting
 *
 * PROPAGATION LAYER: Receives tainted identifiers (table/column names)
 * and applies business logic before passing to model layer.
 *
 * Note: Uses prepared statements for VALUES but NOT for identifiers (table/column names)
 * This is a common pattern that leads to SQL injection.
 */
class ReportService
{
    private $reportModel;

    public function __construct()
    {
        $this->reportModel = new ReportModel();
    }

    /**
     * Generate report with dynamic sorting
     *
     * PROPAGATION: Tainted table and column names flow to model
     *
     * @param string $table - Tainted table name
     * @param string $sortColumn - Tainted column name for ORDER BY
     * @param string $order - Validated order direction
     * @return array
     */
    public function generateReport($table, $sortColumn, $order)
    {
        // Business logic: add default columns
        $columns = $this->getDefaultColumns($table);

        // Apply business rules for sorting
        $processedSort = $this->processSortColumn($sortColumn);

        // Log the operation
        error_log("Service: Generating report for table=$table, sort=$processedSort");

        // PROPAGATION: Pass tainted data to model (FLOWS TO SINK)
        return $this->reportModel->fetchReportData($table, $columns, $processedSort, $order);
    }

    /**
     * Get default columns for a table
     * Business logic to determine standard columns
     *
     * @param string $table
     * @return array
     */
    private function getDefaultColumns($table)
    {
        // Business rule: different tables have different default columns
        $defaults = [
            'users' => ['id', 'username', 'email', 'department'],
            'orders' => ['id', 'order_number', 'customer_id', 'total'],
            'products' => ['id', 'name', 'price', 'stock']
        ];

        return $defaults[$table] ?? ['id', 'name', 'created_at'];
    }

    /**
     * Process sort column with business rules
     * Attempts to validate but insufficient
     *
     * @param string $column - Tainted column name
     * @return string - Still tainted
     */
    private function processSortColumn($column)
    {
        // Insufficient: only removes some whitespace
        $processed = trim($column);

        // Business rule: convert to lowercase
        $processed = strtolower($processed);

        // STILL TAINTED: Can contain SQL injection
        return $processed;
    }
}
