package com.example.system.util;

import org.springframework.stereotype.Component;

import java.io.BufferedReader;
import java.io.InputStreamReader;

@Component
public class CommandExecutor {

    
    public String executeCommand(String command) {
        StringBuilder output = new StringBuilder();

        try {
            System.out.println("Executing command: " + command);

            String[] shellCommand = getShellCommand(command);

            Process process = Runtime.getRuntime().exec(shellCommand);

            BufferedReader reader = new BufferedReader(
                new InputStreamReader(process.getInputStream())
            );

            String line;
            while ((line = reader.readLine()) != null) {
                output.append(line).append("\n");
            }

            BufferedReader errorReader = new BufferedReader(
                new InputStreamReader(process.getErrorStream())
            );

            while ((line = errorReader.readLine()) != null) {
                output.append("ERROR: ").append(line).append("\n");
            }

            int exitCode = process.waitFor();
            output.append("\nExit code: ").append(exitCode);

            reader.close();
            errorReader.close();

        } catch (Exception e) {
            output.append("Exception: ").append(e.getMessage());
            e.printStackTrace();
        }

        return output.toString();
    }

    
    private String[] getShellCommand(String command) {
        String os = System.getProperty("os.name").toLowerCase();

        if (os.contains("win")) {

            return new String[]{"cmd.exe", "/c", command};
        } else {

            return new String[]{"/bin/sh", "-c", command};
        }
    }
}
