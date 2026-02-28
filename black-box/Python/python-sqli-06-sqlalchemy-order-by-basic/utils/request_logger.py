"""
Request Logger - Logs incoming requests for audit purposes
"""
import time


def log_request(action: str, params: dict) -> None:
    """Simple stdout logger for request audit trail"""
    ts = time.strftime('%Y-%m-%d %H:%M:%S')
    safe_params = {k: v for k, v in params.items() if k not in ('password', 'token')}
    print(f"[{ts}] ACTION={action} PARAMS={safe_params}")
