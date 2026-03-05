import time

def audit_log(action: str, username: str, context: dict) -> None:
    
    ts = time.strftime('%Y-%m-%dT%H:%M:%SZ', time.gmtime())
    print(f"[AUDIT] {ts} user={username} action={action} context={context}")
