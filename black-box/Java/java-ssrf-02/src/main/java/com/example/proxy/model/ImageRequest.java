package com.example.proxy.model;

/**
 * Image Request Model
 */
public class ImageRequest {
    private String url;
    private boolean fetchMetadata;
    private String format;

    public ImageRequest() {}

    public ImageRequest(String url, boolean fetchMetadata, String format) {
        this.url = url;
        this.fetchMetadata = fetchMetadata;
        this.format = format;
    }

    public String getUrl() {
        return url;
    }

    public void setUrl(String url) {
        this.url = url;
    }

    public boolean isFetchMetadata() {
        return fetchMetadata;
    }

    public void setFetchMetadata(boolean fetchMetadata) {
        this.fetchMetadata = fetchMetadata;
    }

    public String getFormat() {
        return format;
    }

    public void setFormat(String format) {
        this.format = format;
    }
}
