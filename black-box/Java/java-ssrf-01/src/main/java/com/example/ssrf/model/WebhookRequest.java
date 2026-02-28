package com.example.ssrf.model;

/**
 * Webhook Request Model
 */
public class WebhookRequest {
    private String callbackUrl;
    private String eventType;
    private String authToken;

    public WebhookRequest() {}

    public WebhookRequest(String callbackUrl, String eventType, String authToken) {
        this.callbackUrl = callbackUrl;
        this.eventType = eventType;
        this.authToken = authToken;
    }

    public String getCallbackUrl() {
        return callbackUrl;
    }

    public void setCallbackUrl(String callbackUrl) {
        this.callbackUrl = callbackUrl;
    }

    public String getEventType() {
        return eventType;
    }

    public void setEventType(String eventType) {
        this.eventType = eventType;
    }

    public String getAuthToken() {
        return authToken;
    }

    public void setAuthToken(String authToken) {
        this.authToken = authToken;
    }
}
