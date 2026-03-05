package com.example.template.controller;

import com.example.template.model.TemplateRequest;
import com.example.template.model.TemplateResponse;
import com.example.template.service.TemplateService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

import java.util.Map;

@RestController
@RequestMapping("/api/templates")
public class TemplateController {

    @Autowired
    private TemplateService templateService;

    
    @PostMapping("/render")
    public TemplateResponse renderTemplate(@RequestBody TemplateRequest request) {

        String templateName = request.getTemplateName();
        Map<String, Object> variables = request.getVariables();

        if (templateName == null || templateName.isEmpty()) {
            return new TemplateResponse(false, "Template name required", "");
        }

        templateName = templateName.trim();

        String rendered = templateService.renderTemplate(templateName, variables);

        return new TemplateResponse(true, "Template rendered", rendered);
    }
}
