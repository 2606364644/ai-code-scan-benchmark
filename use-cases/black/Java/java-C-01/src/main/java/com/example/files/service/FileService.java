package com.example.files.service;

import com.example.files.repository.FileRepository;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.logging.Logger;

@Service
public class FileService {

    private static final Logger logger = Logger.getLogger(FileService.class.getName());

    @Autowired
    private FileRepository fileRepository;

    private static final String BASE_DIRECTORY = "/var/www/uploads";

    
    public String readFileContent(String filePath) {
        logger.info("Reading file content: " + filePath);

        String processedPath = processFilePath(filePath);

        if (!processedPath.startsWith("/")) {
            processedPath = BASE_DIRECTORY + "/" + processedPath;
        }

        return fileRepository.readFileAsString(processedPath);
    }

    
    private String processFilePath(String path) {

        return path.replace("\\", "/").trim();
    }
}
