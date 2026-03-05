package com.example.template.repository;

import org.springframework.stereotype.Repository;

import java.io.*;
import java.nio.file.*;

@Repository
public class TemplateRepository {

    
    public String loadTemplate(String templatePath) {
        StringBuilder content = new StringBuilder();

        try {
            System.out.println("Loading template: " + templatePath);

            File templateFile = new File(templatePath);

            if (!templateFile.exists() || !templateFile.isFile()) {
                System.err.println("Template not found: " + templatePath);
                return "<!-- Template not found: " + templatePath + " -->";
            }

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
