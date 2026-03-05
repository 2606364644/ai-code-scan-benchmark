package com.example.user.service;

import com.example.user.model.User;
import com.example.user.repository.UserRepository;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.stereotype.Service;

import java.util.List;
import java.util.logging.Logger;

@Service
public class UserService {

    private static final Logger logger = Logger.getLogger(UserService.class.getName());

    @Autowired
    private UserRepository userRepository;

    
    public List<User> findUsersByUsername(String username) {
        logger.info("Searching users with username: " + username);

        if (username == null) {
            username = "";
        }

        String processedUsername = applyBusinessRules(username);

        return userRepository.findByUsername(processedUsername);
    }

    
    private String applyBusinessRules(String username) {

        String processed = username.toLowerCase();

        if (!processed.contains("%")) {
            processed = "%" + processed + "%";
        }

        return processed;
    }
}
