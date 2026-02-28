package com.example.order.repository;

import com.example.order.model.Order;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Repository;

import javax.sql.DataSource;
import java.sql.*;
import java.util.ArrayList;
import java.util.List;

/**
 * Order Repository - SINK POINT
 * Contains SQL injection vulnerabilities in dynamic query construction
 */
@Repository
public class OrderRepository {

    @Autowired
    private DataSource dataSource;

    /**
     * Find orders with custom sorting - SQL INJECTION SINK
     * Vulnerable: ORDER BY clause from user input
     */
    public List<Order> findOrdersWithCustomSort(String orderByClause, String whereClause) {
        List<Order> orders = new ArrayList<>();

        try (Connection conn = dataSource.getConnection();
             Statement stmt = conn.createStatement()) {

            // VULNERABLE: SQL Injection in ORDER BY clause
            StringBuilder sql = new StringBuilder("SELECT id, order_number, customer_name, total_amount, status, order_date FROM orders");

            if (whereClause != null && !whereClause.isEmpty()) {
                sql.append(" WHERE ").append(whereClause);
            }

            sql.append(" ORDER BY ").append(orderByClause);

            System.out.println("Executing SQL: " + sql.toString());
            ResultSet rs = stmt.executeQuery(sql.toString());

            while (rs.next()) {
                orders.add(mapResultSetToOrder(rs));
            }

            rs.close();
        } catch (SQLException e) {
            e.printStackTrace();
        }

        return orders;
    }

    private Order mapResultSetToOrder(ResultSet rs) throws SQLException {
        Order order = new Order();
        order.setId(rs.getLong("id"));
        order.setOrderNumber(rs.getString("order_number"));
        order.setCustomerName(rs.getString("customer_name"));
        order.setTotalAmount(rs.getDouble("total_amount"));
        order.setStatus(rs.getString("status"));
        order.setOrderDate(rs.getDate("order_date"));
        return order;
    }
}
