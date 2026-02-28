package com.example.sqli.controller;

import com.example.sqli.model.User;
import com.example.sqli.service.UserService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

import java.util.List;

/**
 * User Controller - Entry Point
 * Vulnerability: SQL Injection through unsanitized username parameter
 */
@RestController
@RequestMapping("/api/users")
public class UserController {

    @Autowired
    private UserService userService;

    /**
     * Search users by username - VULNERABLE ENDPOINT
     * Entry point for tainted data from HTTP request
     */
    @GetMapping("/search")
    public List<User> searchUsers(@RequestParam("username") String username) {
        // Tainted data from user input
        String searchTerm = username;

        // Additional processing to simulate complexity
        if (searchTerm != null && searchTerm.length() > 0) {
            // Normalize input (insufficient sanitization)
            searchTerm = searchTerm.trim();
        }

        // Pass tainted data to service layer
        return userService.findUsersByUsername(searchTerm);
    }
}
