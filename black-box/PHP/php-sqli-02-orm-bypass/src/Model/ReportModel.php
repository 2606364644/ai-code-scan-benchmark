<?php
namespace App\Model;

use App\Config\Database;
use PDO;

/**
 * Report Model - Database Access with ORM-Style Approach (SINK POINT)
 *
 * VULNERABILITY: SQL Injection in SQL identifiers (table names, column names, ORDER BY)
 *
 * This model demonstrates a common scenario where developers:
 * 1. Use prepared statements for VALUES (good)
 * 2. But use string concatenation for IDENTIFIERS (bad)
 *
 * SQL identifiers (table names, column names) CANNOT be parameterized in prepared statements,
 * so developers often resort to string concatenation, creating vulnerabilities.
 *
 * SINK POINT: Lines where tainted identifiers are concatenated into SQL queries
 */
class ReportModel
{
    private $db;
    private $connection;

    public function __construct()
    {
        $this->db = Database::getInstance();
        $this->connection = $this->db->getConnection();
    }

    /**
     * Fetch report data with dynamic table, columns, and ORDER BY
     *
     * VULNERABILITY #1: Dynamic table name (SQL Injection Sink)
     * VULNERABILITY #2: Dynamic ORDER BY column (SQL Injection Sink)
     *
     * Protection: Uses prepared statement for WHERE clause values
     * Weakness: Cannot parameterize table name and ORDER BY column
     *
     * @param string $table - TAINTED: User-controlled table name
     * @param array $columns - Column names for SELECT
     * @param string $sortColumn - TAINTED: User-controlled ORDER BY column
     * @param string $order - Validated: ASC or DESC only
     * @return array
     */
    public function fetchReportData($table, $columns, $sortColumn, $order)
    {
        // Build column list (could also be vulnerable if columns are user-controlled)
        $columnList = implode(', ', $columns);

        // VULNERABLE: Table name and ORDER BY column cannot be parameterized
        // Direct string concatenation creates SQL injection vulnerability
        $sql = "SELECT {$columnList} FROM {$table} ORDER BY {$sortColumn} {$order} LIMIT 100";

        error_log("EXECUTING SQL: " . $sql);

        try {
            $stmt = $this->connection->query($sql);
            return $stmt->fetchAll(PDO::FETCH_ASSOC);
        } catch (\PDOException $e) {
            error_log("SQL Error: " . $e->getMessage());
            return [];
        }
    }
}
