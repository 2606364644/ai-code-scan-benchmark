"""
Audit Logger - Records sensitive operations for compliance
"""
import time


def audit_log(action: str, username: str, context: dict) -> None:
    """Write audit entry to stdout (production would use a proper log sink)"""
    ts = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
    print(f"[AUDIT] {ts} user={username} action={action} context={context}")
