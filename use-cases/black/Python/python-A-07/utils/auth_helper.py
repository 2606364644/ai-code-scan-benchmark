_TOKEN_USER_MAP = {
    'report-viewer': {'username': , 'role': 'report_viewe    'admin-token': {'username': , 'role': 'admin'    'manager-token': {'username': , 'role': 'manage}

def get_current_user(auth_header: str) -> dict:
    
    token = auth_header.replace('Bearer ', '').strip() if auth_header else ''
    return _TOKEN_USER_MAP.get(token, {'username': , 'role': })
