package com.example.media.service;

import com.example.media.util.FFmpegWrapper;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.logging.Logger;

/**
 * Media Service - Propagation Layer
 * Propagates tainted data through media processing pipeline
 */
@Service
public class MediaService {

    private static final Logger logger = Logger.getLogger(MediaService.class.getName());

    @Autowired
    private FFmpegWrapper ffmpegWrapper;

    /**
     * Convert video - PROPAGATION METHOD
     * HAS PROTECTION: Character blacklist and extension whitelist
     * BYPASS: Encoding, glob patterns, relative paths can bypass
     */
    public String convertVideo(String input, String output, String format, String resolution) {
        logger.info("Converting video: " + input + " to " + output + " as " + format);

        // PROTECTION: Remove dangerous characters (incomplete)
        input = sanitizeFilePath(input);
        output = sanitizeFilePath(output);

        // PROTECTION: Validate file extensions (can be bypassed)
        if (!hasAllowedExtension(input)) {
            logger.warning("Input file has invalid extension");
            return "Error: Invalid input file extension";
        }

        // Apply business logic
        String validatedInput = validateInputFile(input);
        String validatedOutput = ensureExtension(output, format);

        // Build conversion options
        String options = buildConversionOptions(format, resolution);

        // Propagate to FFmpeg wrapper (SINK)
        return ffmpegWrapper.convertVideo(validatedInput, validatedOutput, options);
    }

    /**
     * Validate input file (insufficient)
     */
    private String validateInputFile(String path) {
        // Only removes quotes (insufficient protection)
        return path.replace("\"", "").replace("'", "");
    }

    /**
     * Ensure file has correct extension
     */
    private String ensureExtension(String filename, String ext) {
        if (!filename.toLowerCase().endsWith("." + ext.toLowerCase())) {
            filename = filename + "." + ext;
        }
        return filename;
    }

    /**
     * Build conversion options
     */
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

    /**
     * Sanitize file path - INCOMPLETE PROTECTION
     * Only removes some dangerous characters, can be bypassed
     */
    private String sanitizeFilePath(String path) {
        // VULNERABILITY: Incomplete character blacklist
        path = path.replace(";", "");
        path = path.replace("|", "");
        path = path.replace("&", "");
        path = path.replace("$", "");
        path = path.replace("`", "");
        return path;
    }

    /**
     * Check if file has allowed extension - WEAK PROTECTION
     */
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
