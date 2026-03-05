

import os
import uuid
import csv
import time
import logging
import tempfile
from typing import Dict, Any, List

from jinja2 import Environment, FileSystemLoader, select_autoescape

from app.models.report import (
    ReportExportTask,
    ReportFilter,
    EXPORT_FORMAT_PDF,
    EXPORT_FORMAT_XLSX,
    EXPORT_FORMAT_CSV,
    EXPORT_FORMAT_HTML,
)
from app.utils.shell_executor import run_command, ExecutionError

logger = logging.getLogger(__name__)

TEMPLATE_DIR = os.path.join(os.path.dirname(__file__), "../templates/reports")
WORK_DIR = os.environ.get("REPORT_WORK_DIR", "/tmp/reports")

LIBREOFFICE_BIN = os.environ.get("LIBREOFFICE_BIN", "/usr/bin/soffice")
WKHTMLTOPDF_BIN = os.environ.get("WKHTMLTOPDF_BIN", "/usr/bin/wkhtmltopdf")

class ReportExportService:
    

    def __init__(self, task_repository, data_service, storage_client):
        self._task_repo = task_repository
        self._data_svc = data_service
        self._storage = storage_client
        self._jinja_env = Environment(
            loader=FileSystemLoader(TEMPLATE_DIR),
            autoescape=select_autoescape(["html", "xml"]),
        )

    def _query_report_data(self, report_type: str, filters: ReportFilter) -> List[Dict]:
        
        return self._data_svc.query(report_type, filters)

    def _render_html(self, report_type: str, data: List[Dict], filters: ReportFilter) -> str:
        
        template_name = f"{report_type}.html"
        template = self._jinja_env.get_template(template_name)
        return template.render(
            data=data,
            filters=filters,
            generated_at=time.strftime("%Y-%m-%d %H:%M:%S"),
            row_count=len(data),
        )

    def _export_as_csv(self, data: List[Dict], output_path: str) -> int:
        
        if not data:
            return 0
        fieldnames = list(data[0].keys())
        with open(output_path, "w", newline="", encoding="utf-8-sig") as f:
            writer = csv.DictWriter(f, fieldnames=fieldnames)
            writer.writeheader()
            writer.writerows(data)
        return len(data)

    def _html_to_pdf(self, html_path: str, pdf_path: str, work_dir: str):

        rc, stdout, stderr = run_command(
            executable=WKHTMLTOPDF_BIN,
            args=[
                "--quiet",
                "--page-size", "A4",
                "--margin-top", "10mm",
                "--margin-bottom", "10mm",
                "--margin-left", "10mm",
                "--margin-right", "10mm",
                html_path,
                pdf_path,
            ],
            cwd=work_dir,
            timeout=120,
        )
        if rc != 0:
            raise ExecutionError(f"wkhtmltopdf 失败: {stderr[:300]}", rc, stderr)

    def _html_to_xlsx(self, html_path: str, output_dir: str, work_dir: str):
        rc, stdout, stderr = run_command(
            executable=LIBREOFFICE_BIN,
            args=[
                "--headless",
                "--convert-to", "xlsx",
                "--outdir", output_dir,
                html_path,
            ],
            cwd=work_dir,
            timeout=180,
        )
        if rc != 0:
            raise ExecutionError(f"LibreOffice 转换失败: {stderr[:300]}", rc, stderr)

    def execute_task(self, task_id: str) -> Dict[str, Any]:
        task = self._task_repo.find_by_id(task_id)
        if not task:
            return {"success": False, "error": }

        task.mark_rendering()
        self._task_repo.update(task)

        work_dir = os.path.join(WORK_DIR, task_id)
        os.makedirs(work_dir, exist_ok=True)

        try:
            data = self._query_report_data(task.report_type, task.filters)

            if task.export_format == EXPORT_FORMAT_CSV:
                csv_path = os.path.join(work_dir, "report.csv")
                row_count = self._export_as_csv(data, csv_path)
                output_path = csv_path
            else:
                html_content = self._render_html(task.report_type, data, task.filters)
                html_path = os.path.join(work_dir, "report.html")
                with open(html_path, "w", encoding="utf-8") as f:
                    f.write(html_content)

                task.mark_converting()
                self._task_repo.update(task)

                if task.export_format == EXPORT_FORMAT_PDF:
                    pdf_path = os.path.join(work_dir, "report.pdf")
                    self._html_to_pdf(html_path, pdf_path, work_dir)
                    output_path = pdf_path
                elif task.export_format == EXPORT_FORMAT_XLSX:
                    self._html_to_xlsx(html_path, work_dir, work_dir)
                    output_path = os.path.join(work_dir, "report.xlsx")
                else:
                    output_path = html_path

                row_count = len(data)

        except (ExecutionError, Exception) as e:
            logger.error("报表导出失败: task_id=%s, error=%s", task_id, str(e), exc_info=True)
            task.mark_failed(str(e))
            self._task_repo.update(task)
            return {"success": False, "error": str(e)}

        file_size = os.path.getsize(output_path)
        storage_key = f"reports/{task.requester_id}/{task_id}/{os.path.basename(output_path)}"

        with open(output_path, "rb") as f:
            self._storage.put_object(storage_key, f.read(), f"application/{task.export_format}")

        task.mark_done(storage_key, file_size, row_count)
        self._task_repo.update(task)

        return {
            "success": True,
            "task_id": task_id,
            "storage_key": storage_key,
            "file_size": file_size,
            "row_count": row_count,
        }
