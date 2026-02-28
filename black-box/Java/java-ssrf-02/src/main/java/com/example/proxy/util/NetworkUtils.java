package com.example.proxy.util;

import org.springframework.stereotype.Component;

import java.net.HttpURLConnection;
import java.net.URL;

/**
 * Network Utilities - SINK POINT
 * Contains SSRF vulnerabilities through unrestricted network access
 */
@Component
public class NetworkUtils {

    /**
     * Download binary data - SSRF SINK
     * Vulnerable: downloads from user-controlled URL
     */
    public byte[] downloadBinary(String urlString) {
        HttpURLConnection conn = null;
        try {
            // VULNERABLE: SSRF - downloading from user-provided URL
            URL url = new URL(urlString);
            conn = (HttpURLConnection) url.openConnection();
            conn.setRequestMethod("GET");
            conn.setConnectTimeout(10000);
            conn.setReadTimeout(10000);
            conn.setInstanceFollowRedirects(true);

            System.out.println("Downloading binary from: " + urlString);

            int responseCode = conn.getResponseCode();
            if (responseCode >= 200 && responseCode < 300) {
                return conn.getInputStream().readAllBytes();
            } else {
                System.err.println("HTTP Error: " + responseCode);
                return new byte[0];
            }

        } catch (Exception e) {
            System.err.println("Download failed: " + e.getMessage());
            return new byte[0];
        } finally {
            if (conn != null) {
                conn.disconnect();
            }
        }
    }

}
