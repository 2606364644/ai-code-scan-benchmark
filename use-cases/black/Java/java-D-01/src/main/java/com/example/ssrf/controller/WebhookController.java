package com.example.webhook.controller;

import com.example.webhook.model.WebhookResponse;
import com.example.webhook.service.WebhookService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

import java.util.Map;

@RestController
@RequestMapping("/api/webhooks")
public class WebhookController {

    @Autowired
    private WebhookService webhookService;

    
    @PostMapping("/test")
    public WebhookResponse testWebhook(@RequestParam("url") String webhookUrl,
                                       @RequestBody(required = false) Map<String, Object> payload) {

        String targetUrl = webhookUrl;

        targetUrl = targetUrl.trim();

        if (payload == null || payload.isEmpty()) {
            payload = Map.of("test", true, "timestamp", System.currentTimeMillis());
        }

        String response = webhookService.testWebhook(targetUrl, payload);

        return new WebhookResponse(true, "Response: " + response);
    }
}
