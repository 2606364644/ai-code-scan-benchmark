package com.example.command.controller;

import com.example.command.model.CommandResponse;
import com.example.command.service.SystemService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

/**
 * System Controller - Entry Point
 * Vulnerability: Command Injection through system diagnostic tools
 */
@RestController
@RequestMapping("/api/system")
public class SystemController {

    @Autowired
    private SystemService systemService;

    /**
     * Network diagnostics - VULNERABLE ENDPOINT
     * Entry point for tainted host parameter
     */
    @GetMapping("/ping")
    public CommandResponse pingHost(@RequestParam("host") String hostname,
                                    @RequestParam(value = "count", defaultValue = "4") int count) {
        // Tainted data from URL parameter
        String targetHost = hostname;

        // Weak validation - only checks for null
        if (targetHost == null || targetHost.isEmpty()) {
            return new CommandResponse(false, "Host is required", "");
        }

        // Basic sanitization (insufficient)
        targetHost = targetHost.trim();

        // Validate count parameter
        if (count < 1 || count > 10) {
            count = 4;
        }

        // Propagate to service
        String result = systemService.pingHost(targetHost, count);

        return new CommandResponse(true, "Ping executed", result);
    }
}
