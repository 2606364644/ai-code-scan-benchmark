package com.example.command.model;

import java.util.HashMap;
import java.util.Map;

/**
 * Command Request Model
 */
public class CommandRequest {
    private Map<String, String> parameters;

    public CommandRequest() {
        this.parameters = new HashMap<>();
    }

    public CommandRequest(Map<String, String> parameters) {
        this.parameters = parameters != null ? parameters : new HashMap<>();
    }

    public Map<String, String> getParameters() {
        return parameters;
    }

    public void setParameters(Map<String, String> parameters) {
        this.parameters = parameters;
    }

    public String getParameter(String key) {
        return parameters.get(key);
    }

    public void setParameter(String key, String value) {
        parameters.put(key, value);
    }
}
