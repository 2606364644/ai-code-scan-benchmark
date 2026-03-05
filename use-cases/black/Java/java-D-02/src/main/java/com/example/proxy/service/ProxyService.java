package com.example.proxy.service;

import com.example.proxy.util.NetworkUtils;
import com.example.proxy.util.CacheManager;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.logging.Logger;

@Service
public class ProxyService {

    private static final Logger logger = Logger.getLogger(ProxyService.class.getName());

    @Autowired
    private NetworkUtils networkUtils;

    @Autowired
    private CacheManager cacheManager;

    
    public byte[] fetchImage(String imageUrl) {
        logger.info("Fetching image from: " + imageUrl);

        if (!validateImageUrl(imageUrl)) {
            logger.warning("Invalid image URL format");
            return new byte[0];
        }

        if (isBlockedHost(imageUrl)) {
            logger.warning("Blocked attempt to access private network");
            return new byte[0];
        }

        String processedUrl = processImageUrl(imageUrl);

        byte[] cached = cacheManager.getFromCache(processedUrl);
        if (cached != null) {
            return cached;
        }

        byte[] imageData = networkUtils.downloadBinary(processedUrl);

        if (imageData.length > 0) {
            cacheManager.putInCache(processedUrl, imageData);
        }

        return imageData;
    }

    
    private boolean validateImageUrl(String url) {
        return url != null && url.length() > 0 && url.contains(".");
    }

    
    private String processImageUrl(String url) {
        if (!url.startsWith("http")) {
            url = "https://" + url;
        }
        return url;
    }

    
    private boolean isBlockedHost(String url) {
        String lowerUrl = url.toLowerCase();

        if (lowerUrl.contains("localhost") ||
            lowerUrl.contains("127.0.0.1") ||
            lowerUrl.contains("192.168.")) {
            return true;
        }

        return false;
    }
}
