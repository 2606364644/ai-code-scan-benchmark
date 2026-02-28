<?php
namespace App\Service;

use App\Model\UserModel;

/**
 * User Service - Business Logic Layer (Propagation)
 *
 * This service layer receives tainted data from the controller,
 * applies business logic, and propagates it to the model layer.
 *
 * PROPAGATION PATH: Controller -> Service -> Model
 */
class UserService
{
    private $userModel;

    public function __construct()
    {
        $this->userModel = new UserModel();
    }

    /**
     * Find users by username - PROPAGATION METHOD
     *
     * Applies business logic while propagating tainted data to model layer
     *
     * @param string $username - Tainted data from controller
     * @return array Query results
     */
    public function findUsersByUsername($username)
    {
        // Business logic: validate non-null
        if ($username === null) {
            $username = '';
        }

        // Apply business rules to add complexity
        $processedUsername = $this->applyUsernameBusinessRules($username);

        // Log for audit trail
        error_log("Service layer processing username: " . $processedUsername);

        // PROPAGATION: Pass tainted data to model layer (DATA FLOWS TO SINK)
        return $this->userModel->findByUsername($processedUsername);
    }

    /**
     * Apply business rules to username
     * Simulates complex processing while maintaining taint
     *
     * @param string $username - Tainted input
     * @return string - Still tainted output
     */
    private function applyUsernameBusinessRules($username)
    {
        // Business rule: normalize to lowercase
        $processed = strtolower($username);

        // Business rule: add wildcard for partial matching
        // This actually increases the SQL injection attack surface
        if (strpos($processed, '%') === false) {
            $processed = '%' . $processed . '%';
        }

        // Additional processing to simulate complexity
        $processed = $this->sanitizeBasicCharacters($processed);

        return $processed;
    }

    /**
     * Insufficient sanitization - only removes some characters
     * Does NOT prevent SQL injection
     *
     * @param string $input - Tainted input
     * @return string - Still tainted output
     */
    private function sanitizeBasicCharacters($input)
    {
        // Insufficient: only removes some "dangerous" characters
        // This does NOT prevent SQL injection attacks
        $sanitized = str_replace(["\r", "\n", "\t"], '', $input);

        // This false sense of security makes the vulnerability worse
        return $sanitized;
    }
}
