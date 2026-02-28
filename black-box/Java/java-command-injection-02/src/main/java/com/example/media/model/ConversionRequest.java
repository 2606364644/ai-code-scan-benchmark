package com.example.media.model;

/**
 * Conversion Request Model
 */
public class ConversionRequest {
    private String inputFile;
    private String outputFile;
    private String format;
    private String resolution;
    private String timestamp;

    public ConversionRequest() {}

    public ConversionRequest(String inputFile, String outputFile, String format, String resolution, String timestamp) {
        this.inputFile = inputFile;
        this.outputFile = outputFile;
        this.format = format;
        this.resolution = resolution;
        this.timestamp = timestamp;
    }

    public String getInputFile() {
        return inputFile;
    }

    public void setInputFile(String inputFile) {
        this.inputFile = inputFile;
    }

    public String getOutputFile() {
        return outputFile;
    }

    public void setOutputFile(String outputFile) {
        this.outputFile = outputFile;
    }

    public String getFormat() {
        return format;
    }

    public void setFormat(String format) {
        this.format = format;
    }

    public String getResolution() {
        return resolution;
    }

    public void setResolution(String resolution) {
        this.resolution = resolution;
    }

    public String getTimestamp() {
        return timestamp;
    }

    public void setTimestamp(String timestamp) {
        this.timestamp = timestamp;
    }
}
