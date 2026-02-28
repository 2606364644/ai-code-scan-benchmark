package com.example.files.repository;

import org.springframework.stereotype.Repository;

import java.io.IOException;
import java.nio.file.*;
import java.util.List;

/**
 * File Repository - SINK POINT
 * Contains path traversal vulnerabilities through direct file system operations
 */
@Repository
public class FileRepository {

    /**
     * Read file as string - PATH TRAVERSAL SINK
     * Vulnerable: directly reads from user-controlled path
     */
    public String readFileAsString(String filePath) {
        try {
            System.out.println("Reading file as string: " + filePath);

            // VULNERABLE: Path traversal - directly reading from user-controlled path
            Path path = Paths.get(filePath);

            if (!Files.exists(path) || !Files.isRegularFile(path)) {
                return "File not found: " + filePath;
            }

            // Read all lines
            List<String> lines = Files.readAllLines(path);
            return String.join("\n", lines);

        } catch (IOException e) {
            return "Error reading file: " + e.getMessage();
        }
    }
}
