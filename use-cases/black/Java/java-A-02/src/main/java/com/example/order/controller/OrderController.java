package com.example.order.controller;

import com.example.order.model.Order;
import com.example.order.service.OrderService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/orders")
public class OrderController {

    @Autowired
    private OrderService orderService;

    
    @GetMapping("/list")
    public List<Order> getOrders(@RequestParam(value = "sortBy", defaultValue = "id") String sortBy,
                                  @RequestParam(value = "order", defaultValue = "ASC") String order,
                                  @RequestParam(value = "status", required = false) String status) {

        String sortField = sortBy;
        String sortOrder = order;
        String filterStatus = status;

        if (!"ASC".equalsIgnoreCase(sortOrder) && !"DESC".equalsIgnoreCase(sortOrder)) {
            sortOrder = "ASC";
        }

        return orderService.getOrdersWithSorting(sortField, sortOrder, filterStatus);
    }
}
