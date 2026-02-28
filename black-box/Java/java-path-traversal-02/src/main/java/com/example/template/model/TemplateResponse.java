package com.example.template.model;

/**
 * Template Response Model
 */
public class TemplateResponse {
    private boolean success;
    private String message;
    private String content;

    public TemplateResponse() {}

    public TemplateResponse(boolean success, String message, String content) {
        this.success = success;
        this.message = message;
        this.content = content;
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

    public String getContent() {
        return content;
    }

    public void setContent(String content) {
        this.content = content;
    }
}
