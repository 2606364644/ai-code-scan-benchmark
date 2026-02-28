package com.example.sqli.model;

/**
 * User Model
 */
public class User {
    private Long id;
    private String username;
    private String email;
    private String department;
    private String role;

    public User() {}

    public User(Long id, String username, String email, String department, String role) {
        this.id = id;
        this.username = username;
        this.email = email;
        this.department = department;
        this.role = role;
    }

    // Getters and Setters
    public Long getId() {
        return id;
    }

    public void setId(Long id) {
        this.id = id;
    }

    public String getUsername() {
        return username;
    }

    public void setUsername(String username) {
        this.username = username;
    }

    public String getEmail() {
        return email;
    }

    public void setEmail(String email) {
        this.email = email;
    }

    public String getDepartment() {
        return department;
    }

    public void setDepartment(String department) {
        this.department = department;
    }

    public String getRole() {
        return role;
    }

    public void setRole(String role) {
        this.role = role;
    }
}
