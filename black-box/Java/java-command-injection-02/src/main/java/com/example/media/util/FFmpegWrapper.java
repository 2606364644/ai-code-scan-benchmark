package com.example.media.util;

import org.springframework.stereotype.Component;

import java.io.BufferedReader;
import java.io.InputStreamReader;

/**
 * FFmpeg Wrapper - SINK POINT
 * Contains command injection vulnerabilities through ffmpeg execution
 */
@Component
public class FFmpegWrapper {

    /**
     * Convert video - COMMAND INJECTION SINK
     * Vulnerable: executes ffmpeg with user-controlled parameters
     */
    public String convertVideo(String inputFile, String outputFile, String options) {
        StringBuilder result = new StringBuilder();

        try {
            // VULNERABLE: Command injection through ffmpeg parameters
            // User can inject commands through file paths or options
            String command = "ffmpeg -i " + inputFile + " " + options + " " + outputFile;

            System.out.println("Executing ffmpeg: " + command);

            // Execute via shell - allows command injection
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
            result.append("Conversion completed with exit code: ").append(exitCode);

            reader.close();
            errorReader.close();

        } catch (Exception e) {
            result.append("Error: ").append(e.getMessage());
            e.printStackTrace();
        }

        return result.toString();
    }

}
