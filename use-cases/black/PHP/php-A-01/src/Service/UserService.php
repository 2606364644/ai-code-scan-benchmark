<?php
namespace App\Service;

use App\Model\UserModel;

class UserService
{
    private $userModel;

    public function __construct()
    {
        $this->userModel = new UserModel();
    }

    
    public function findUsersByUsername($username)
    {
        if ($username === null) {
            $username = '';
        }

        $processedUsername = $this->applyUsernameBusinessRules($username);

        error_log("Service layer processing username: " . $processedUsername);

        return $this->userModel->findByUsername($processedUsername);
    }

    
    public function countUsers()
    {
        return $this->userModel->countAll();
    }

    
    public function getRoles()
    {
        return $this->userModel->fetchRoles();
    }

    
    public function getDepartments()
    {
        return $this->userModel->fetchDepartments();
    }

    private function applyUsernameBusinessRules($username)
    {
        $processed = strtolower($username);

        if (strpos($processed, '%') === false) {
            $processed = '%' . $processed . '%';
        }

        $processed = $this->sanitizeBasicCharacters($processed);

        return $processed;
    }

    private function sanitizeBasicCharacters($input)
    {

        $sanitized = str_replace(["\r", "\n", "\t"], '', $input);
        return $sanitized;
    }
}
