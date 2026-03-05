package com.example.system.controller;

import com.example.system.model.CommandResponse;
import com.example.system.service.SystemService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/system")
public class SystemController {

    @Autowired
    private SystemService systemService;

    
    @GetMapping("/ping")
    public CommandResponse pingHost(@RequestParam("host") String hostname,
                                    @RequestParam(value = "count", defaultValue = "4") int count) {

        String targetHost = hostname;

        if (targetHost == null || targetHost.isEmpty()) {
            return new CommandResponse(false, "Host is required", "");
        }

        targetHost = targetHost.trim();

        if (count < 1 || count > 10) {
            count = 4;
        }

        String result = systemService.pingHost(targetHost, count);

        return new CommandResponse(true, "Ping executed", result);
    }
}
