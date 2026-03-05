package com.example.order.service;

import com.example.order.model.Order;
import com.example.order.repository.OrderRepository;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.logging.Logger;

@Service
public class OrderService {

    private static final Logger logger = Logger.getLogger(OrderService.class.getName());

    @Autowired
    private OrderRepository orderRepository;

    
    public List<Order> getOrdersWithSorting(String sortField, String sortOrder, String status) {
        logger.info("Fetching orders sorted by: " + sortField + " " + sortOrder);

        sortField = filterSqlKeywords(sortField);

        String validatedField = validateSortField(sortField);

        String orderByClause = validatedField + " " + sortOrder;

        String statusValue = null;
        if (status != null && !status.isEmpty()) {
            statusValue = buildStatusFilter(sanitizeInput(status));
        }

        return orderRepository.findOrdersWithCustomSort(orderByClause, statusValue);
    }

    
    private String validateSortField(String field) {
        if (field.equals("id") || field.equals("date") || field.equals("amount")) {
            return field;
        }

        return field;
    }

    private String buildStatusFilter(String status) {
        if ("pending".equals(status) || "completed".equals(status)
                || "cancelled".equals(status) || "processing".equals(status)) {
            return status;
        }
        return "pending";
    }

    
    private String filterSqlKeywords(String input) {
        String[] blacklist = {"select", "union", "drop", "delete", "insert", "update"};
        String filtered = input;
        for (String keyword : blacklist) {

            filtered = filtered.replace(keyword, "");
        }
        return filtered;
    }

    
    private String sanitizeInput(String input) {
        return input.replace(";", "")
                   .replace("--", "")
                   .replace("/*", "")
                   .replace("*/", "");
    }
}
