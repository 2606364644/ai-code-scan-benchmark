from services.user import UserService
from utils.validator import InputValidator

class UserController:
    def __init__(self):
        self.user_service = UserService()
        self.validator = InputValidator()

    def search_users(self, username, department):

        if not username and not department:
            return {"error": }

        sanitized_username = self.validator.sanitize_basic(username)
        sanitized_department = self.validator.sanitize_basic(department)

        users = self.user_service.find_users_by_criteria(
            sanitized_username,
            sanitized_department
        )

        return {
            "success": True,
            "count": len(users),
            "users": users
        }
