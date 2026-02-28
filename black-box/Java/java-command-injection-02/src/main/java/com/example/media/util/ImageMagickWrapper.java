package com.example.media.util;

import org.springframework.stereotype.Component;

import java.io.BufferedReader;
import java.io.InputStreamReader;

/**
 * ImageMagick Wrapper - SINK POINT
 * Contains command injection vulnerabilities through ImageMagick execution
 */
@Component
public class ImageMagickWrapper {

    /**
     * Process image - COMMAND INJECTION SINK
     * Vulnerable: executes ImageMagick convert with user-controlled parameters
     */
    public String processImage(String inputFile, String outputFile, String operation, String params) {
        StringBuilder result = new StringBuilder();

        try {
            // Build ImageMagick command based on operation
            String command = buildImageMagickCommand(inputFile, outputFile, operation, params);

            System.out.println("Executing ImageMagick: " + command);

            // VULNERABLE: Command injection through shell execution
            Process process = Runtime.getRuntime().exec(new String[]{"/bin/sh", "-c", command});

            // Read output
            BufferedReader reader = new BufferedReader(
                new InputStreamReader(process.getInputStream())
            );
            BufferedReader errorReader = new BufferedReader(
                new InputStreamReader(process.getErrorStream())
            );

            String line;
            while ((line = errorReader.readLine()) != null) {
                result.append(line).append("\n");
            }

            int exitCode = process.waitFor();
            result.append("Image processing completed with exit code: ").append(exitCode);

            reader.close();
            errorReader.close();

        } catch (Exception e) {
            result.append("Error: ").append(e.getMessage());
            e.printStackTrace();
        }

        return result.toString();
    }

    /**
     * Build ImageMagick command - creates vulnerable command string
     */
    private String buildImageMagickCommand(String input, String output, String operation, String params) {
        StringBuilder command = new StringBuilder("convert ");
        command.append(input).append(" ");

        // Add operation-specific parameters
        switch (operation) {
            case "resize":
                // VULNERABLE: params directly from user input
                command.append("-resize ").append(params).append(" ");
                break;
            case "rotate":
                // VULNERABLE: params directly from user input
                command.append("-rotate ").append(params).append(" ");
                break;
            case "crop":
                // VULNERABLE: params directly from user input
                command.append("-crop ").append(params).append(" ");
                break;
            case "blur":
                command.append("-blur ").append(params).append(" ");
                break;
        }

        command.append(output);

        return command.toString();
    }

    /**
     * Create composite image - COMMAND INJECTION SINK
     */
    public String compositeImages(String background, String overlay, String output, String geometry) {
        StringBuilder result = new StringBuilder();

        try {
            // VULNERABLE: Command injection through geometry parameter
            String command = "composite -geometry " + geometry + " " + overlay + " " + background + " " + output;

            System.out.println("Executing ImageMagick composite: " + command);

            Process process = Runtime.getRuntime().exec(new String[]{"/bin/sh", "-c", command});

            BufferedReader errorReader = new BufferedReader(
                new InputStreamReader(process.getErrorStream())
            );

            String line;
            while ((line = errorReader.readLine()) != null) {
                result.append(line).append("\n");
            }

            int exitCode = process.waitFor();
            result.append("Composite completed with exit code: ").append(exitCode);

            errorReader.close();

        } catch (Exception e) {
            result.append("Error: ").append(e.getMessage());
            e.printStackTrace();
        }

        return result.toString();
    }

    /**
     * Apply image effects - COMMAND INJECTION SINK
     */
    public String applyEffects(String inputFile, String outputFile, String effects) {
        StringBuilder result = new StringBuilder();

        try {
            // VULNERABLE: effects parameter from user input
            String command = "convert " + inputFile + " " + effects + " " + outputFile;

            System.out.println("Executing ImageMagick: " + command);

            Process process = Runtime.getRuntime().exec(new String[]{"/bin/sh", "-c", command});

            BufferedReader errorReader = new BufferedReader(
                new InputStreamReader(process.getErrorStream())
            );

            String line;
            while ((line = errorReader.readLine()) != null) {
                result.append(line).append("\n");
            }

            int exitCode = process.waitFor();
            result.append("Effects applied with exit code: ").append(exitCode);

            errorReader.close();

        } catch (Exception e) {
            result.append("Error: ").append(e.getMessage());
            e.printStackTrace();
        }

        return result.toString();
    }
}
