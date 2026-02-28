package com.example.template.repository;

import org.springframework.stereotype.Repository;

import java.io.*;
import java.nio.file.*;

/**
 * Template Repository - SINK POINT
 * Contains path traversal vulnerabilities through template file operations
 */
@Repository
public class TemplateRepository {

    /**
     * Load template - PATH TRAVERSAL SINK
     * Vulnerable: loads file from user-controlled path
     */
    public String loadTemplate(String templatePath) {
        StringBuilder content = new StringBuilder();

        try {
            System.out.println("Loading template: " + templatePath);

            // VULNERABLE: Path traversal - directly reading from user-controlled path
            File templateFile = new File(templatePath);

            if (!templateFile.exists() || !templateFile.isFile()) {
                System.err.println("Template not found: " + templatePath);
                return "<!-- Template not found: " + templatePath + " -->";
            }

            // Read file content
            try (BufferedReader reader = new BufferedReader(new FileReader(templateFile))) {
                String line;
                while ((line = reader.readLine()) != null) {
                    content.append(line).append("\n");
                }
            }

            System.out.println("Template loaded successfully");

        } catch (IOException e) {
            System.err.println("Error loading template: " + e.getMessage());
            e.printStackTrace();
            return "<!-- Error loading template: " + e.getMessage() + " -->";
        }

        return content.toString();
    }

}
