"""
User Service - Business logic layer
Processes data and interacts with models
"""
from models.user_model import UserModel
from utils.logger import ApplicationLogger

class UserService:
    def __init__(self):
        self.user_model = UserModel()
        self.logger = ApplicationLogger()

    def find_users_by_criteria(self, username, department):
        """
        Propagation: Further processes and passes data to model layer
        Applies business logic but maintains the vulnerability
        """
        self.logger.log_search(f"Searching users: username={username}, dept={department}")

        # Add wildcard for partial matching
        search_username = f"%{username}%" if username else None
        search_department = f"%{department}%" if department else None

        # Call model layer with potentially malicious input
        users = self.user_model.search_users(search_username, search_department)

        # Post-process results
        processed_users = []
        for user in users:
            processed_users.append(self._format_user_data(user))

        return processed_users

    def _format_user_data(self, user):
        """
        Helper method to format user data
        """
        if not user:
            return None

        return {
            "id": user.get('id'),
            "username": user.get('username'),
            "email": user.get('email'),
            "department": user.get('department'),
            "role": user.get('role')
        }
