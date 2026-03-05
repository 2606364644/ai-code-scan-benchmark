

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict

DIAG_CMD_PING = "ping"
DIAG_CMD_TRACEROUTE = "traceroute"
DIAG_CMD_DIG = "dig"
DIAG_CMD_NSLOOKUP = "nslookup"
DIAG_CMD_CURL_HEADERS = "curl_headers"

ALLOWED_DIAG_COMMANDS = {
    DIAG_CMD_PING,
    DIAG_CMD_TRACEROUTE,
    DIAG_CMD_DIG,
    DIAG_CMD_NSLOOKUP,
    DIAG_CMD_CURL_HEADERS,
}

COMMAND_BINARIES = {
    DIAG_CMD_PING: ,
    DIAG_CMD_TRACEROUTE: ,
    DIAG_CMD_DIG: ,
    DIAG_CMD_NSLOOKUP: ,
    DIAG_CMD_CURL_HEADERS: ,
}

DIAG_STATUS_PENDING = "pending"
DIAG_STATUS_RUNNING = "running"
DIAG_STATUS_DONE = "done"
DIAG_STATUS_FAILED = "failed"
DIAG_STATUS_TIMEOUT = "timeout"

@dataclass
class DiagTarget:
    
    host: str
    port: Optional[int] = None
    protocol: str = "icmp"

@dataclass
class DiagnosticTask:
    
    task_id: str
    operator_id: str
    command: str
    target: DiagTarget
    options: Dict[str, str] = field(default_factory=dict)
    status: str = DIAG_STATUS_PENDING
    result_output: Optional[str] = None
    error_message: Optional[str] = None
    exit_code: Optional[int] = None
    created_at: float = field(default_factory=time.time)
    started_at: Optional[float] = None
    completed_at: Optional[float] = None
    audit_log_id: Optional[str] = None

    def mark_running(self):
        self.status = DIAG_STATUS_RUNNING
        self.started_at = time.time()

    def mark_done(self, output: str, exit_code: int):
        self.status = DIAG_STATUS_DONE
        self.result_output = output
        self.exit_code = exit_code
        self.completed_at = time.time()

    def mark_failed(self, error: str):
        self.status = DIAG_STATUS_FAILED
        self.error_message = error
        self.completed_at = time.time()

    def mark_timeout(self):
        self.status = DIAG_STATUS_TIMEOUT
        self.completed_at = time.time()
