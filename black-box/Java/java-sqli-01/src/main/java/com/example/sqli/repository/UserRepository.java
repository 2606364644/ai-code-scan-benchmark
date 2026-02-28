package com.example.sqli.repository;

import com.example.sqli.model.User;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Repository;

import javax.sql.DataSource;
import java.sql.*;
import java.util.ArrayList;
import java.util.List;

/**
 * User Repository - SINK POINT
 * Contains SQL injection vulnerabilities through direct query concatenation
 */
@Repository
public class UserRepository {

    @Autowired
    private DataSource dataSource;

    /**
     * Find users by username - SQL INJECTION SINK
     * Vulnerable: direct string concatenation in SQL query
     */
    public List<User> findByUsername(String username) {
        List<User> users = new ArrayList<>();
        Connection conn = null;
        Statement stmt = null;
        ResultSet rs = null;

        try {
            conn = dataSource.getConnection();
            stmt = conn.createStatement();

            // VULNERABLE: SQL Injection via string concatenation
            String sql = "SELECT id, username, email, department FROM users WHERE username LIKE '" + username + "'";

            System.out.println("Executing SQL: " + sql);
            rs = stmt.executeQuery(sql);

            while (rs.next()) {
                User user = new User();
                user.setId(rs.getLong("id"));
                user.setUsername(rs.getString("username"));
                user.setEmail(rs.getString("email"));
                user.setDepartment(rs.getString("department"));
                users.add(user);
            }
        } catch (SQLException e) {
            e.printStackTrace();
        } finally {
            closeResources(rs, stmt, conn);
        }

        return users;
    }

    private void closeResources(ResultSet rs, Statement stmt, Connection conn) {
        try {
            if (rs != null) rs.close();
            if (stmt != null) stmt.close();
            if (conn != null) conn.close();
        } catch (SQLException e) {
            e.printStackTrace();
        }
    }
}
