<?php
namespace App\Controller;

use App\Service\ReportService;

/**
 * Report Controller - Handles Dynamic Reporting Requests
 *
 * VULNERABILITY: SQL Injection via dynamic table and column names
 * This controller demonstrates a common pattern where developers need flexibility
 * in queries (different tables, sorting, grouping) but fail to properly validate
 * SQL identifiers (table names, column names).
 */
class ReportController
{
    private $reportService;

    public function __construct()
    {
        $this->reportService = new ReportService();
    }

    /**
     * Get user report with dynamic sorting
     *
     * SOURCE: HTTP GET parameters 'table', 'sort', 'order'
     * PROPAGATION: Parameters flow to service layer
     *
     * Protection attempt: Validates ORDER direction (ASC/DESC)
     * Vulnerability: Does NOT validate table name or sort column
     *
     * @param string $table - Tainted: table name from user
     * @param string $sortBy - Tainted: column name for ORDER BY
     * @param string $order - Partially validated: ASC or DESC
     * @return array
     */
    public function getUserReport($table, $sortBy, $order)
    {
        // Partial validation: only validates order direction
        $validatedOrder = $this->validateOrderDirection($order);

        // Log the request
        error_log("Report request - Table: $table, Sort: $sortBy, Order: $validatedOrder");

        // Insufficient validation: whitelist check but easily bypassed
        if (!$this->isValidTableName($table)) {
            return ['error' => 'Invalid table name'];
        }

        // PROPAGATION: Pass tainted data to service
        // Even though we "validated" the table, the validation is insufficient
        return $this->reportService->generateReport($table, $sortBy, $validatedOrder);
    }

    /**
     * Validate ORDER direction
     * This IS properly validated, but table and column names are NOT
     *
     * @param string $order
     * @return string
     */
    private function validateOrderDirection($order)
    {
        $order = strtoupper(trim($order));
        return ($order === 'DESC') ? 'DESC' : 'ASC';
    }

    /**
     * Insufficient table name validation
     * Attempts to use a whitelist but is too permissive
     *
     * VULNERABILITY: Only checks if name contains alphanumeric characters
     * Does NOT prevent SQL injection via spaces, comments, or UNION
     *
     * @param string $table
     * @return bool
     */
    private function isValidTableName($table)
    {
        // INSUFFICIENT: Only checks for basic pattern
        // Allows: "users WHERE 1=1 UNION SELECT"
        // Allows: "users;DROP TABLE"
        return preg_match('/^[a-zA-Z0-9_\s]+$/', $table);
    }
}
