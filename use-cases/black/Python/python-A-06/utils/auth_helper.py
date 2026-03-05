VALID_TOKENS = {'demo-token', 'test-token', 'admin-token'}

def verify_token(token: str) -> bool:
    
    if not token:
        return False
    return token in VALID_TOKENS
