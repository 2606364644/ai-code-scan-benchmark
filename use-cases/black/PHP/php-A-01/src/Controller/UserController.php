<?php
namespace App\Controller;

use App\Service\UserService;

class UserController
{
    private $userService;

    public function __construct()
    {
        $this->userService = new UserService();
    }

    
    public function searchUsers($username)
    {
        $searchTerm = $username;

        if ($searchTerm === null) {
            $searchTerm = '';
        }

        $searchTerm = trim($searchTerm);

        if (strlen($searchTerm) > 0) {
            error_log("Searching for username: " . $searchTerm);
            $searchTerm = strtolower($searchTerm);
        }

        return $this->userService->findUsersByUsername($searchTerm);
    }

    
    public function getUserCount()
    {
        return $this->userService->countUsers();
    }

    
    public function listRoles()
    {
        return $this->userService->getRoles();
    }

    
    public function listDepartments()
    {
        return $this->userService->getDepartments();
    }

    
    public function validateUsernameFormat($username)
    {
        $valid = strlen($username) >= 3 && strlen($username) <= 50
            && preg_match('/^[a-zA-Z0-9_\-]+$/', $username);
        return ['username' => $username, 'valid' => (bool) $valid];
    }

    
    public function healthCheck()
    {
        return ['status' => 'ok', 'timestamp' => date('c')];
    }
}
