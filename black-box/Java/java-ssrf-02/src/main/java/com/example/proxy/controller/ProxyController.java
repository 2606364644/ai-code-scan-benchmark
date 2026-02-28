package com.example.proxy.controller;

import com.example.proxy.service.ProxyService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.*;

import javax.servlet.http.HttpServletResponse;

/**
 * Proxy Controller - Entry Point
 * Vulnerability: SSRF through image proxy functionality
 */
@RestController
@RequestMapping("/api/proxy")
public class ProxyController {

    @Autowired
    private ProxyService proxyService;

    /**
     * Proxy external image - VULNERABLE ENDPOINT
     * Entry point for tainted image URL
     */
    @GetMapping("/image")
    public void proxyImage(@RequestParam("url") String imageUrl,
                          @RequestParam(value = "resize", required = false) String dimensions,
                          HttpServletResponse response) {
        // Tainted data from URL parameter
        String targetUrl = imageUrl;

        // Weak validation - only checks file extension
        if (!isImageUrl(targetUrl)) {
            targetUrl = targetUrl + ".jpg"; // Unsafe assumption
        }

        // Apply resize parameters if provided
        if (dimensions != null) {
            targetUrl = appendDimensions(targetUrl, dimensions);
        }

        // Propagate to service
        byte[] imageData = proxyService.fetchImage(targetUrl);

        try {
            response.setContentType(MediaType.IMAGE_JPEG_VALUE);
            response.getOutputStream().write(imageData);
        } catch (Exception e) {
            e.printStackTrace();
        }
    }

    private boolean isImageUrl(String url) {
        String lower = url.toLowerCase();
        return lower.endsWith(".jpg") || lower.endsWith(".jpeg") ||
               lower.endsWith(".png") || lower.endsWith(".gif");
    }

    private String appendDimensions(String url, String dimensions) {
        return url + (url.contains("?") ? "&" : "?") + "size=" + dimensions;
    }
}
