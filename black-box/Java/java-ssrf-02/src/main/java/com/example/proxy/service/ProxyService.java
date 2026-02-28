package com.example.proxy.service;

import com.example.proxy.util.NetworkUtils;
import com.example.proxy.util.CacheManager;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.logging.Logger;

/**
 * Proxy Service - Propagation Layer
 * Propagates tainted URLs through various processing methods
 */
@Service
public class ProxyService {

    private static final Logger logger = Logger.getLogger(ProxyService.class.getName());

    @Autowired
    private NetworkUtils networkUtils;

    @Autowired
    private CacheManager cacheManager;

    /**
     * Fetch image - PROPAGATION METHOD
     * HAS PROTECTION: Blacklist for localhost/private IPs
     * BYPASS: DNS rebinding, alternative IP formats (0x7f000001, 127.1), IPv6, redirect chains
     */
    public byte[] fetchImage(String imageUrl) {
        logger.info("Fetching image from: " + imageUrl);

        // Business logic: validate image URL format (weak)
        if (!validateImageUrl(imageUrl)) {
            logger.warning("Invalid image URL format");
            return new byte[0];
        }

        // PROTECTION: Block common private IP addresses (incomplete)
        if (isBlockedHost(imageUrl)) {
            logger.warning("Blocked attempt to access private network");
            return new byte[0];
        }

        // Process URL with business rules
        String processedUrl = processImageUrl(imageUrl);

        // Check cache first
        byte[] cached = cacheManager.getFromCache(processedUrl);
        if (cached != null) {
            return cached;
        }

        // Fetch from network (SINK)
        byte[] imageData = networkUtils.downloadBinary(processedUrl);

        // Cache the result
        if (imageData.length > 0) {
            cacheManager.putInCache(processedUrl, imageData);
        }

        return imageData;
    }

    /**
     * Weak image URL validation
     */
    private boolean validateImageUrl(String url) {
        return url != null && url.length() > 0 && url.contains(".");
    }

    /**
     * Process image URL
     */
    private String processImageUrl(String url) {
        if (!url.startsWith("http")) {
            url = "https://" + url;
        }
        return url;
    }

    /**
     * Check if host is blocked - INCOMPLETE PROTECTION
     * Only blocks some common private IP patterns, can be bypassed
     */
    private boolean isBlockedHost(String url) {
        String lowerUrl = url.toLowerCase();

        // VULNERABILITY: Incomplete blacklist
        // Bypasses: 127.1, 0x7f000001, [::1], DNS rebinding
        if (lowerUrl.contains("localhost") ||
            lowerUrl.contains("127.0.0.1") ||
            lowerUrl.contains("192.168.")) {
            return true;
        }

        return false;
    }
}
