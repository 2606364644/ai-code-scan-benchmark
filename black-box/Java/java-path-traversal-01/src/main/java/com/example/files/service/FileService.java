package com.example.files.service;

import com.example.files.repository.FileRepository;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.logging.Logger;

/**
 * File Service - Propagation Layer
 * Propagates tainted file paths through business logic
 */
@Service
public class FileService {

    private static final Logger logger = Logger.getLogger(FileService.class.getName());

    @Autowired
    private FileRepository fileRepository;

    private static final String BASE_DIRECTORY = "/var/www/uploads";

    /**
     * Read file content - PROPAGATION METHOD
     */
    public String readFileContent(String filePath) {
        logger.info("Reading file content: " + filePath);

        // Apply business rules
        String processedPath = processFilePath(filePath);

        // Check if path is relative or absolute
        if (!processedPath.startsWith("/")) {
            processedPath = BASE_DIRECTORY + "/" + processedPath;
        }

        // Propagate to repository (SINK)
        return fileRepository.readFileAsString(processedPath);
    }

    /**
     * Process file path (weak processing)
     */
    private String processFilePath(String path) {
        // Weak normalization - doesn't prevent all traversal attempts
        return path.replace("\\", "/").trim();
    }
}
