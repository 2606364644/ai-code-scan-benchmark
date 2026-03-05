package com.example.media.util;

import org.springframework.stereotype.Component;

import java.io.BufferedReader;
import java.io.InputStreamReader;

@Component
public class FFmpegWrapper {

    
    public String convertVideo(String inputFile, String outputFile, String options) {
        StringBuilder result = new StringBuilder();

        try {

            String command = "ffmpeg -i " + inputFile + " " + options + " " + outputFile;

            System.out.println("Executing ffmpeg: " + command);

            Process process = Runtime.getRuntime().exec(new String[]{"/bin/sh", "-c", command});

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
