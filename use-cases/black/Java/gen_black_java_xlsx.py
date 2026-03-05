import openpyxl
from openpyxl.styles import Font, PatternFill, Alignment, Border, Side
from openpyxl.utils import get_column_letter

cases = [
    {
        "用例id": ,
        "语言": ,
        "漏洞类型": ,
        "漏洞描述": ,
        "漏洞文件": ,
        "漏洞行号": 20,
        "漏洞函数名": ,
        "漏洞函数上下文": ,
        "是否有防护": ,
        "防护类型": ,
        "防护详情": ,
        "Source点": ,
        "Sink点": ,
        "漏洞流说明": ,
    },
    {
        "用例id": ,
        "语言": ,
        "漏洞类型": ,
        "漏洞描述": ,
        "漏洞文件": ,
        "漏洞行号": 21,
        "漏洞函数名": ,
        "漏洞函数上下文": ,
        "是否有防护": ,
        "防护类型": ,
        "防护详情": ,
        "Source点": ,
        "Sink点": ,
        "漏洞流说明": ,
    },
    {
        "用例id": ,
        "语言": ,
        "漏洞类型": ,
        "漏洞描述": ,
        "漏洞文件": ,
        "漏洞行号": 17,
        "漏洞函数名": ,
        "漏洞函数上下文": ,
        "是否有防护": ,
        "防护类型": ,
        "防护详情": ,
        "Source点": ,
        "Sink点": ,
        "漏洞流说明": ,
    },
    {
        "用例id": ,
        "语言": ,
        "漏洞类型": ,
        "漏洞描述": ,
        "漏洞文件": ,
        "漏洞行号": 18,
        "漏洞函数名": ,
        "漏洞函数上下文": ,
        "是否有防护": ,
        "防护类型": ,
        "防护详情": ,
        "Source点": ,
        "Sink点": ,
        "漏洞流说明": ,
    },
    {
        "用例id": ,
        "语言": ,
        "漏洞类型": ,
        "漏洞描述": ,
        "漏洞文件": ,
        "漏洞行号": 29,
        "漏洞函数名": ,
        "漏洞函数上下文": ,
        "是否有防护": ,
        "防护类型": ,
        "防护详情": ,
        "Source点": ,
        "Sink点": ,
        "漏洞流说明": ,
    },
    {
        "用例id": ,
        "语言": ,
        "漏洞类型": ,
        "漏洞描述": ,
        "漏洞文件": ,
        "漏洞行号": 30,
        "漏洞函数名": ,
        "漏洞函数上下文": ,
        "是否有防护": ,
        "防护类型": ,
        "防护详情": ,
        "Source点": ,
        "Sink点": ,
        "漏洞流说明": ,
    },
    {
        "用例id": ,
        "语言": ,
        "漏洞类型": ,
        "漏洞描述": ,
        "漏洞文件": ,
        "漏洞行号": 20,
        "漏洞函数名": ,
        "漏洞函数上下文": ,
        "是否有防护": ,
        "防护类型": ,
        "防护详情": ,
        "Source点": ,
        "Sink点": ,
        "漏洞流说明": ,
    },
    {
        "用例id": ,
        "语言": ,
        "漏洞类型": ,
        "漏洞描述": ,
        "漏洞文件": ,
        "漏洞行号": 16,
        "漏洞函数名": ,
        "漏洞函数上下文": ,
        "是否有防护": ,
        "防护类型": ,
        "防护详情": ,
        "Source点": ,
        "Sink点": ,
        "漏洞流说明": ,
    },
]

wb = openpyxl.Workbook()
ws = wb.active
ws.title = "Java黑盒测试集"

headers = [
    "用例id", "语言", "漏洞类型", "漏洞描述",
    "漏洞文件", "漏洞行号", "漏洞函数名", "漏洞函数上下文",
    "是否有防护", "防护类型", "防护详情",
    "Source点", "Sink点", "漏洞流说明"
]

header_fill = PatternFill(start_color="1F4E79", end_color="1F4E79", fill_type="solid")
header_font = Font(name="Arial", bold=True, color="FFFFFF", size=11)
header_align = Alignment(horizontal="center", vertical="center", wrap_text=True)

thin_border = Border(
    left=Side(style="thin"),
    right=Side(style="thin"),
    top=Side(style="thin"),
    bottom=Side(style="thin"),
)

for col_idx, header in enumerate(headers, start=1):
    cell = ws.cell(row=1, column=col_idx, value=header)
    cell.font = header_font
    cell.fill = header_fill
    cell.alignment = header_align
    cell.border = thin_border

ws.row_dimensions[1].height = 30

row_fills = [
    PatternFill(start_color="DEEAF1", end_color="DEEAF1", fill_type="solid"),
    PatternFill(start_color="FFFFFF", end_color="FFFFFF", fill_type="solid"),
]

for row_idx, case in enumerate(cases, start=2):
    fill = row_fills[(row_idx) % 2]
    for col_idx, key in enumerate(headers, start=1):
        cell = ws.cell(row=row_idx, column=col_idx, value=case.get(key, ""))
        cell.alignment = Alignment(horizontal="left", vertical="top", wrap_text=True)
        cell.fill = fill
        cell.border = thin_border
        cell.font = Font(name="Arial", size=10)

col_widths = {
    "用例id": 42,
    "语言": 10,
    "漏洞类型": 12,
    "漏洞描述": 60,
    "漏洞文件": 75,
    "漏洞行号": 10,
    "漏洞函数名": 28,
    "漏洞函数上下文": 60,
    "是否有防护": 12,
    "防护类型": 15,
    "防护详情": 60,
    "Source点": 60,
    "Sink点": 65,
    "漏洞流说明": 90,
}

for col_idx, header in enumerate(headers, start=1):
    ws.column_dimensions[get_column_letter(col_idx)].width = col_widths.get(header, 20)

ws.freeze_panes = "A2"

output_path = "black_java.xlsx"
wb.save(output_path)
print(f"已生成: {output_path}，共 {len(cases)} 条记录")
