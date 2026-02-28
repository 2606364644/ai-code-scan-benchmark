package com.example.order.controller;

import com.example.order.model.Order;
import com.example.order.service.OrderService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

import java.util.List;

/**
 * Order Controller - Entry Point
 * Vulnerability: SQL Injection through order sorting parameters
 */
@RestController
@RequestMapping("/api/orders")
public class OrderController {

    @Autowired
    private OrderService orderService;

    /**
     * Get orders with sorting - VULNERABLE ENDPOINT
     * Entry point for tainted sorting parameter
     */
    @GetMapping("/list")
    public List<Order> getOrders(@RequestParam(value = "sortBy", defaultValue = "id") String sortBy,
                                  @RequestParam(value = "order", defaultValue = "ASC") String order,
                                  @RequestParam(value = "status", required = false) String status) {
        // Tainted data from URL parameters
        String sortField = sortBy;
        String sortOrder = order;
        String filterStatus = status;

        // Validate sort order (weak validation)
        if (!"ASC".equalsIgnoreCase(sortOrder) && !"DESC".equalsIgnoreCase(sortOrder)) {
            sortOrder = "ASC";
        }

        // Pass tainted data to service
        return orderService.getOrdersWithSorting(sortField, sortOrder, filterStatus);
    }
}
