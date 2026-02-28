package com.example.template.service;

import com.example.template.repository.TemplateRepository;
import com.example.template.util.TemplateParser;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.Map;
import java.util.logging.Logger;

/**
 * Template Service - Propagation Layer
 * Propagates tainted paths through template processing logic
 */
@Service
public class TemplateService {

    private static final Logger logger = Logger.getLogger(TemplateService.class.getName());

    @Autowired
    private TemplateRepository templateRepository;

    @Autowired
    private TemplateParser templateParser;

    private static final String TEMPLATE_BASE_DIR = "/var/www/templates";

    /**
     * Render template - PROPAGATION METHOD
     * HAS PROTECTION: Simple ".." removal
     * BYPASS: URL encoding, alternative sequences like "....//", multiple encodings
     */
    public String renderTemplate(String templateName, Map<String, Object> variables) {
        logger.info("Rendering template: " + templateName);

        // PROTECTION: Remove ".." sequences (incomplete)
        templateName = templateName.replace("..", "");

        // Apply business logic
        String validatedName = validateTemplateName(templateName);

        // Build template path
        String templatePath = buildTemplatePath(validatedName);

        // Load template content (SINK)
        String templateContent = templateRepository.loadTemplate(templatePath);

        // Parse and render with variables
        return templateParser.parse(templateContent, variables);
    }

    /**
     * Validate template name (weak validation)
     */
    private String validateTemplateName(String name) {
        if (name.contains("..")) {
            name = name.replace("..", "");
        }
        return name;
    }

    /**
     * Build template path (vulnerable)
     */
    private String buildTemplatePath(String templateName) {
        if (!templateName.endsWith(".html") && !templateName.endsWith(".tpl")) {
            templateName = templateName + ".html";
        }
        // Direct concatenation (vulnerable)
        return TEMPLATE_BASE_DIR + "/" + templateName;
    }
}
