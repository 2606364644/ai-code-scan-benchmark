package com.example.proxy.controller;

import com.example.proxy.service.ProxyService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.http.MediaType;
import org.springframework.web.bind.annotation.*;

import javax.servlet.http.HttpServletResponse;

@RestController
@RequestMapping("/api/proxy")
public class ProxyController {

    @Autowired
    private ProxyService proxyService;

    
    @GetMapping("/image")
    public void proxyImage(@RequestParam("url") String imageUrl,
                          @RequestParam(value = "resize", required = false) String dimensions,
                          HttpServletResponse response) {

        String targetUrl = imageUrl;

        if (!isImageUrl(targetUrl)) {
            targetUrl = targetUrl + ".jpg";
        }

        if (dimensions != null) {
            targetUrl = appendDimensions(targetUrl, dimensions);
        }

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
