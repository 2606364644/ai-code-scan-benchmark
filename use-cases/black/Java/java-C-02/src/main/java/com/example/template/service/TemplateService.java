package com.example.template.service;

import com.example.template.repository.TemplateRepository;
import com.example.template.util.TemplateParser;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.Map;
import java.util.logging.Logger;

@Service
public class TemplateService {

    private static final Logger logger = Logger.getLogger(TemplateService.class.getName());

    @Autowired
    private TemplateRepository templateRepository;

    @Autowired
    private TemplateParser templateParser;

    private static final String TEMPLATE_BASE_DIR = "/var/www/templates";

    
    public String renderTemplate(String templateName, Map<String, Object> variables) {
        logger.info("Rendering template: " + templateName);

        templateName = templateName.replace("..", "");

        String validatedName = validateTemplateName(templateName);

        String templatePath = buildTemplatePath(validatedName);

        String templateContent = templateRepository.loadTemplate(templatePath);

        return templateParser.parse(templateContent, variables);
    }

    
    private String validateTemplateName(String name) {
        if (name.contains("..")) {
            name = name.replace("..", "");
        }
        return name;
    }

    
    private String buildTemplatePath(String templateName) {
        if (!templateName.endsWith(".html") && !templateName.endsWith(".tpl")) {
            templateName = templateName + ".html";
        }

        return TEMPLATE_BASE_DIR + "/" + templateName;
    }
}
