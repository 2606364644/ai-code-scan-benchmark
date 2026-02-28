"""
User Controller - Handles HTTP requests and coordinates business logic
"""
from services.user import UserService
from utils.validator import InputValidator

class UserController:
    def __init__(self):
        self.user_service = UserService()
        self.validator = InputValidator()

    def search_users(self, username, department):
        """
        Propagation: Passes user input to service layer
        Applies minimal validation that doesn't prevent SQL injection
        """
        # Weak validation - only checks if not empty
        if not username and not department:
            return {"error": "At least one search parameter required"}

        # Sanitize basic characters but miss SQL injection patterns
        sanitized_username = self.validator.sanitize_basic(username)
        sanitized_department = self.validator.sanitize_basic(department)

        # Pass to service layer
        users = self.user_service.find_users_by_criteria(
            sanitized_username,
            sanitized_department
        )

        return {
            "success": True,
            "count": len(users),
            "users": users
        }
