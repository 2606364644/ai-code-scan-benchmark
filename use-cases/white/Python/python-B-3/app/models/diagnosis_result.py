

import time
import uuid
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

@dataclass
class PingStats:
    
    packets_transmitted: int = 0
    packets_received: int = 0
    packet_loss_percent: float = 0.0
    rtt_min_ms: Optional[float] = None
    rtt_avg_ms: Optional[float] = None
    rtt_max_ms: Optional[float] = None

@dataclass
class TracerouteHop:
    
    hop_number: int
    ip_address: Optional[str]
    rtt_ms: Optional[float]
    timed_out: bool = False

@dataclass
class DigRecord:
    
    record_type: str
    name: str
    ttl: int
    value: str

@dataclass
class DiagnosisResult:
    result_id: str
    task_id: str
    monitor_task_id: Optional[str]
    host: str
    tool: str
    raw_output: str
    exit_code: int
    success: bool
    error_message: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    duration_ms: Optional[float] = None

    ping_stats: Optional[PingStats] = None
    traceroute_hops: Optional[List[TracerouteHop]] = None
    dig_records: Optional[List[DigRecord]] = None

    @staticmethod
    def create(
        task_id: str,
        host: str,
        tool: str,
        raw_output: str,
        exit_code: int,
        duration_ms: float,
        monitor_task_id: Optional[str] = None,
        error_message: Optional[str] = None,
    ) -> "DiagnosisResult":
        return DiagnosisResult(
            result_id=str(uuid.uuid4()),
            task_id=task_id,
            monitor_task_id=monitor_task_id,
            host=host,
            tool=tool,
            raw_output=raw_output,
            exit_code=exit_code,
            success=(exit_code == 0),
            error_message=error_message,
            duration_ms=duration_ms,
        )

    def to_dict(self) -> Dict[str, Any]:
        d: Dict[str, Any] = {
            "result_id": self.result_id,
            "task_id": self.task_id,
            "monitor_task_id": self.monitor_task_id,
            "host": self.host,
            "tool": self.tool,
            "exit_code": self.exit_code,
            "success": self.success,
            "error_message": self.error_message,
            "created_at": self.created_at,
            "duration_ms": self.duration_ms,
        }
        if self.ping_stats:
            d["ping_stats"] = {
                "packets_transmitted": self.ping_stats.packets_transmitted,
                "packets_received": self.ping_stats.packets_received,
                "packet_loss_percent": self.ping_stats.packet_loss_percent,
                "rtt_min_ms": self.ping_stats.rtt_min_ms,
                "rtt_avg_ms": self.ping_stats.rtt_avg_ms,
                "rtt_max_ms": self.ping_stats.rtt_max_ms,
            }
        if self.traceroute_hops:
            d["traceroute_hops"] = [
                {
                    "hop": h.hop_number,
                    "ip": h.ip_address,
                    "rtt_ms": h.rtt_ms,
                    "timed_out": h.timed_out,
                }
                for h in self.traceroute_hops
            ]
        if self.dig_records:
            d["dig_records"] = [
                {"type": r.record_type, "name": r.name, "ttl": r.ttl, "value": r.value}
                for r in self.dig_records
            ]
        return d
