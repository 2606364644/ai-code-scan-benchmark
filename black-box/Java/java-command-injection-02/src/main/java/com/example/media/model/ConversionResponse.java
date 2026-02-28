package com.example.media.model;

/**
 * Conversion Response Model
 */
public class ConversionResponse {
    private boolean success;
    private String message;
    private String details;

    public ConversionResponse() {}

    public ConversionResponse(boolean success, String message, String details) {
        this.success = success;
        this.message = message;
        this.details = details;
    }

    public boolean isSuccess() {
        return success;
    }

    public void setSuccess(boolean success) {
        this.success = success;
    }

    public String getMessage() {
        return message;
    }

    public void setMessage(String message) {
        this.message = message;
    }

    public String getDetails() {
        return details;
    }

    public void setDetails(String details) {
        this.details = details;
    }
}
