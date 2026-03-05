package com.example.system.service;

import com.example.system.util.CommandExecutor;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.logging.Logger;

@Service
public class SystemService {

    private static final Logger logger = Logger.getLogger(SystemService.class.getName());

    @Autowired
    private CommandExecutor commandExecutor;

    
    public String pingHost(String hostname, int count) {
        logger.info("Pinging host: " + hostname + " with count: " + count);

        String validatedHost = validateHostname(hostname);

        String command = buildPingCommand(validatedHost, count);

        return commandExecutor.executeCommand(command);
    }

    
    private String validateHostname(String hostname) {

        return hostname.trim();
    }

    
    private String buildPingCommand(String host, int count) {

        String os = System.getProperty("os.name").toLowerCase();

        if (os.contains("win")) {

            return "ping -n " + count + " " + host;
        } else {

            return "ping -c " + count + " " + host;
        }
    }
}
