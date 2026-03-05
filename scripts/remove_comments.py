#!/usr/bin/env python3
"""
删除 black-box/ 目录下所有代码文件的注释。
支持 Python (.py)、Go (.go)、Java (.java)、PHP (.php)。
"""

import os
import re
import io
import tokenize
import sys
from pathlib import Path


# ============================================================
# Python 注释处理（使用 tokenize 模块）
# ============================================================

def is_docstring(token_list, idx):
    """判断某个 STRING token 是否为 docstring（不被赋值的首条字符串语句）。"""
    # 向前找到上一个非 NL/NEWLINE/INDENT/DEDENT/ENCODING 的 token
    prev_tokens = []
    for i in range(idx - 1, -1, -1):
        tok_type = token_list[i][0]
        if tok_type in (tokenize.NL, tokenize.NEWLINE, tokenize.INDENT,
                        tokenize.DEDENT, tokenize.ENCODING, tokenize.COMMENT):
            continue
        prev_tokens.append(token_list[i])
        break

    if not prev_tokens:
        # 文件开头的字符串 => 模块 docstring
        return True

    prev_tok = prev_tokens[0]
    prev_type = prev_tok[0]
    prev_val = prev_tok[1]

    # 上一个有效 token 是 : => 函数/类/if/for 等块的开头字符串
    if prev_val == ':':
        return True

    # 上一个有效 token 是另一个字符串 => 相邻字符串（隐式字符串拼接），不算 docstring
    return False


def remove_python_comments(source: str) -> str:
    """删除 Python 源码中的 # 注释和 docstring。"""
    try:
        tokens = list(tokenize.generate_tokens(io.StringIO(source).readline))
    except tokenize.TokenError:
        return source  # tokenize 失败则原样返回

    result = []
    skip_indices = set()

    # 先标记所有要跳过的 token 索引
    for i, tok in enumerate(tokens):
        tok_type, tok_val, tok_start, tok_end, tok_line = tok
        if tok_type == tokenize.COMMENT:
            skip_indices.add(i)
        elif tok_type == tokenize.STRING:
            if is_docstring(tokens, i):
                skip_indices.add(i)

    # 重建源码：逐行处理
    lines = source.splitlines(keepends=True)
    # 建立行号到 token 的映射（行号从 1 开始）
    line_removals = {}  # line_no -> list of (col_start, col_end) to remove
    docstring_line_ranges = []  # (start_line, end_line) 整块删除的行范围

    for i in skip_indices:
        tok_type, tok_val, tok_start, tok_end, tok_line = tokens[i]
        start_line, start_col = tok_start
        end_line, end_col = tok_end

        if tok_type == tokenize.COMMENT:
            # 单行注释：删除从 start_col 到行尾（包括前面可能的空格）
            if start_line not in line_removals:
                line_removals[start_line] = []
            line_removals[start_line].append(('comment', start_col))
        else:
            # docstring：可能跨多行
            docstring_line_ranges.append((start_line, end_line, start_col, end_col))

    # 处理 docstring（整块替换为空）
    # 收集要删除的行
    lines_to_blank = set()
    partial_line_ops = {}  # line_no -> operations

    for start_line, end_line, start_col, end_col in docstring_line_ranges:
        if start_line == end_line:
            # 单行 docstring
            if start_line not in partial_line_ops:
                partial_line_ops[start_line] = []
            partial_line_ops[start_line].append(('docstring_single', start_col, end_col))
        else:
            # 多行 docstring：整段行置空
            for ln in range(start_line, end_line + 1):
                lines_to_blank.add(ln)

    # 重建每一行
    new_lines = []
    for ln, line in enumerate(lines, start=1):
        if ln in lines_to_blank:
            new_lines.append('')
            continue

        modified = line

        # 处理单行 docstring 替换
        if ln in partial_line_ops:
            for op in partial_line_ops[ln]:
                if op[0] == 'docstring_single':
                    _, sc, ec = op
                    # 将该 docstring 替换为空
                    modified = modified[:sc] + modified[ec:]

        # 处理 # 注释
        if ln in line_removals:
            for op in line_removals[ln]:
                if op[0] == 'comment':
                    col = op[1]
                    # 去掉注释及其前面的空白
                    pre = modified[:col].rstrip()
                    post = modified[col:]
                    # 找到换行符
                    nl = ''
                    if modified.endswith('\r\n'):
                        nl = '\r\n'
                    elif modified.endswith('\n'):
                        nl = '\n'
                    elif modified.endswith('\r'):
                        nl = '\r'
                    modified = pre + nl

        new_lines.append(modified)

    result_src = ''.join(new_lines)
    return collapse_blank_lines(result_src)


# ============================================================
# Go / Java / PHP 注释处理（使用正则 + 字符串占位符保护）
# ============================================================

def extract_strings(source: str, lang: str):
    """
    将源码中的字符串字面量替换为占位符，返回 (new_source, placeholders)。
    placeholders: list of (placeholder, original_string)
    """
    placeholders = []
    counter = [0]

    def make_placeholder():
        ph = f'__STR_PLACEHOLDER_{counter[0]}__'
        counter[0] += 1
        return ph

    result = []
    i = 0
    n = len(source)

    while i < n:
        c = source[i]

        if lang == 'php' and source[i:i+2] in ('<?', '?>'):
            result.append(c)
            i += 1
            continue

        # 处理多行字符串 / heredoc（Go 反引号）
        if lang == 'go' and c == '`':
            # Go raw string literal
            j = i + 1
            while j < n and source[j] != '`':
                j += 1
            j += 1  # 包含结束 `
            s = source[i:j]
            ph = make_placeholder()
            placeholders.append((ph, s))
            result.append(ph)
            i = j
            continue

        # 双引号字符串
        if c == '"':
            j = i + 1
            while j < n:
                if source[j] == '\\':
                    j += 2
                    continue
                if source[j] == '"':
                    j += 1
                    break
                if source[j] == '\n' and lang != 'php':
                    break
                j += 1
            s = source[i:j]
            ph = make_placeholder()
            placeholders.append((ph, s))
            result.append(ph)
            i = j
            continue

        # 单引号字符串（Java char、PHP string）
        if c == "'" and lang in ('java', 'php'):
            j = i + 1
            while j < n:
                if source[j] == '\\':
                    j += 2
                    continue
                if source[j] == "'":
                    j += 1
                    break
                if source[j] == '\n' and lang == 'java':
                    break
                j += 1
            s = source[i:j]
            ph = make_placeholder()
            placeholders.append((ph, s))
            result.append(ph)
            i = j
            continue

        result.append(c)
        i += 1

    return ''.join(result), placeholders


def restore_strings(source: str, placeholders):
    """将占位符还原为原始字符串。"""
    for ph, original in placeholders:
        source = source.replace(ph, original)
    return source


def remove_block_comments(source: str) -> str:
    """删除 /* ... */ 块注释（包括 /** ... */）。"""
    return re.sub(r'/\*.*?\*/', '', source, flags=re.DOTALL)


def remove_line_comments_go_java(source: str) -> str:
    """删除 // 行注释（Go/Java）。"""
    return re.sub(r'[ \t]*//.+?(?=\r?\n|$)', '', source, flags=re.MULTILINE)


def remove_line_comments_php(source: str) -> str:
    """删除 PHP 的 // 和 # 行注释。"""
    # 删除 // 注释
    source = re.sub(r'[ \t]*//.+?(?=\r?\n|$)', '', source, flags=re.MULTILINE)
    # 删除 # 注释（注意不要删除 #! shebang，但 PHP 不用 shebang）
    source = re.sub(r'[ \t]*#.+?(?=\r?\n|$)', '', source, flags=re.MULTILINE)
    return source


def remove_go_comments(source: str) -> str:
    """删除 Go 源码中的所有注释。"""
    protected, placeholders = extract_strings(source, 'go')
    protected = remove_block_comments(protected)
    protected = remove_line_comments_go_java(protected)
    result = restore_strings(protected, placeholders)
    return collapse_blank_lines(result)


def remove_java_comments(source: str) -> str:
    """删除 Java 源码中的所有注释。"""
    protected, placeholders = extract_strings(source, 'java')
    protected = remove_block_comments(protected)
    protected = remove_line_comments_go_java(protected)
    result = restore_strings(protected, placeholders)
    return collapse_blank_lines(result)


def remove_php_comments(source: str) -> str:
    """删除 PHP 源码中的所有注释。"""
    protected, placeholders = extract_strings(source, 'php')
    protected = remove_block_comments(protected)
    protected = remove_line_comments_php(protected)
    result = restore_strings(protected, placeholders)
    return collapse_blank_lines(result)


# ============================================================
# 通用工具
# ============================================================

def collapse_blank_lines(source: str) -> str:
    """将连续超过 1 个空行压缩为最多 1 个空行。"""
    return re.sub(r'\n{3,}', '\n\n', source)


def process_file(file_path: Path) -> bool:
    """处理单个文件，返回是否修改了文件。"""
    ext = file_path.suffix.lower()

    try:
        source = file_path.read_text(encoding='utf-8', errors='replace')
    except Exception as e:
        print(f'  [错误] 读取失败: {file_path}: {e}')
        return False

    original = source

    if ext == '.py':
        result = remove_python_comments(source)
    elif ext == '.go':
        result = remove_go_comments(source)
    elif ext == '.java':
        result = remove_java_comments(source)
    elif ext == '.php':
        result = remove_php_comments(source)
    else:
        return False

    if result != original:
        try:
            file_path.write_text(result, encoding='utf-8')
            return True
        except Exception as e:
            print(f'  [错误] 写入失败: {file_path}: {e}')
            return False

    return False


def main():
    script_dir = Path(__file__).parent
    blackbox_dir = script_dir  # 脚本就在 black-box/ 下

    # 辅助脚本列表（不处理）
    skip_files = {
        'remove_comments.py',
        'create_black_golang.py',
        'create_excel.py',
        'gen_data.py',
        'test_script.py',
    }

    stats = {'py': 0, 'go': 0, 'java': 0, 'php': 0, 'total': 0, 'modified': 0}

    target_extensions = {'.py', '.go', '.java', '.php'}

    for file_path in sorted(blackbox_dir.rglob('*')):
        if not file_path.is_file():
            continue
        if file_path.suffix.lower() not in target_extensions:
            continue
        if file_path.name in skip_files:
            continue
        # 跳过脚本自身
        if file_path.resolve() == Path(__file__).resolve():
            continue

        ext = file_path.suffix.lower().lstrip('.')
        stats[ext] = stats.get(ext, 0) + 1
        stats['total'] += 1

        modified = process_file(file_path)
        if modified:
            stats['modified'] += 1
            rel = file_path.relative_to(blackbox_dir)
            print(f'  已处理: {rel}')

    print(f'\n完成！共扫描 {stats["total"]} 个文件，修改 {stats["modified"]} 个文件。')
    print(f'  Python: {stats.get("py", 0)} 个')
    print(f'  Go:     {stats.get("go", 0)} 个')
    print(f'  Java:   {stats.get("java", 0)} 个')
    print(f'  PHP:    {stats.get("php", 0)} 个')


if __name__ == '__main__':
    main()
