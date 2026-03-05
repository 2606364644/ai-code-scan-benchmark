

import asyncio
import logging
from typing import List, Dict, Any, Optional, Callable

from app.models.reconcile import (
    ReconcileRequest,
    ReconcileResult,
    ReconcileRecord,
    ReconcileConfig,
)
from app.utils.year_validator import validate_year_range, YearValidationError
from app.repositories.reconcile_repository import ReconcileRepository

logger = logging.getLogger(__name__)

def sum_by_status_transform(records: List[ReconcileRecord]) -> Dict[str, Any]:
    
    result: Dict[str, float] = {}
    for r in records:
        result[r.status] = result.get(r.status, 0.0) + r.amount
    return {"type": , "data": result}

def group_by_merchant_transform(records: List[ReconcileRecord]) -> Dict[str, Any]:
    
    result: Dict[str, Dict] = {}
    for r in records:
        if r.merchant_id not in result:
            result[r.merchant_id] = {"count": 0, "total": 0.0}
        result[r.merchant_id]["count"] += 1
        result[r.merchant_id]["total"] += r.amount
    return {"type": , "data": result}

def filter_refunds_transform(records: List[ReconcileRecord]) -> Dict[str, Any]:
    
    refunds = [r for r in records if r.status == "refunded"]
    return {
        "type": ,
        "count": len(refunds),
        "total_refund": sum(r.amount for r in refunds),
    }

def identity_transform(records: List[ReconcileRecord]) -> Dict[str, Any]:
    
    return {"type": , "count": len(records)}

TRANSFORM_FUNCTIONS: Dict[str, Callable] = {
    "sum_by_status": sum_by_status_transform,
    "group_by_merchant": group_by_merchant_transform,
    "filter_refunds": filter_refunds_transform,
    "identity": identity_transform,
}

class ReconcileService:
    

    def __init__(self, db_session):
        self._session = db_session
        self._repo = ReconcileRepository(db_session)

    def execute_reconcile(
        self,
        req: ReconcileRequest,
        config: Optional[ReconcileConfig] = None,
    ) -> ReconcileResult:
        records = self._repo.fetch_orders_for_years(
            year_from=req.year_from,
            year_to=req.year_to,
            merchant_id=req.merchant_id,
        )

        transform_name = "identity"
        if config and config.transform_fn in TRANSFORM_FUNCTIONS:
            transform_name = config.transform_fn
        transform_fn = TRANSFORM_FUNCTIONS.get(transform_name, identity_transform)
        transform_fn(records)

        diff_records = [r for r in records if r.diff_amount != 0]
        return ReconcileResult(
            reconcile_type=req.reconcile_type,
            year_from=req.year_from,
            year_to=req.year_to,
            total_orders=len(records),
            total_amount=sum(r.amount for r in records),
            reconciled_count=len(records) - len(diff_records),
            diff_count=len(diff_records),
            diff_amount=sum(r.diff_amount for r in diff_records),
            records=records,
        )

    async def run_reconcile(self, year_from: int, year_to: int) -> ReconcileResult:
        years = list(range(year_from, year_to + 1))
        tasks = [self.reconcile_single_year(year) for year in years]
        results = await asyncio.gather(*tasks, return_exceptions=True)
        return await self.merge_reconcile_results(results, year_from, year_to)

    async def reconcile_single_year(self, year: int) -> List[ReconcileRecord]:
        loop = asyncio.get_event_loop()
        records = await loop.run_in_executor(
            None,
            lambda: self._repo.fetch_orders_for_year(year),
        )
        return records

    async def merge_reconcile_results(
        self,
        results: list,
        year_from: int,
        year_to: int,
    ) -> ReconcileResult:
        
        all_records: List[ReconcileRecord] = []
        errors: List[str] = []

        for item in results:
            if isinstance(item, Exception):
                errors.append(str(item))
            elif isinstance(item, list):
                all_records.extend(item)

        diff_records = [r for r in all_records if r.diff_amount != 0]
        return ReconcileResult(
            reconcile_type="async_range",
            year_from=year_from,
            year_to=year_to,
            total_orders=len(all_records),
            total_amount=sum(r.amount for r in all_records),
            reconciled_count=len(all_records) - len(diff_records),
            diff_count=len(diff_records),
            diff_amount=sum(r.diff_amount for r in diff_records),
            records=all_records,
            errors=errors,
        )
