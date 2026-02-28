package com.example.template.controller;

import com.example.template.model.TemplateRequest;
import com.example.template.model.TemplateResponse;
import com.example.template.service.TemplateService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

import java.util.Map;

/**
 * Template Controller - Entry Point
 * Vulnerability: Path Traversal through template rendering
 */
@RestController
@RequestMapping("/api/templates")
public class TemplateController {

    @Autowired
    private TemplateService templateService;

    /**
     * Render template - VULNERABLE ENDPOINT
     * Entry point for tainted template name
     */
    @PostMapping("/render")
    public TemplateResponse renderTemplate(@RequestBody TemplateRequest request) {
        // Tainted data from request
        String templateName = request.getTemplateName();
        Map<String, Object> variables = request.getVariables();

        // Weak validation
        if (templateName == null || templateName.isEmpty()) {
            return new TemplateResponse(false, "Template name required", "");
        }

        // Basic sanitization (insufficient)
        templateName = templateName.trim();

        // Propagate to service
        String rendered = templateService.renderTemplate(templateName, variables);

        return new TemplateResponse(true, "Template rendered", rendered);
    }
}
