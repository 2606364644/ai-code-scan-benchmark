

import os
import logging
from typing import Optional, Dict, Callable, Tuple

from app.utils.shell_executor import run_command, ExecutionError
from app.utils.path_sanitizer import assert_within_workdir
from app.utils.file_validator import validate_upload_file

logger = logging.getLogger(__name__)

LIBREOFFICE_BIN = os.environ.get("LIBREOFFICE_BIN", "/usr/bin/soffice")
WKHTMLTOPDF_BIN = os.environ.get("WKHTMLTOPDF_BIN", "/usr/bin/wkhtmltopdf")
WORK_DIR = os.environ.get("CONVERSION_WORK_DIR", "/tmp/conversions")

ALLOWED_POST_PROCESSORS = {"compress", "watermark", "encrypt", "merge"}

def convert_docx_to_pdf(input_path: str, output_dir: str) -> str:
    
    assert_within_workdir(input_path, WORK_DIR)
    rc, _, stderr = run_command(
        executable=LIBREOFFICE_BIN,
        args=["--headless", "--convert-to", "pdf", "--outdir", output_dir, input_path],
        cwd=output_dir,
        timeout=180,
    )
    if rc != 0:
        raise ExecutionError(f"docx->pdf 失败: {stderr[:300]}", rc, stderr)
    base = os.path.splitext(os.path.basename(input_path))[0]
    return os.path.join(output_dir, f"{base}.pdf")

def convert_xlsx_to_pdf(input_path: str, output_dir: str) -> str:
    
    assert_within_workdir(input_path, WORK_DIR)
    rc, _, stderr = run_command(
        executable=LIBREOFFICE_BIN,
        args=["--headless", "--convert-to", "pdf", "--outdir", output_dir, input_path],
        cwd=output_dir,
        timeout=180,
    )
    if rc != 0:
        raise ExecutionError(f"xlsx->pdf 失败: {stderr[:300]}", rc, stderr)
    base = os.path.splitext(os.path.basename(input_path))[0]
    return os.path.join(output_dir, f"{base}.pdf")

def convert_pptx_to_pdf(input_path: str, output_dir: str) -> str:
    
    assert_within_workdir(input_path, WORK_DIR)
    rc, _, stderr = run_command(
        executable=LIBREOFFICE_BIN,
        args=["--headless", "--convert-to", "pdf", "--outdir", output_dir, input_path],
        cwd=output_dir,
        timeout=240,
    )
    if rc != 0:
        raise ExecutionError(f"pptx->pdf 失败: {stderr[:300]}", rc, stderr)
    base = os.path.splitext(os.path.basename(input_path))[0]
    return os.path.join(output_dir, f"{base}.pdf")

def convert_html_to_pdf(input_path: str, output_dir: str) -> str:
    
    assert_within_workdir(input_path, WORK_DIR)
    base = os.path.splitext(os.path.basename(input_path))[0]
    output_path = os.path.join(output_dir, f"{base}.pdf")
    rc, _, stderr = run_command(
        executable=WKHTMLTOPDF_BIN,
        args=["--quiet", "--page-size", "A4", input_path, output_path],
        cwd=output_dir,
        timeout=120,
    )
    if rc != 0:
        raise ExecutionError(f"html->pdf 失败: {stderr[:300]}", rc, stderr)
    return output_path

def convert_odt_to_pdf(input_path: str, output_dir: str) -> str:
    
    assert_within_workdir(input_path, WORK_DIR)
    rc, _, stderr = run_command(
        executable=LIBREOFFICE_BIN,
        args=["--headless", "--convert-to", "pdf", "--outdir", output_dir, input_path],
        cwd=output_dir,
        timeout=180,
    )
    if rc != 0:
        raise ExecutionError(f"odt->pdf 失败: {stderr[:300]}", rc, stderr)
    base = os.path.splitext(os.path.basename(input_path))[0]
    return os.path.join(output_dir, f"{base}.pdf")

CONVERTERS: Dict[Tuple[str, str], Callable] = {
    ("docx", "pdf"): convert_docx_to_pdf,
    ("xlsx", "pdf"): convert_xlsx_to_pdf,
    ("pptx", "pdf"): convert_pptx_to_pdf,
    ("html", "pdf"): convert_html_to_pdf,
    ("odt",  "pdf"): convert_odt_to_pdf,
}

class ConversionService:
    

    def convert(
        self,
        input_path: str,
        output_dir: str,
        original_filename: str,
        target_format: str = "pdf",
        post_process_type: Optional[str] = None,
        post_process_options: Optional[dict] = None,
    ) -> str:
        os.makedirs(output_dir, exist_ok=True)

        source_format = validate_upload_file(input_path, original_filename)

        if target_format != "pdf":
            raise ValueError(f"不支持的目标格式: {target_format!r}，当前仅支持 pdf")

        conversion_key = (source_format, target_format)
        converter = CONVERTERS.get(conversion_key)
        if not converter:
            raise ValueError(f"不支持的转换格式: {source_format} -> {target_format}")

        output_path = converter(input_path, output_dir)
        logger.info("转换完成: %s -> %s", input_path, output_path)

        if post_process_type is not None:
            if post_process_type not in ALLOWED_POST_PROCESSORS:
                raise ValueError(f"不支持的后处理类型: {post_process_type}")
            try:
                import app.utils.pdf_processors as processors_module
                processor_fn = getattr(processors_module, f"process_{post_process_type}", None)
                if processor_fn is None:
                    raise ValueError(f"后处理函数未实现: process_{post_process_type}")
                output_path = processor_fn(output_path, post_process_options or {})
            except ImportError:
                logger.warning("pdf_processors 模块未找到，跳过后处理")

        return output_path
