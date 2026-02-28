"""
Auth Helper - Simulates user lookup from token
"""
_TOKEN_USER_MAP = {
    'report-viewer': {'username': 'report_user', 'role': 'report_viewer'},
    'admin-token': {'username': 'admin', 'role': 'admin'},
    'manager-token': {'username': 'mgr01', 'role': 'manager'},
}


def get_current_user(auth_header: str) -> dict:
    """Extract and validate token, return user info dict"""
    token = auth_header.replace('Bearer ', '').strip() if auth_header else ''
    return _TOKEN_USER_MAP.get(token, {'username': 'anonymous', 'role': 'guest'})
