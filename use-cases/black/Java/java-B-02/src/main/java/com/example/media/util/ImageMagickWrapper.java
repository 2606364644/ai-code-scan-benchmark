package com.example.media.util;

import org.springframework.stereotype.Component;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.util.ArrayList;
import java.util.List;

@Component
public class ImageMagickWrapper {

    public String processImage(String inputFile, String outputFile, String operation, String params) {
        StringBuilder result = new StringBuilder();

        try {
            String validatedParams = validateOperationParams(operation, params);
            if (validatedParams == null) {
                return "Error: Invalid parameters for operation: " + operation;
            }

            List<String> command = buildImageMagickCommand(inputFile, outputFile, operation, validatedParams);

            System.out.println("Executing ImageMagick: " + String.join(" ", command));

            ProcessBuilder pb = new ProcessBuilder(command);
            pb.redirectErrorStream(false);
            Process process = pb.start();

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

    private String validateOperationParams(String operation, String params) {
        if (params == null) return null;
        switch (operation) {
            case "resize":
                if (params.matches("\\d+x\\d+")) return params;
                break;
            case "rotate":
                if (params.matches("\\d+")) return params;
                break;
            case "crop":
                if (params.matches("\\d+x\\d+\\+\\d+\\+\\d+")) return params;
                break;
            case "blur":
                if (params.matches("\\d+x\\d+")) return params;
                break;
        }
        return null;
    }

    private List<String> buildImageMagickCommand(String input, String output, String operation, String params) {
        List<String> command = new ArrayList<>();
        command.add("convert");
        command.add(input);

        switch (operation) {
            case "resize":
                command.add("-resize");
                command.add(params);
                break;
            case "rotate":
                command.add("-rotate");
                command.add(params);
                break;
            case "crop":
                command.add("-crop");
                command.add(params);
                break;
            case "blur":
                command.add("-blur");
                command.add(params);
                break;
        }

        command.add(output);
        return command;
    }

    public String compositeImages(String background, String overlay, String output, String geometry) {
        StringBuilder result = new StringBuilder();

        try {
            List<String> command = new ArrayList<>();
            command.add("composite");
            command.add("-geometry");
            command.add(geometry);
            command.add(overlay);
            command.add(background);
            command.add(output);

            System.out.println("Executing ImageMagick composite: " + String.join(" ", command));

            ProcessBuilder pb = new ProcessBuilder(command);
            pb.redirectErrorStream(false);
            Process process = pb.start();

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

    public String applyEffects(String inputFile, String outputFile, String effects) {
        StringBuilder result = new StringBuilder();

        try {
            List<String> command = new ArrayList<>();
            command.add("convert");
            command.add(inputFile);

            for (String effect : effects.split(",")) {
                String trimmed = effect.trim();
                if (trimmed.matches("[a-zA-Z0-9_\\-]+")) {
                    command.add("-" + trimmed);
                }
            }

            command.add(outputFile);

            System.out.println("Executing ImageMagick: " + String.join(" ", command));

            ProcessBuilder pb = new ProcessBuilder(command);
            pb.redirectErrorStream(false);
            Process process = pb.start();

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
