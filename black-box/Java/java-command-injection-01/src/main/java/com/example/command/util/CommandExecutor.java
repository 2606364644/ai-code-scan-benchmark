package com.example.command.util;

import org.springframework.stereotype.Component;

import java.io.BufferedReader;
import java.io.InputStreamReader;

/**
 * Command Executor Utility - SINK POINT
 * Contains command injection vulnerabilities through Runtime.exec()
 */
@Component
public class CommandExecutor {

    /**
     * Execute command - COMMAND INJECTION SINK
     * Vulnerable: executes shell command with user-controlled input
     */
    public String executeCommand(String command) {
        StringBuilder output = new StringBuilder();

        try {
            System.out.println("Executing command: " + command);

            // VULNERABLE: Command Injection via shell execution
            // Using /bin/sh -c or cmd /c to execute the command allows command injection
            String[] shellCommand = getShellCommand(command);

            Process process = Runtime.getRuntime().exec(shellCommand);

            // Read output
            BufferedReader reader = new BufferedReader(
                new InputStreamReader(process.getInputStream())
            );

            String line;
            while ((line = reader.readLine()) != null) {
                output.append(line).append("\n");
            }

            // Read error stream
            BufferedReader errorReader = new BufferedReader(
                new InputStreamReader(process.getErrorStream())
            );

            while ((line = errorReader.readLine()) != null) {
                output.append("ERROR: ").append(line).append("\n");
            }

            // Wait for completion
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

    /**
     * Get shell command array for OS
     * This method makes command injection possible by using shell interpreters
     */
    private String[] getShellCommand(String command) {
        String os = System.getProperty("os.name").toLowerCase();

        if (os.contains("win")) {
            // Windows: use cmd.exe to execute command
            // VULNERABLE: allows command chaining with & | && ||
            return new String[]{"cmd.exe", "/c", command};
        } else {
            // Unix/Linux: use /bin/sh to execute command
            // VULNERABLE: allows command chaining with ; & | && ||
            return new String[]{"/bin/sh", "-c", command};
        }
    }
}
