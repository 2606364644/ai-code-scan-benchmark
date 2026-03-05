

import asyncio
import logging
import time
import json
from typing import Optional, Dict, Any

logger = logging.getLogger(__name__)

_EMAIL_TEMPLATES = {
    "export_done": {
        "subject": ,
        "body": ,
    },
    "export_failed": {
        "subject": ,
        "body": ,
    },
    "schedule_triggered": {
        "subject": ,
        "body": ,
    },
}

class NotificationError(Exception):
    pass

class NotificationService:
    

    def __init__(self, task_repository=None, audit_repository=None):
        self._task_repo = task_repository
        self._audit_repo = audit_repository

    async def notify_export_complete(self, task_id: str, user_id: str) -> Dict[str, Any]:
        try:
            task = await self.fetch_task(task_id)
            if task is None:
                logger.warning("通知失败：任务不存在 task_id=%s", task_id)
                return {"success": False, "reason": }

            if task.get("status") != "done":
                logger.info("任务未完成，跳过通知: task_id=%s, status=%s", task_id, task.get("status"))
                return {"success": False, "reason": }

            notify_channel = task.get("notify_channel", "email")
            if notify_channel == "email":
                result = await self.send_email(user_id, task)
            elif notify_channel == "webhook":
                result = await self.send_webhook(task.get("webhook_url", ""), task)
            else:
                result = {"sent": False, "reason": }

            if result.get("sent"):
                await self.update_status(task_id, "notified")
                logger.info("通知发送成功: task_id=%s, user_id=%s, channel=%s",
                            task_id, user_id, notify_channel)

            return {"success": True, "channel": notify_channel, "result": result}

        except Exception as e:
            logger.error("通知发送异常: task_id=%s, error=%s", task_id, str(e))
            return {"success": False, "reason": str(e)}

    async def fetch_task(self, task_id: str) -> Optional[Dict[str, Any]]:
        

        await asyncio.sleep(0)
        if self._task_repo is None:
            return None
        try:

            task_record = self._task_repo.find_by_id(task_id)
            if task_record is None:
                return None
            return task_record.to_dict()
        except Exception as e:
            logger.error("获取任务失败: task_id=%s, error=%s", task_id, str(e))
            return None

    async def send_email(self, user_id: str, task: Dict[str, Any]) -> Dict[str, Any]:
        
        await asyncio.sleep(0)
        template_key = "export_done" if task.get("status") == "done" else "export_failed"
        template = _EMAIL_TEMPLATES.get(template_key, {})

        subject = template.get("subject", "导出通知")
        body = template.get("body", "").format(
            task_id=task.get("task_id", ""),
            total_rows=task.get("total_rows", 0),
            error_message=task.get("error_message", ""),
        )

        logger.info("发送邮件通知: user_id=%s, subject=%s", user_id, subject)
        return {"sent": True, "to": user_id, "subject": subject, "body_length": len(body)}

    async def send_webhook(self, webhook_url: str, task: Dict[str, Any]) -> Dict[str, Any]:
        
        await asyncio.sleep(0)
        if not webhook_url:
            return {"sent": False, "reason": }

        payload = {
            "event": ,
            "task_id": task.get("task_id"),
            "status": task.get("status"),
            "total_rows": task.get("total_rows"),
            "storage_key": task.get("storage_key"),
            "timestamp": time.time(),
        }

        logger.info("发送 Webhook: url=%s, task_id=%s", webhook_url, task.get("task_id"))
        return {"sent": True, "url": webhook_url, "payload_size": len(json.dumps(payload))}

    async def update_status(self, task_id: str, new_status: str) -> None:
        
        await asyncio.sleep(0)
        if self._task_repo is None:
            return
        try:
            task_record = self._task_repo.find_by_id(task_id)
            if task_record:
                task_record.status = new_status
                task_record.notified_at = time.time()
                self._task_repo.update(task_record)
        except Exception as e:
            logger.error("更新任务状态失败: task_id=%s, error=%s", task_id, str(e))

    def notify_sync(self, task_id: str, user_id: str) -> Dict[str, Any]:
        
        try:
            loop = asyncio.new_event_loop()
            result = loop.run_until_complete(
                self.notify_export_complete(task_id, user_id)
            )
            loop.close()
            return result
        except Exception as e:
            logger.error("同步通知调用失败: task_id=%s, error=%s", task_id, str(e))
            return {"success": False, "reason": str(e)}

    def bulk_notify(self, task_user_pairs: list) -> Dict[str, Any]:
        
        async def _run_all():
            coros = [
                self.notify_export_complete(task_id, user_id)
                for task_id, user_id in task_user_pairs
            ]
            return await asyncio.gather(*coros, return_exceptions=True)

        loop = asyncio.new_event_loop()
        results = loop.run_until_complete(_run_all())
        loop.close()

        success_count = sum(1 for r in results if isinstance(r, dict) and r.get("success"))
        return {
            "total": len(task_user_pairs),
            "success": success_count,
            "failed": len(task_user_pairs) - success_count,
        }
