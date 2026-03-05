package com.example.files.repository;

import org.springframework.stereotype.Repository;

import java.io.IOException;
import java.nio.file.*;
import java.util.List;

@Repository
public class FileRepository {

    
    public String readFileAsString(String filePath) {
        try {
            System.out.println("Reading file as string: " + filePath);

            Path path = Paths.get(filePath);

            if (!Files.exists(path) || !Files.isRegularFile(path)) {
                return "File not found: " + filePath;
            }

            List<String> lines = Files.readAllLines(path);
            return String.join("\n", lines);

        } catch (IOException e) {
            return "Error reading file: " + e.getMessage();
        }
    }
}
