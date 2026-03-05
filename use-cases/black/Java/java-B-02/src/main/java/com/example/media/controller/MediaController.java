package com.example.media.controller;

import com.example.media.model.ConversionRequest;
import com.example.media.model.ConversionResponse;
import com.example.media.service.MediaService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

@RestController
@RequestMapping("/api/media")
public class MediaController {

    @Autowired
    private MediaService mediaService;

    
    @PostMapping("/convert-video")
    public ConversionResponse convertVideo(@RequestBody ConversionRequest request) {

        String inputFile = request.getInputFile();
        String outputFile = request.getOutputFile();
        String format = request.getFormat();
        String resolution = request.getResolution();

        if (inputFile == null || outputFile == null) {
            return new ConversionResponse(false, "Input and output files required", "");
        }

        inputFile = inputFile.trim();
        outputFile = outputFile.trim();

        if (format == null || format.isEmpty()) {
            format = "mp4";
        }

        String result = mediaService.convertVideo(inputFile, outputFile, format, resolution);

        return new ConversionResponse(true, "Conversion completed", result);
    }
}
