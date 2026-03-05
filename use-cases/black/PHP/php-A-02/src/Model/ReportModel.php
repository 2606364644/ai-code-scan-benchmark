<?php
namespace App\Model;

use App\Config\Database;
use PDO;

class ReportModel
{
    private $db;
    private $connection;

    public function __construct()
    {
        $this->db = Database::getInstance();
        $this->connection = $this->db->getConnection();
    }

    
    public function fetchReportData($table, $columns, $sortColumn, $order)
    {
        $columnList = implode(', ', $columns);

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

    
    public function fetchSummaryStats($table, $columnCount)
    {
        $sql = "SELECT COUNT(*) AS total FROM {$table}";
        error_log("EXECUTING SQL (safe): " . $sql);
        try {
            $stmt = $this->connection->query($sql);
            $row = $stmt->fetch(PDO::FETCH_ASSOC);
            return ['table' => $table, 'total' => $row['total'] ?? 0, 'columns' => $columnCount];
        } catch (\PDOException $e) {
            error_log("SQL Error: " . $e->getMessage());
            return ['table' => $table, 'total' => 0];
        }
    }
}
