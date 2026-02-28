package com.example.media.controller;

import com.example.media.model.ConversionRequest;
import com.example.media.model.ConversionResponse;
import com.example.media.service.MediaService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

/**
 * Media Controller - Entry Point
 * Vulnerability: Command Injection through media processing tools (ffmpeg, imagemagick)
 */
@RestController
@RequestMapping("/api/media")
public class MediaController {

    @Autowired
    private MediaService mediaService;

    /**
     * Convert video format - VULNERABLE ENDPOINT
     * Entry point for tainted file paths and parameters
     */
    @PostMapping("/convert-video")
    public ConversionResponse convertVideo(@RequestBody ConversionRequest request) {
        // Tainted data from request
        String inputFile = request.getInputFile();
        String outputFile = request.getOutputFile();
        String format = request.getFormat();
        String resolution = request.getResolution();

        // Basic validation
        if (inputFile == null || outputFile == null) {
            return new ConversionResponse(false, "Input and output files required", "");
        }

        // Weak sanitization
        inputFile = inputFile.trim();
        outputFile = outputFile.trim();

        // Default values
        if (format == null || format.isEmpty()) {
            format = "mp4";
        }

        // Propagate to service
        String result = mediaService.convertVideo(inputFile, outputFile, format, resolution);

        return new ConversionResponse(true, "Conversion completed", result);
    }
}
