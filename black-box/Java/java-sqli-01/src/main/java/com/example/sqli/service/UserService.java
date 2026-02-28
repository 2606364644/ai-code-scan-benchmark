package com.example.sqli.service;

import com.example.sqli.model.User;
import com.example.sqli.repository.UserRepository;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.logging.Logger;

/**
 * User Service - Propagation Layer
 * Propagates tainted data from controller to repository
 */
@Service
public class UserService {

    private static final Logger logger = Logger.getLogger(UserService.class.getName());

    @Autowired
    private UserRepository userRepository;

    /**
     * Find users by username - PROPAGATION METHOD
     * Adds business logic while propagating tainted data
     */
    public List<User> findUsersByUsername(String username) {
        logger.info("Searching users with username: " + username);

        // Business logic: validate non-null
        if (username == null) {
            username = "";
        }

        // Apply some business rules
        String processedUsername = applyBusinessRules(username);

        // Propagate to repository (SINK)
        return userRepository.findByUsername(processedUsername);
    }

    /**
     * Apply business rules to username
     * Simulates complex processing while maintaining taint
     */
    private String applyBusinessRules(String username) {
        // Simulate business logic: convert to lowercase
        String processed = username.toLowerCase();

        // Add wildcard for partial matching (increases SQL injection risk)
        if (!processed.contains("%")) {
            processed = "%" + processed + "%";
        }

        return processed;
    }
}
