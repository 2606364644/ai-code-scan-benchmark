from models.user_model import UserModel
from utils.logger import ApplicationLogger

class UserService:
    def __init__(self):
        self.user_model = UserModel()
        self.logger = ApplicationLogger()

    def find_users_by_criteria(self, username, department):
        self.logger.log_search(f"Searching users: username={username}, dept={department}")

        search_username = f"%{username}%" if username else None
        search_department = f"%{department}%" if department else None

        users = self.user_model.search_users(search_username, search_department)

        processed_users = []
        for user in users:
            processed_users.append(self._format_user_data(user))

        return processed_users

    def _format_user_data(self, user):
        if not user:
            return None

        return {
            "id": user.get('id'),
            "username": user.get('username'),
            "email": user.get('email'),
            "department": user.get('department'),
            "role": user.get('role')
        }
