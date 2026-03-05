package com.example.user.controller;

import com.example.user.model.User;
import com.example.user.service.UserService;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.web.bind.annotation.*;

import java.util.List;

@RestController
@RequestMapping("/api/users")
public class UserController {

    @Autowired
    private UserService userService;

    
    @GetMapping("/search")
    public List<User> searchUsers(@RequestParam("username") String username) {

        String searchTerm = username;

        if (searchTerm != null && searchTerm.length() > 0) {

            searchTerm = searchTerm.trim();
        }

        return userService.findUsersByUsername(searchTerm);
    }
}
