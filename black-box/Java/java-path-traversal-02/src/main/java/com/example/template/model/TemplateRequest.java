package com.example.template.model;

import java.util.HashMap;
import java.util.Map;

/**
 * Template Request Model
 */
public class TemplateRequest {
    private String templateName;
    private Map<String, Object> variables;
    private String theme;

    public TemplateRequest() {
        this.variables = new HashMap<>();
    }

    public TemplateRequest(String templateName, Map<String, Object> variables) {
        this.templateName = templateName;
        this.variables = variables != null ? variables : new HashMap<>();
    }

    public String getTemplateName() {
        return templateName;
    }

    public void setTemplateName(String templateName) {
        this.templateName = templateName;
    }

    public Map<String, Object> getVariables() {
        return variables;
    }

    public void setVariables(Map<String, Object> variables) {
        this.variables = variables;
    }

    public String getTheme() {
        return theme;
    }

    public void setTheme(String theme) {
        this.theme = theme;
    }
}
