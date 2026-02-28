package com.example.command.service;

import com.example.command.util.CommandExecutor;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.logging.Logger;

/**
 * System Service - Propagation Layer
 * Propagates tainted data to command execution utilities
 */
@Service
public class SystemService {

    private static final Logger logger = Logger.getLogger(SystemService.class.getName());

    @Autowired
    private CommandExecutor commandExecutor;

    /**
     * Ping host - PROPAGATION METHOD
     */
    public String pingHost(String hostname, int count) {
        logger.info("Pinging host: " + hostname + " with count: " + count);

        // Apply business logic
        String validatedHost = validateHostname(hostname);

        // Build ping command
        String command = buildPingCommand(validatedHost, count);

        // Execute command (SINK)
        return commandExecutor.executeCommand(command);
    }

    /**
     * Validate hostname (weak validation)
     */
    private String validateHostname(String hostname) {
        // Only removes leading/trailing whitespace
        return hostname.trim();
    }

    /**
     * Build ping command - creates vulnerable command string
     */
    private String buildPingCommand(String host, int count) {
        // Detect OS for appropriate command
        String os = System.getProperty("os.name").toLowerCase();

        if (os.contains("win")) {
            // Windows ping command
            return "ping -n " + count + " " + host;
        } else {
            // Unix/Linux ping command
            return "ping -c " + count + " " + host;
        }
    }
}
