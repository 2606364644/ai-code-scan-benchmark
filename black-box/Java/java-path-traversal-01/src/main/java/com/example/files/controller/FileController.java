package com.example.files.controller;

import com.example.files.service.FileService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

/**
 * File Controller - Entry Point
 * Vulnerability: Path Traversal through user-controlled file paths
 */
@RestController
@RequestMapping("/api/files")
public class FileController {

    @Autowired
    private FileService fileService;

    /**
     * Read file content - VULNERABLE ENDPOINT
     * Entry point for tainted file path parameter
     */
    @GetMapping("/read")
    public ResponseEntity<String> readFile(@RequestParam("path") String filePath) {
        // Tainted file path
        String path = filePath;

        // Minimal validation
        if (path == null || path.isEmpty()) {
            return ResponseEntity.badRequest().body("Path required");
        }

        // Weak normalization
        path = path.replace("\\", "/");

        // Propagate to service
        String content = fileService.readFileContent(path);

        return ResponseEntity.ok()
            .contentType(MediaType.TEXT_PLAIN)
            .body(content);
    }
}
