

import re
import logging
from typing import Optional

from app.models.diagnosis_result import (
    DiagnosisResult,
    PingStats,
    TracerouteHop,
    DigRecord,
)

logger = logging.getLogger(__name__)

ALLOWED_TOOLS = {"ping", "traceroute", "dig", "curl_check", "port_check"}

_PING_STAT_RE = re.compile(
    r'(\d+) packets transmitted,\s*(\d+) (?:packets )?received'
    r'(?:,\s*([\d.]+)% packet loss)?'
)

_PING_RTT_RE = re.compile(
    r'rtt min/avg/max(?:/mdev)? = ([\d.]+)/([\d.]+)/([\d.]+)'
)

_TRACEROUTE_HOP_RE = re.compile(
    r'^\s*(\d+)\s+(?:\*|([\d.a-fA-F:]+)\s+([\d.]+)\s+ms)'
)

_DIG_RECORD_RE = re.compile(
    r'^(\S+)\s+(\d+)\s+IN\s+(\S+)\s+(\S+)'
)

def parse_ping_output(raw: str) -> Optional[PingStats]:
    
    stats = PingStats()
    m = _PING_STAT_RE.search(raw)
    if m:
        stats.packets_transmitted = int(m.group(1))
        stats.packets_received = int(m.group(2))
        if m.group(3):
            stats.packet_loss_percent = float(m.group(3))

    m_rtt = _PING_RTT_RE.search(raw)
    if m_rtt:
        stats.rtt_min_ms = float(m_rtt.group(1))
        stats.rtt_avg_ms = float(m_rtt.group(2))
        stats.rtt_max_ms = float(m_rtt.group(3))

    return stats

def parse_traceroute_output(raw: str) -> list:
    
    hops = []
    for line in raw.splitlines():
        m = _TRACEROUTE_HOP_RE.match(line)
        if not m:
            continue
        hop_num = int(m.group(1))
        if m.group(2) is None:
            hops.append(TracerouteHop(hop_number=hop_num, ip_address=None, rtt_ms=None, timed_out=True))
        else:
            hops.append(TracerouteHop(
                hop_number=hop_num,
                ip_address=m.group(2),
                rtt_ms=float(m.group(3)),
                timed_out=False,
            ))
    return hops

def parse_dig_output(raw: str) -> list:
    
    records = []
    in_answer = False
    for line in raw.splitlines():
        if ";; ANSWER SECTION:" in line:
            in_answer = True
            continue
        if in_answer:
            if line.startswith(";;") or not line.strip():
                in_answer = False
                continue
            m = _DIG_RECORD_RE.match(line)
            if m:
                records.append(DigRecord(
                    name=m.group(1),
                    ttl=int(m.group(2)),
                    record_type=m.group(3),
                    value=m.group(4),
                ))
    return records

def parse_curl_check_output(raw: str) -> Optional[PingStats]:
    
    return None

def parse_port_check_output(raw: str) -> Optional[PingStats]:
    
    return None

def parse_output(result: DiagnosisResult) -> None:
    tool_name = result.tool

    if tool_name not in ALLOWED_TOOLS:
        logger.warning("不支持的工具解析: %r，跳过结构化解析", tool_name)
        return

    import app.utils.result_parser as parser_module

    fn_name = f"parse_{tool_name}_output"
    parser_fn = getattr(parser_module, fn_name, None)

    if parser_fn is None or not callable(parser_fn):
        logger.debug("工具 %r 没有对应的解析器", tool_name)
        return

    try:
        parsed = parser_fn(result.raw_output)
        if tool_name == "ping" and isinstance(parsed, PingStats):
            result.ping_stats = parsed
        elif tool_name == "traceroute" and isinstance(parsed, list):
            result.traceroute_hops = parsed
        elif tool_name == "dig" and isinstance(parsed, list):
            result.dig_records = parsed
    except Exception as exc:
        logger.warning("解析 %r 输出失败: %s", tool_name, str(exc))
