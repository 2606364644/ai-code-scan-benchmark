package com.example.order.repository;

import com.example.order.model.Order;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Repository;

import javax.sql.DataSource;
import java.sql.*;
import java.util.ArrayList;
import java.util.List;

@Repository
public class OrderRepository {

    @Autowired
    private DataSource dataSource;

    public List<Order> findOrdersWithCustomSort(String orderByClause, String statusValue) {
        List<Order> orders = new ArrayList<>();

        try (Connection conn = dataSource.getConnection()) {

            StringBuilder sql = new StringBuilder("SELECT id, order_number, customer_name, total_amount, status, order_date FROM orders");

            if (statusValue != null && !statusValue.isEmpty()) {
                sql.append(" WHERE status = ?");
            }

            sql.append(" ORDER BY ").append(orderByClause);

            System.out.println("Executing SQL: " + sql.toString());

            PreparedStatement pstmt = conn.prepareStatement(sql.toString());

            if (statusValue != null && !statusValue.isEmpty()) {
                pstmt.setString(1, statusValue);
            }

            ResultSet rs = pstmt.executeQuery();

            while (rs.next()) {
                orders.add(mapResultSetToOrder(rs));
            }

            rs.close();
            pstmt.close();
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
