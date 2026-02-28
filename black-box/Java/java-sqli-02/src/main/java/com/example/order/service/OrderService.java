package com.example.order.service;

import com.example.order.model.Order;
import com.example.order.repository.OrderRepository;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.logging.Logger;

/**
 * Order Service - Propagation Layer
 * Propagates tainted data with business logic transformations
 */
@Service
public class OrderService {

    private static final Logger logger = Logger.getLogger(OrderService.class.getName());

    @Autowired
    private OrderRepository orderRepository;

    /**
     * Get orders with sorting - PROPAGATION METHOD
     * HAS PROTECTION: SQL keyword blacklist filtering
     * BYPASS: Case variations, encoding, comments can bypass
     */
    public List<Order> getOrdersWithSorting(String sortField, String sortOrder, String status) {
        logger.info("Fetching orders sorted by: " + sortField + " " + sortOrder);

        // PROTECTION: Filter dangerous SQL keywords (incomplete blacklist)
        sortField = filterSqlKeywords(sortField);

        // Apply business logic: validate field name (insufficient)
        String validatedField = validateSortField(sortField);

        // Build ORDER BY clause
        String orderByClause = validatedField + " " + sortOrder;

        // Build WHERE clause if status provided
        String whereClause = null;
        if (status != null && !status.isEmpty()) {
            // PROTECTION: Basic SQL injection prevention (can be bypassed)
            whereClause = buildStatusFilter(sanitizeInput(status));
        }

        // Propagate to repository
        return orderRepository.findOrdersWithCustomSort(orderByClause, whereClause);
    }

    /**
     * Validate sort field (insufficient validation)
     */
    private String validateSortField(String field) {
        if (field.equals("id") || field.equals("date") || field.equals("amount")) {
            return field;
        }
        // Returns user input as-is if not in whitelist (VULNERABLE)
        return field;
    }

    private String buildStatusFilter(String status) {
        // Dangerous: direct concatenation
        return "status = '" + status + "'";
    }

    /**
     * Filter SQL keywords - INCOMPLETE PROTECTION
     * Only filters lowercase keywords, can be bypassed with case variations
     */
    private String filterSqlKeywords(String input) {
        String[] blacklist = {"select", "union", "drop", "delete", "insert", "update"};
        String filtered = input;
        for (String keyword : blacklist) {
            // VULNERABILITY: Only checks lowercase
            filtered = filtered.replace(keyword, "");
        }
        return filtered;
    }

    /**
     * Sanitize input - WEAK PROTECTION
     */
    private String sanitizeInput(String input) {
        return input.replace(";", "")
                   .replace("--", "")
                   .replace("/*", "")
                   .replace("*/", "");
    }
}
