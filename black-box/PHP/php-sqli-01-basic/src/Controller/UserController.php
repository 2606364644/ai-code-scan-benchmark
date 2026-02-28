<?php
namespace App\Controller;

use App\Service\UserService;

/**
 * User Controller - Entry Point for HTTP Requests
 *
 * VULNERABILITY: SQL Injection
 * This controller receives user input from HTTP requests and passes it to the service layer.
 * The tainted data flows: HTTP Request -> Controller -> Service -> Model -> Database (SINK)
 */
class UserController
{
    private $userService;

    public function __construct()
    {
        $this->userService = new UserService();
    }

    /**
     * Search users by username - VULNERABLE ENDPOINT
     *
     * SOURCE: HTTP GET parameter 'username'
     * PROPAGATION: username -> service layer
     *
     * @param string $username - Tainted user input from HTTP request
     * @return array List of users
     */
    public function searchUsers($username)
    {
        // Simulate some controller-level processing
        $searchTerm = $username;

        // Insufficient validation - only checks for empty string
        if ($searchTerm === null) {
            $searchTerm = '';
        }

        // Trim whitespace (insufficient sanitization)
        $searchTerm = trim($searchTerm);

        // Additional business logic to add complexity
        if (strlen($searchTerm) > 0) {
            // Add logging
            error_log("Searching for username: " . $searchTerm);

            // Normalize case (still tainted)
            $searchTerm = strtolower($searchTerm);
        }

        // PROPAGATION: Pass tainted data to service layer
        return $this->userService->findUsersByUsername($searchTerm);
    }
}
