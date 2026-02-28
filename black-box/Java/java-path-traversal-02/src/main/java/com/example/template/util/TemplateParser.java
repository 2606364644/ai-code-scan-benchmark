package com.example.template.util;

import org.springframework.stereotype.Component;

import java.util.Map;
import java.util.regex.Matcher;
import java.util.regex.Pattern;

/**
 * Template Parser Utility
 * Parses and renders templates with variables
 */
@Component
public class TemplateParser {

    private static final Pattern VARIABLE_PATTERN = Pattern.compile("\\{\\{\\s*([\\w.]+)\\s*\\}\\}");
    private static final Pattern INCLUDE_PATTERN = Pattern.compile("\\{%\\s*include\\s+['\"]([^'\"]+)['\"]\\s*%\\}");

    /**
     * Parse template and replace variables
     */
    public String parse(String template, Map<String, Object> variables) {
        if (template == null || template.isEmpty()) {
            return "";
        }

        String result = template;

        // Replace variables
        if (variables != null && !variables.isEmpty()) {
            result = replaceVariables(result, variables);
        }

        // Process includes (could lead to additional path traversal)
        result = processIncludes(result);

        return result;
    }

    /**
     * Replace template variables with values
     */
    private String replaceVariables(String template, Map<String, Object> variables) {
        Matcher matcher = VARIABLE_PATTERN.matcher(template);
        StringBuffer result = new StringBuffer();

        while (matcher.find()) {
            String variableName = matcher.group(1);
            Object value = getVariableValue(variableName, variables);
            matcher.appendReplacement(result, Matcher.quoteReplacement(value.toString()));
        }

        matcher.appendTail(result);
        return result.toString();
    }

    /**
     * Get variable value from map (supports nested access)
     */
    private Object getVariableValue(String variableName, Map<String, Object> variables) {
        if (variableName.contains(".")) {
            // Nested variable access
            String[] parts = variableName.split("\\.");
            Object current = variables.get(parts[0]);

            for (int i = 1; i < parts.length && current != null; i++) {
                if (current instanceof Map) {
                    current = ((Map<?, ?>) current).get(parts[i]);
                } else {
                    break;
                }
            }

            return current != null ? current : "";
        }

        Object value = variables.get(variableName);
        return value != null ? value : "";
    }

    /**
     * Process template includes
     */
    private String processIncludes(String template) {
        Matcher matcher = INCLUDE_PATTERN.matcher(template);
        StringBuffer result = new StringBuffer();

        while (matcher.find()) {
            String includePath = matcher.group(1);
            // Note: In production, this would load the included template
            // This could lead to path traversal if not properly validated
            String replacement = "<!-- Include: " + includePath + " -->";
            matcher.appendReplacement(result, Matcher.quoteReplacement(replacement));
        }

        matcher.appendTail(result);
        return result.toString();
    }

    /**
     * Escape HTML to prevent XSS
     */
    public String escapeHtml(String text) {
        if (text == null) {
            return "";
        }

        return text.replace("&", "&amp;")
                   .replace("<", "&lt;")
                   .replace(">", "&gt;")
                   .replace("\"", "&quot;")
                   .replace("'", "&#x27;");
    }
}
