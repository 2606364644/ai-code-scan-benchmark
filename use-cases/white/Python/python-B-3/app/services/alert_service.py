

import logging
from typing import Dict, Any, Callable, Awaitable

logger = logging.getLogger(__name__)

ALERT_FAILURE_THRESHOLD = 3

async def send_email_alert(monitor_task, result: Dict[str, Any]) -> None:
    
    logger.warning(
        "[EMAIL ALERT] 监控任务告警: task_id=%s, host=%s, 连续失败=%d, 目标=%s",
        monitor_task.task_id,
        monitor_task.host,
        monitor_task.consecutive_failures,
        monitor_task.alert_target,
    )

async def send_webhook_alert(monitor_task, result: Dict[str, Any]) -> None:
    
    logger.warning(
        "[WEBHOOK ALERT] 监控任务告警: task_id=%s, host=%s, 目标=%s",
        monitor_task.task_id,
        monitor_task.host,
        monitor_task.alert_target,
    )

async def send_sms_alert(monitor_task, result: Dict[str, Any]) -> None:
    
    logger.warning(
        "[SMS ALERT] 监控任务告警: task_id=%s, host=%s, 目标=%s",
        monitor_task.task_id,
        monitor_task.host,
        monitor_task.alert_target,
    )

async def send_dingtalk_alert(monitor_task, result: Dict[str, Any]) -> None:
    
    logger.warning(
        "[DINGTALK ALERT] 监控任务告警: task_id=%s, host=%s, 目标=%s",
        monitor_task.task_id,
        monitor_task.host,
        monitor_task.alert_target,
    )

ALERT_CHANNELS: Dict[str, Callable] = {
    "email": send_email_alert,
    "webhook": send_webhook_alert,
    "sms": send_sms_alert,
    "dingtalk": send_dingtalk_alert,
}

class AlertService:
    

    async def maybe_alert(self, monitor_task, result: Dict[str, Any]) -> None:
        if monitor_task.consecutive_failures < ALERT_FAILURE_THRESHOLD:
            return

        channel = monitor_task.alert_channel
        channel_fn = ALERT_CHANNELS.get(channel, send_email_alert)

        logger.info(
            "触发告警: task_id=%s, host=%s, channel=%s, 连续失败=%d",
            monitor_task.task_id,
            monitor_task.host,
            channel,
            monitor_task.consecutive_failures,
        )

        try:
            await channel_fn(monitor_task, result)
        except Exception as exc:
            logger.error(
                "告警发送失败: task_id=%s, channel=%s, error=%s",
                monitor_task.task_id,
                channel,
                str(exc),
            )

    async def send_immediate_alert(
        self,
        monitor_task,
        result: Dict[str, Any],
        channel: str,
    ) -> None:
        

        channel_fn = ALERT_CHANNELS.get(channel)
        if not channel_fn:
            logger.warning("不支持的告警渠道（立即发送）: %r", channel)
            return
        await channel_fn(monitor_task, result)
