package com.example.media.service;

import com.example.media.util.FFmpegWrapper;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.logging.Logger;

@Service
public class MediaService {

    private static final Logger logger = Logger.getLogger(MediaService.class.getName());

    @Autowired
    private FFmpegWrapper ffmpegWrapper;

    
    public String convertVideo(String input, String output, String format, String resolution) {
        logger.info("Converting video: " + input + " to " + output + " as " + format);

        input = sanitizeFilePath(input);
        output = sanitizeFilePath(output);

        if (!hasAllowedExtension(input)) {
            logger.warning("Input file has invalid extension");
            return "Error: Invalid input file extension";
        }

        String validatedInput = validateInputFile(input);
        String validatedOutput = ensureExtension(output, format);

        String options = buildConversionOptions(format, resolution);

        return ffmpegWrapper.convertVideo(validatedInput, validatedOutput, options);
    }

    
    private String validateInputFile(String path) {

        return path.replace("\"", "").replace("'", "");
    }

    
    private String ensureExtension(String filename, String ext) {
        if (!filename.toLowerCase().endsWith("." + ext.toLowerCase())) {
            filename = filename + "." + ext;
        }
        return filename;
    }

    
    private String buildConversionOptions(String format, String resolution) {
        StringBuilder opts = new StringBuilder();

        switch (format.toLowerCase()) {
            case "mp4":
                opts.append("-codec:v libx264 -codec:a aac");
                break;
            case "webm":
                opts.append("-codec:v libvpx -codec:a libvorbis");
                break;
            case "avi":
                opts.append("-codec:v mpeg4");
                break;
        }

        if (resolution != null && !resolution.isEmpty()) {
            opts.append(" -s ").append(resolution);
        }

        return opts.toString();
    }

    
    private String sanitizeFilePath(String path) {

        path = path.replace(";", "");
        path = path.replace("|", "");
        path = path.replace("&", "");
        path = path.replace("$", "");
        path = path.replace("`", "");
        return path;
    }

    
    private boolean hasAllowedExtension(String filename) {
        String lower = filename.toLowerCase();
        String[] allowedExtensions = {".mp4", ".avi", ".mov", ".mkv", ".webm", ".flv"};
        for (String ext : allowedExtensions) {
            if (lower.endsWith(ext)) {
                return true;
            }
        }
        return false;
    }
}
