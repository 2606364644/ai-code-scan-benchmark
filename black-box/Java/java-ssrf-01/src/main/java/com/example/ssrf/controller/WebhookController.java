package com.example.ssrf.controller;

import com.example.ssrf.model.WebhookResponse;
import com.example.ssrf.service.WebhookService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

import java.util.Map;

/**
 * Webhook Controller - Entry Point
 * Vulnerability: SSRF through user-controlled URL
 */
@RestController
@RequestMapping("/api/webhooks")
public class WebhookController {

    @Autowired
    private WebhookService webhookService;

    /**
     * Test webhook - VULNERABLE ENDPOINT
     * Entry point: immediately triggers HTTP request to user-provided URL
     */
    @PostMapping("/test")
    public WebhookResponse testWebhook(@RequestParam("url") String webhookUrl,
                                       @RequestBody(required = false) Map<String, Object> payload) {
        // Tainted URL from query parameter
        String targetUrl = webhookUrl;

        // Basic sanitization (insufficient)
        targetUrl = targetUrl.trim();

        // Add default payload if none provided
        if (payload == null || payload.isEmpty()) {
            payload = Map.of("test", true, "timestamp", System.currentTimeMillis());
        }

        // Propagate to service for HTTP request
        String response = webhookService.testWebhook(targetUrl, payload);

        return new WebhookResponse(true, "Response: " + response);
    }
}
