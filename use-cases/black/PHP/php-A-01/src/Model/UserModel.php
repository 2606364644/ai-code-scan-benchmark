<?php
namespace App\Model;

use App\Config\Database;
use PDO;

class UserModel
{
    private $db;
    private $connection;

    public function __construct()
    {
        $this->db = Database::getInstance();
        $this->connection = $this->db->getConnection();
    }

    
    public function findByUsername($username)
    {

        $sql = "SELECT id, username, email, department, role FROM users WHERE username LIKE '" . $username . "'";

        error_log("EXECUTING SQL: " . $sql);

        try {
            $stmt = $this->connection->query($sql);
            $results = $stmt->fetchAll(PDO::FETCH_ASSOC);
            return $results;
        } catch (\PDOException $e) {
            error_log("SQL Error: " . $e->getMessage());
            return [];
        }
    }

    
    public function countAll()
    {
        try {
            $stmt = $this->connection->query("SELECT COUNT(*) AS total FROM users");
            $row = $stmt->fetch(PDO::FETCH_ASSOC);
            return ['total' => $row['total'] ?? 0];
        } catch (\PDOException $e) {
            error_log("SQL Error: " . $e->getMessage());
            return ['total' => 0];
        }
    }

    
    public function fetchRoles()
    {
        try {
            $stmt = $this->connection->query("SELECT DISTINCT role FROM users ORDER BY role");
            return ['roles' => $stmt->fetchAll(PDO::FETCH_COLUMN)];
        } catch (\PDOException $e) {
            return ['roles' => []];
        }
    }

    
    public function fetchDepartments()
    {
        try {
            $stmt = $this->connection->query("SELECT DISTINCT department FROM users ORDER BY department");
            return ['departments' => $stmt->fetchAll(PDO::FETCH_COLUMN)];
        } catch (\PDOException $e) {
            return ['departments' => []];
        }
    }
}
