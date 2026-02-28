package com.example.ssrf.service;

import com.example.ssrf.util.HttpClient;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.Map;
import java.util.logging.Logger;

/**
 * Webhook Service - Propagation Layer
 * Propagates tainted URLs to HTTP client utilities
 */
@Service
public class WebhookService {

    private static final Logger logger = Logger.getLogger(WebhookService.class.getName());

    @Autowired
    private HttpClient httpClient;

    private ObjectMapper objectMapper = new ObjectMapper();

    /**
     * Test webhook - PROPAGATION METHOD
     */
    public String testWebhook(String url, Map<String, Object> payload) {
        logger.info("Testing webhook URL: " + url);

        // Apply business rules
        String validatedUrl = validateAndNormalizeUrl(url);

        // Convert payload to JSON
        String jsonPayload;
        try {
            jsonPayload = objectMapper.writeValueAsString(payload);
        } catch (Exception e) {
            jsonPayload = "{}";
        }

        // Propagate to HTTP client (SINK)
        return httpClient.sendPostRequest(validatedUrl, jsonPayload);
    }

    /**
     * Validate and normalize URL (insufficient protection)
     */
    private String validateAndNormalizeUrl(String url) {
        // Weak validation: only checks protocol
        if (!url.startsWith("http://") && !url.startsWith("https://")) {
            url = "https://" + url;
        }
        return url;
    }
}
