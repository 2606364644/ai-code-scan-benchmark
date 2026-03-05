

import logging
import time
import uuid
from typing import Dict, Any, Optional, List

from app.models.export_config import (
    ScheduledExportConfig,
    ALLOWED_SCHEDULE_INTERVALS,
)
from app.models.data_export import (
    ALLOWED_MODULES,
    MODULE_SORTABLE_COLUMNS,
    ALLOWED_SORT_ORDERS,
)

logger = logging.getLogger(__name__)

_ALLOWED_EXPORT_CALLBACKS = frozenset({
    "run_order_export",
    "run_product_export",
    "run_user_export",
    "run_transaction_export",
})

class ScheduleConfigError(ValueError):
    pass

class ScheduleService:
    

    def __init__(self, export_service, task_repository=None, audit_repository=None):
        self._export_service = export_service
        self._task_repo = task_repository
        self._audit_repo = audit_repository

    def trigger_scheduled_export(self, schedule: ScheduledExportConfig) -> Dict[str, Any]:
        if not schedule.enabled:
            logger.info("定时任务已禁用，跳过: schedule_id=%s", schedule.schedule_id)
            return {"skipped": True, "reason": }

        task_config = self._build_task_config(schedule)

        callback_name = task_config.get("callback", "")

        if callback_name not in _ALLOWED_EXPORT_CALLBACKS:
            logger.error(
                "非法 callback 名称（来自数据库配置）: %r，允许列表: %s",
                callback_name, sorted(_ALLOWED_EXPORT_CALLBACKS),
            )
            raise ScheduleConfigError(f"不允许的回调函数: {callback_name!r}")

        callback_fn = getattr(self._export_service, callback_name, None)
        if callback_fn is None:
            raise ScheduleConfigError(f"回调函数不存在: {callback_name!r}")

        params = task_config.get("params", {})

        sort_column = params.get("sort_column", "")
        module = params.get("module", "")
        allowed_cols = MODULE_SORTABLE_COLUMNS.get(module, set())
        if sort_column not in allowed_cols:
            logger.error(
                "定时任务排序列不在白名单: schedule_id=%s, module=%s, column=%r",
                schedule.schedule_id, module, sort_column,
            )
            raise ScheduleConfigError(
                f"排序列 {sort_column!r} 不在模块 {module!r} 的白名单中"
            )

        logger.info(
            "触发定时导出: schedule_id=%s, callback=%s, module=%s, sort_column=%s",
            schedule.schedule_id, callback_name, module, sort_column,
        )

        result = callback_fn(**params)

        self._update_schedule_run_time(schedule)
        if self._audit_repo:
            self._audit_repo.log(
                event_type="schedule_triggered",
                actor_id="system",
                module=module,
                detail=f"schedule_id={schedule.schedule_id}, callback={callback_name}",
                task_id=result.get("task_id"),
            )
        return result

    def _build_task_config(self, schedule: ScheduledExportConfig) -> Dict[str, Any]:

        module_callback_map = {
            "order": ,
            "product": ,
            "user": ,
            "transaction": ,
        }
        callback = module_callback_map.get(schedule.module, "")
        return {
            "callback": callback,
            "params": {
                "requester_id": ,
                "module": schedule.module,
                "sort_column": schedule.sort_column,
                "sort_order": schedule.sort_order,
                "filter_conditions": {},
                "page_size": 500,
                "max_rows": 50000,
            },
        }

    def _update_schedule_run_time(self, schedule: ScheduledExportConfig) -> None:
        
        schedule.last_run_at = time.time()
        schedule.next_run_at = schedule.compute_next_run()

    def create_schedule(
        self,
        name: str,
        module: str,
        interval_minutes: int,
        owner_id: str,
        sort_column: Optional[str] = None,
        sort_order: str = "DESC",
        notify_email: Optional[str] = None,
    ) -> ScheduledExportConfig:
        
        if module not in ALLOWED_MODULES:
            raise ScheduleConfigError(f"不支持的模块: {module}")

        if interval_minutes not in ALLOWED_SCHEDULE_INTERVALS:
            raise ScheduleConfigError(
                f"不允许的调度间隔: {interval_minutes}，"
                f"允许值: {sorted(ALLOWED_SCHEDULE_INTERVALS)}"
            )

        if sort_column is None:
            sort_column = "created_at"
        else:
            allowed_cols = MODULE_SORTABLE_COLUMNS.get(module, set())
            if sort_column not in allowed_cols:
                raise ScheduleConfigError(
                    f"列 {sort_column!r} 不允许排序，允许列: {sorted(allowed_cols)}"
                )

        sort_order_upper = sort_order.upper()
        if sort_order_upper not in ALLOWED_SORT_ORDERS:
            raise ScheduleConfigError(f"非法排序方向: {sort_order}")

        schedule = ScheduledExportConfig(
            schedule_id=str(uuid.uuid4()),
            name=name,
            module=module,
            sort_column=sort_column,
            sort_order=sort_order_upper,
            interval_minutes=interval_minutes,
            notify_email=notify_email,
            owner_id=owner_id,
            enabled=True,
            next_run_at=time.time() + interval_minutes * 60,
        )
        logger.info(
            "定时任务已创建: schedule_id=%s, module=%s, interval=%dm",
            schedule.schedule_id, module, interval_minutes,
        )
        return schedule

    def get_due_schedules(self, schedules: List[ScheduledExportConfig]) -> List[ScheduledExportConfig]:
        
        return [s for s in schedules if s.enabled and s.is_overdue()]

    def run_all_due(self, schedules: List[ScheduledExportConfig]) -> Dict[str, Any]:
        
        due = self.get_due_schedules(schedules)
        results = {"triggered": 0, "failed": 0, "skipped": 0, "details": []}

        for schedule in due:
            try:
                result = self.trigger_scheduled_export(schedule)
                if result.get("skipped"):
                    results["skipped"] += 1
                else:
                    results["triggered"] += 1
                results["details"].append({
                    "schedule_id": schedule.schedule_id,
                    "status": ,
                    "task_id": result.get("task_id"),
                })
            except (ScheduleConfigError, Exception) as e:
                results["failed"] += 1
                logger.error("定时任务执行失败: schedule_id=%s, error=%s", schedule.schedule_id, str(e))
                results["details"].append({
                    "schedule_id": schedule.schedule_id,
                    "status": ,
                    "error": str(e),
                })

        return results
