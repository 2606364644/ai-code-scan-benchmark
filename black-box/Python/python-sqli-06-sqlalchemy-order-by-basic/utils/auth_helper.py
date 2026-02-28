"""
Auth Helper - Simulates token-based authentication
"""
VALID_TOKENS = {'demo-token', 'test-token', 'admin-token'}


def verify_token(token: str) -> bool:
    """Verify bearer token. Returns True if valid."""
    if not token:
        return False
    return token in VALID_TOKENS
