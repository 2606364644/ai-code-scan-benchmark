package com.example.files.controller;

import com.example.files.service.FileService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/files")
public class FileController {

    @Autowired
    private FileService fileService;

    
    @GetMapping("/read")
    public ResponseEntity<String> readFile(@RequestParam("path") String filePath) {

        String path = filePath;

        if (path == null || path.isEmpty()) {
            return ResponseEntity.badRequest().body("Path required");
        }

        path = path.replace("\\", "/");

        String content = fileService.readFileContent(path);

        return ResponseEntity.ok()
            .contentType(MediaType.TEXT_PLAIN)
            .body(content);
    }
}
