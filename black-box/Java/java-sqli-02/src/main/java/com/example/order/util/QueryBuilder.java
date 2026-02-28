package com.example.order.util;

import org.springframework.stereotype.Component;

/**
 * Query Builder Utility
 * Demonstrates propagation through utility class (still vulnerable)
 */
@Component
public class QueryBuilder {

    private static final String BASE_QUERY = "SELECT id, order_number, customer_name, total_amount, status, order_date FROM orders";

    /**
     * Build search query - PROPAGATION/SINK
     * Vulnerable: incorporates tainted data into SQL
     */
    public String buildSearchQuery(String whereClause) {
        StringBuilder query = new StringBuilder(BASE_QUERY);

        if (whereClause != null && !whereClause.isEmpty()) {
            query.append(" WHERE ").append(whereClause);
        }

        return query.toString();
    }

    /**
     * Build dynamic query with multiple conditions
     */
    public String buildDynamicQuery(String table, String columns, String conditions, String orderBy) {
        StringBuilder query = new StringBuilder("SELECT ");
        query.append(columns).append(" FROM ").append(table);

        if (conditions != null && !conditions.isEmpty()) {
            query.append(" WHERE ").append(conditions);
        }

        if (orderBy != null && !orderBy.isEmpty()) {
            query.append(" ORDER BY ").append(orderBy);
        }

        return query.toString();
    }
}
