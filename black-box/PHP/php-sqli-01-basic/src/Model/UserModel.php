<?php
namespace App\Model;

use App\Config\Database;
use PDO;

/**
 * User Model - Database Access Layer (SINK POINT)
 *
 * VULNERABILITY: SQL Injection Sink
 * This model contains the actual SQL injection vulnerabilities where tainted data
 * from user input is directly concatenated into SQL queries without proper escaping.
 *
 * SINK POINT: Lines where SQL queries are constructed with user input
 */
class UserModel
{
    private $db;
    private $connection;

    public function __construct()
    {
        $this->db = Database::getInstance();
        $this->connection = $this->db->getConnection();
    }

    /**
     * Find users by username - SQL INJECTION SINK
     *
     * VULNERABILITY: Direct string concatenation in SQL query
     * The tainted data from user input reaches this point and is used
     * directly in the SQL query without parameterization.
     *
     * @param string $username - Tainted data from service layer
     * @return array Query results
     */
    public function findByUsername($username)
    {
        // VULNERABLE: SQL Injection via direct string concatenation
        // The user-controlled $username is directly embedded in the SQL query
        $sql = "SELECT id, username, email, department, role FROM users WHERE username LIKE '" . $username . "'";

        // Log the actual SQL being executed (helpful for testing)
        error_log("EXECUTING SQL: " . $sql);

        try {
            // Execute the vulnerable query
            $stmt = $this->connection->query($sql);
            $results = $stmt->fetchAll(PDO::FETCH_ASSOC);

            return $results;
        } catch (\PDOException $e) {
            // Log error and return empty array
            error_log("SQL Error: " . $e->getMessage());
            return [];
        }
    }
}
