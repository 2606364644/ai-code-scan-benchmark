package com.example.files.model;

/**
 * File Info Model
 */
public class FileInfo {
    private String filename;
    private String path;
    private long size;
    private String contentType;

    public FileInfo() {}

    public FileInfo(String filename, String path, long size) {
        this.filename = filename;
        this.path = path;
        this.size = size;
    }

    public FileInfo(String filename, String path, long size, String contentType) {
        this.filename = filename;
        this.path = path;
        this.size = size;
        this.contentType = contentType;
    }

    public String getFilename() {
        return filename;
    }

    public void setFilename(String filename) {
        this.filename = filename;
    }

    public String getPath() {
        return path;
    }

    public void setPath(String path) {
        this.path = path;
    }

    public long getSize() {
        return size;
    }

    public void setSize(long size) {
        this.size = size;
    }

    public String getContentType() {
        return contentType;
    }

    public void setContentType(String contentType) {
        this.contentType = contentType;
    }
}
