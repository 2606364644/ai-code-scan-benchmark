package com.example.ssrf.util;

import org.springframework.stereotype.Component;

import java.io.BufferedReader;
import java.io.InputStreamReader;
import java.io.OutputStream;
import java.net.HttpURLConnection;
import java.net.URL;
import java.nio.charset.StandardCharsets;


/**
 * HTTP Client Utility - SINK POINT
 * Contains SSRF vulnerabilities through unrestricted HTTP requests
 */
@Component
public class HttpClient {

    /**
     * Send POST request - SSRF SINK
     * Vulnerable: sends POST request to user-controlled URL
     */
    public String sendPostRequest(String urlString, String payload) {
        HttpURLConnection conn = null;
        try {
            // VULNERABLE: SSRF - sending data to user-provided URL
            URL url = new URL(urlString);
            conn = (HttpURLConnection) url.openConnection();
            conn.setRequestMethod("POST");
            conn.setRequestProperty("Content-Type", "application/json");
            conn.setDoOutput(true);
            conn.setConnectTimeout(10000);
            conn.setReadTimeout(10000);

            System.out.println("Sending POST to: " + urlString);

            // Send payload
            try (OutputStream os = conn.getOutputStream()) {
                byte[] input = payload.getBytes(StandardCharsets.UTF_8);
                os.write(input, 0, input.length);
            }

            // Read response
            int responseCode = conn.getResponseCode();
            StringBuilder response = new StringBuilder();

            try (BufferedReader br = new BufferedReader(
                    new InputStreamReader(conn.getInputStream(), StandardCharsets.UTF_8))) {
                String line;
                while ((line = br.readLine()) != null) {
                    response.append(line);
                }
            }

            return "Status: " + responseCode + ", Response: " + response.toString();

        } catch (Exception e) {
            return "Error: " + e.getMessage();
        } finally {
            if (conn != null) {
                conn.disconnect();
            }
        }
    }

}
