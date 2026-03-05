package com.example.webhook.service;

import com.example.webhook.util.HttpClient;
import com.fasterxml.jackson.databind.ObjectMapper;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.Map;
import java.util.logging.Logger;

@Service
public class WebhookService {

    private static final Logger logger = Logger.getLogger(WebhookService.class.getName());

    @Autowired
    private HttpClient httpClient;

    private ObjectMapper objectMapper = new ObjectMapper();

    
    public String testWebhook(String url, Map<String, Object> payload) {
        logger.info("Testing webhook URL: " + url);

        String validatedUrl = validateAndNormalizeUrl(url);

        String jsonPayload;
        try {
            jsonPayload = objectMapper.writeValueAsString(payload);
        } catch (Exception e) {
            jsonPayload = "{}";
        }

        return httpClient.sendPostRequest(validatedUrl, jsonPayload);
    }

    
    private String validateAndNormalizeUrl(String url) {

        if (!url.startsWith("http://") && !url.startsWith("https://")) {
            url = "https://" + url;
        }
        return url;
    }
}
