"""Memory-only workbook IO around the versioned yearbook parsing core.

Do not call openpyxl.save here: even save(BytesIO()) creates temporary sheet
XML files. The small OOXML writer below uses only in-memory ZIP members.
"""
from datetime import date, datetime
from hashlib import sha256
from io import BytesIO, StringIO
import math
import re
import zipfile
from xml.sax.saxutils import escape, quoteattr

from yearbook_parser.model import Cell, Grid, colname
from yearbook_parser.parser import parse_grid
from yearbook_parser.readers import is_hidden_cnki_marker

MAX_FILE = 20 * 1024**2
MAX_EXPANDED = 128 * 1024**2
MAX_CELLS = 150_000
MAX_SHEETS = 64
MAX_OUTPUT = 32 * 1024**2


class ToolError(Exception):
    def __init__(self, code, message, *, kind=None, review=False, locations=()):
        self.code, self.message = code, message
        self.kind, self.review, self.locations = kind or code, review, locations
        super().__init__(message)

    def file_result(self, name):
        return {'source': name[:512], 'status': 'review' if self.review else 'failed',
                'code': self.kind, 'message': self.message[:600],
                'locations': self.locations}


def _result_locations(issues):
    """Report only known source cell references, not rule names or guesses."""
    locations, seen = [], set()
    for table, issue in issues:
        cells = [ref for ref in issue.cells if isinstance(ref, str) and
                 re.fullmatch(r'[A-Z]{1,3}[1-9]\d{0,5}(?::[A-Z]{1,3}[1-9]\d{0,5})?', ref)]
        for cell in cells or ['']:
            key = table.sheet[:128], cell
            if key not in seen:
                seen.add(key)
                locations.append({'sheet': key[0], 'cell': cell})
                if len(locations) == 6:
                    return locations
    return locations


class LimitedBuffer(BytesIO):
    def write(self, data):
        if self.tell() + len(data) > MAX_OUTPUT:
            raise ToolError("limit_exceeded", "导出结果超过 32 MiB，请减少文件数量后重试。")
        return super().write(data)


def _shape(rows, cols, used):
    if rows > 50_000 or cols > 1024 or rows * cols + used > MAX_CELLS:
        raise ToolError("limit_exceeded", "工作簿过大，最多支持 15 万个单元格、5 万行、1024 列。")
    return used + rows * cols


def _xlsx_preflight(data):
    try:
        from defusedxml.ElementTree import iterparse
    except ImportError:
        raise ToolError("runtime_unavailable", "工具依赖未就绪，请管理员配置内置工具环境。")
    with zipfile.ZipFile(BytesIO(data)) as archive:
        infos = archive.infolist()
        if len(infos) > 4096 or sum(f.file_size for f in infos) > MAX_EXPANDED:
            raise ToolError("limit_exceeded", "工作簿解压后过大。")
        if "xl/workbook.xml" not in archive.namelist():
            raise ValueError("not an Excel workbook")
        # Bound actual XML work as well as the ZIP directory's claimed size.
        count = 0
        for info in infos:
            if info.filename.endswith(".xml"):
                with archive.open(info) as stream:
                    for _, element in iterparse(stream, events=("end",)):
                        if element.tag.rsplit("}", 1)[-1] == "dimension" and element.get('ref'):
                            from openpyxl.utils.cell import range_boundaries
                            _, _, max_col, max_row = range_boundaries(element.get('ref'))
                            _shape(max_row, max_col, 0)
                        if element.tag.rsplit("}", 1)[-1] == "c":
                            count += 1
                            if count > MAX_CELLS:
                                raise ToolError("limit_exceeded", "工作簿超过 15 万个单元格。")
                        element.clear()


def _decrypt_xls_memory(office, output):
    # Pinned msoffcrypto XLS decryption uses TemporaryFile for OLE rewriting.
    # Give this invocation its own scratch factory, without global monkeypatches.
    from types import FunctionType, SimpleNamespace
    method = office.decrypt.__func__
    decrypt = FunctionType(method.__code__,
                           {**method.__globals__, 'tempfile': SimpleNamespace(TemporaryFile=BytesIO)},
                           method.__name__, method.__defaults__, method.__closure__)
    decrypt(office, output)


def _open_xls(data):
    import xlrd
    for attempt in range(2):
        try:
            # xlrd style diagnostics must never prefix the worker's binary ZIP.
            return xlrd.open_workbook(file_contents=data, formatting_info=True, on_demand=True, logfile=StringIO())
        except xlrd.XLRDError as error:
            if 'encrypted' not in str(error).lower():
                raise
            if attempt:
                break
        # Excel can silently use this default password. Do not guess others.
        import msoffcrypto
        from msoffcrypto.exceptions import DecryptionError, FileFormatError
        try:
            office = msoffcrypto.OfficeFile(BytesIO(data))
            office.load_key(password='VelvetSweatshop')
            output = BytesIO()
            _decrypt_xls_memory(office, output)
            data = output.getvalue()
        except (DecryptionError, FileFormatError):
            break
        if not data or len(data) > MAX_FILE:
            raise ToolError('limit_exceeded', '解密后的 Excel 文件不能超过 20 MiB。')
    raise ToolError('encrypted_workbook', '工作簿已加密，内置默认密码无法解密或加密方式暂不支持。请在 Excel 中打开，另存为未加密的 XLSX 后重新导入。') from None


def read_memory(data, name):
    if not data or len(data) > MAX_FILE:
        raise ToolError("limit_exceeded", "单个 Excel 文件不能超过 20 MiB。")
    if not name.lower().endswith((".xls", ".xlsx")):
        raise ToolError("format_not_supported", "格式不支持，仅支持 XLS、XLSX。")
    grids, used = [], 0
    if data.startswith(bytes.fromhex("d0cf11e0a1b11ae1")):
        import xlrd
        book = _open_xls(data)
        try:
            if book.nsheets > MAX_SHEETS:
                raise ToolError("limit_exceeded", "工作簿超过 64 个工作表。")
            for sheet in book.sheets():
                used = _shape(sheet.nrows, sheet.ncols, used)
                rows = []
                for r in range(sheet.nrows):
                    row = []
                    for c in range(sheet.ncols):
                        original = sheet.cell(r, c)
                        value = original.value
                        if original.ctype in (xlrd.XL_CELL_EMPTY, xlrd.XL_CELL_BLANK): value = None
                        elif original.ctype == xlrd.XL_CELL_DATE: value = xlrd.xldate_as_datetime(value, book.datemode).isoformat()
                        elif original.ctype == xlrd.XL_CELL_BOOLEAN: value = bool(value)
                        elif original.ctype == xlrd.XL_CELL_ERROR: value = xlrd.error_text_from_code.get(value, f"#ERROR:{value}")
                        xf = book.xf_list[original.xf_index]
                        row.append(Cell(value, book.format_map[xf.format_key].format_str,
                                        bool(book.font_list[xf.font_index].bold), xf.alignment.indent_level,
                                        {1:"left", 2:"center", 3:"right"}.get(xf.alignment.hor_align, ""),
                                        error=original.ctype==xlrd.XL_CELL_ERROR))
                    rows.append(row)
                grid = Grid(sheet.name, rows, list(sheet.merged_cells))
                if not is_hidden_cnki_marker(grid, sheet.visibility != 0):
                    grids.append(grid)
        finally:
            book.release_resources()
    elif data.startswith(b"PK"):
        _xlsx_preflight(data)
        from openpyxl import load_workbook
        book = load_workbook(BytesIO(data), data_only=False, keep_links=False)
        cache = None
        try:
            cache = load_workbook(BytesIO(data), data_only=True, read_only=True, keep_links=False)
            if len(book.worksheets) > MAX_SHEETS:
                raise ToolError("limit_exceeded", "工作簿超过 64 个工作表。")
            for sheet in book.worksheets:
                used = _shape(sheet.max_row, sheet.max_column, used)
                cached_rows = cache[sheet.title].iter_rows()
                rows = []
                for row, values in zip(sheet.iter_rows(), cached_rows):
                    result = []
                    for cell, cached in zip(row, values):
                        value = cached.value if cell.data_type == "f" else cell.value
                        if cell.data_type == "f" and value is None:
                            raise ToolError("format_not_supported", "公式缺少缓存值，请先在 Excel 中重算、保存后再导入。",
                                            kind="formula_cache", locations=[{'sheet': sheet.title[:128], 'cell': cell.coordinate}])
                        if isinstance(value, (date, datetime)): value = value.isoformat()
                        result.append(Cell(value, cell.number_format, bool(cell.font.bold),
                                           int(cell.alignment.indent or 0), cell.alignment.horizontal or "",
                                           error=cell.data_type=='e' or cell.data_type=='f' and cached.data_type=='e'))
                    rows.append(result)
                merges = [(m.min_row-1, m.max_row, m.min_col-1, m.max_col) for m in sheet.merged_cells.ranges]
                grid = Grid(sheet.title, rows, merges)
                if not is_hidden_cnki_marker(grid, sheet.sheet_state != "visible"):
                    grids.append(grid)
        finally:
            book.close()
            if cache is not None: cache.close()
    else:
        raise ToolError("format_not_supported", "格式不支持，文件可能已损坏，或实际为 HTML/CSV。")
    for grid in grids:
        while grid.cells and not any(cell.value is not None for cell in grid.cells[-1]): grid.cells.pop()
    return grids


XML = 'http://schemas.openxmlformats.org/spreadsheetml/2006/main'
REL = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships'


def _text(value):
    text = str(value)
    if len(text) > 32767 or re.search(r"[\x00-\x08\x0b\x0c\x0e-\x1f\ud800-\udfff\ufffe\uffff]", text):
        raise ToolError("format_not_supported", "单元格含有无法导出的字符或超长文本。")
    return escape(text)


def _cell(value, row, col, header=False):
    ref = f'{colname(col)}{row}'
    style = ' s="1"' if header else ''
    if value is None: return f'<c r="{ref}"{style}/>'
    if isinstance(value, bool): return f'<c r="{ref}" t="b"{style}><v>{int(value)}</v></c>'
    if isinstance(value, (int, float)):
        if isinstance(value, float) and not math.isfinite(value):
            raise ToolError("format_not_supported", "表中含有非有限数值。")
        return f'<c r="{ref}"{style}><v>{value!r}</v></c>'
    # Explicit inline strings prevent formula injection, including names starting '='.
    return f'<c r="{ref}" t="inlineStr"{style}><is><t xml:space="preserve">{_text(value)}</t></is></c>'


def export_memory(tables):
    output = LimitedBuffer()
    names, used = [], set()
    for i, table in enumerate(tables, 1):
        base = re.sub(r"[\\/?*\[\]:]", "_", table.sheet).strip("'")[:31] or f'数据{i}'
        name, suffix = base, 2
        while name.casefold() in used:
            tail = f'_{suffix}'; name = base[:31-len(tail)] + tail; suffix += 1
        used.add(name.casefold()); names.append(name)
    with zipfile.ZipFile(output, 'w', compression=zipfile.ZIP_DEFLATED, allowZip64=False) as z:
        z.writestr('[Content_Types].xml', '<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/xl/workbook.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.sheet.main+xml"/><Override PartName="/xl/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.styles+xml"/>' + ''.join(f'<Override PartName="/xl/worksheets/sheet{i}.xml" ContentType="application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml"/>' for i in range(1,len(tables)+1)) + '</Types>')
        z.writestr('_rels/.rels', f'<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="{REL}/officeDocument" Target="xl/workbook.xml"/></Relationships>')
        z.writestr('xl/workbook.xml', f'<workbook xmlns="{XML}" xmlns:r="{REL}"><sheets>' + ''.join(f'<sheet name={quoteattr(name)} sheetId="{i}" r:id="rId{i}"/>' for i,name in enumerate(names,1)) + '</sheets></workbook>')
        z.writestr('xl/_rels/workbook.xml.rels', '<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">' + ''.join(f'<Relationship Id="rId{i}" Type="{REL}/worksheet" Target="worksheets/sheet{i}.xml"/>' for i in range(1,len(tables)+1)) + f'<Relationship Id="rIdStyles" Type="{REL}/styles" Target="styles.xml"/></Relationships>')
        z.writestr('xl/styles.xml', f'<styleSheet xmlns="{XML}"><fonts count="2"><font><sz val="11"/><name val="Arial"/></font><font><b/><sz val="11"/><color rgb="FFFFFFFF"/><name val="Arial"/></font></fonts><fills count="3"><fill><patternFill patternType="none"/></fill><fill><patternFill patternType="gray125"/></fill><fill><patternFill patternType="solid"><fgColor rgb="FF1F2937"/></patternFill></fill></fills><borders count="1"><border/></borders><cellStyleXfs count="1"><xf/></cellStyleXfs><cellXfs count="2"><xf xfId="0"/><xf fontId="1" fillId="2" xfId="0" applyFill="1" applyFont="1"/></cellXfs><cellStyles count="1"><cellStyle name="Normal" xfId="0" builtinId="0"/></cellStyles></styleSheet>')
        for i, table in enumerate(tables, 1):
            rows = [[f.name for f in table.fields]] + [record.values for record in table.records]
            last = f'{colname(len(table.fields)-1)}{len(rows)}'
            with z.open(f'xl/worksheets/sheet{i}.xml', 'w') as stream:
                stream.write((f'<worksheet xmlns="{XML}"><dimension ref="A1:{last}"/><sheetViews><sheetView workbookViewId="0"><pane xSplit="1" ySplit="1" topLeftCell="B2" activePane="bottomRight" state="frozen"/></sheetView></sheetViews><sheetData>').encode())
                for r, row in enumerate(rows, 1):
                    stream.write((f'<row r="{r}">' + ''.join(_cell(value,r,c,r==1) for c,value in enumerate(row)) + '</row>').encode())
                stream.write((f'</sheetData><autoFilter ref="A1:{last}"/></worksheet>').encode())
    return output.getvalue()


def _continuation_audit(tables, grids, name):
    """Visible original spellings and alignment evidence, only for new anomalies."""
    from yearbook_parser.model import Field, Record, ParsedTable, colindex
    labels = {
        'continuation_header_alias': ('重复表头差异', '中英文及单位交叉核验后采用多数一致表头'),
        'continuation_key_alias': ('对象名称差异', '同分组、英文唯一精确一致、相邻记录和多块中文多数共同确认后对齐'),
        'continuation_dimension_alias': ('英文名称差异', '按中文复合键对齐；展示值保留首块描述，各块原文列于此处'),
        'continuation_group_style': ('分组样式差异', '根据其它指标块的同一分组交叉核验，不仅凭加粗判断'),
        'unit_translation_annotation': ('单位译文异常', '采用同作用域的明确中文单位，保留英文异常原文；数值未换算'),
    }
    rows=[]
    by_sheet={g.name:g for g in grids}
    for table in tables:
        if 'continuation_blocks' not in table.checks:
            continue
        events=[n for n in table.notes if n.get('kind') in labels]
        events += [{'kind':i.code,'cells':i.cells,'text':i.message} for i in table.issues if i.code=='unit_translation_annotation']
        seen=set()
        for event in events:
            kind=event['kind']
            label,decision=labels[kind]
            if 'selected' in event:
                decision += '：'+str(event['selected'])
            if kind=='continuation_key_alias':
                proof=event['evidence']
                decision += ('；对象：'+' → '.join(event['target_key'])+'；英文：'+event['secondary_label']
                             +'；多数：'+str(proof['majority'])+'/'+str(proof['bands'])+' 个指标块'
                             +'；相邻位置：'+'、'.join(' ↔ '.join(pair) for pair in proof['neighbor_pairs']))
            originals={item['cell']:item['value'] for item in event.get('originals',[])}
            for ref in event.get('cells',[]):
                if (kind,ref) in seen:
                    continue
                seen.add((kind,ref))
                match=re.fullmatch(r'([A-Z]+)([1-9]\d*)',ref)
                if not match:
                    continue
                value=originals.get(ref,by_sheet[table.sheet].value(int(match[2])-1,colindex(match[1])))
                rows.append([table.sheet,label,ref,value,decision])
    if not rows:
        return None
    if len(tables)>=MAX_SHEETS:
        raise ToolError('limit_exceeded','结果包含异常说明，添加说明页后超过 64 个工作表。')
    fields=[Field(-1,s,[s],dimension=True,derived=True) for s in ['工作表','说明类型','原始单元格','原始内容','处理说明']]
    return ParsedTable(name,'解析说明','续表解析说明',1,1,2,len(rows)+1,fields,
                       [Record(row,0,[]) for row in rows],[],[],{'generated_audit':True})


def convert(data, name, numbered=True):
    try:
        grids = read_memory(data, name)
        digest = sha256(data).hexdigest()
        tables = [parse_grid(g, name, digest, {'number_duplicate_fields': numbered}) for g in grids]
        if not tables or any(t.status != 'ok' for t in tables):
            problems = [(table, issue) for table in tables for issue in table.issues
                        if issue.severity in {'review', 'error'}]
            hard_error = any(issue.severity == 'error' for _, issue in problems)
            excel_issues = [(table, issue) for table, issue in problems if issue.code == 'source_excel_error']
            errors = [table.sheet+'!'+ref for table, issue in excel_issues for ref in issue.cells]
            if errors:
                raise ToolError('format_not_supported','源表含 Excel 错误值，请先在 Excel 中修正：'+'、'.join(errors[:6])+'。未强行导出。',
                                kind='source_excel_error', locations=_result_locations(excel_issues))
            for table in tables:
                if table.checks.get('continuation_rejected') or table.checks.get('layout_rejected'):
                    issue=next((i for i in table.issues if i.severity in {'review','error'}),None)
                    if issue:
                        refs='、'.join(table.sheet+'!'+r for r in issue.cells[:6])
                        prefix=('表头与数据边界需要核对：' if table.checks.get('layout_rejected') else
                                '表格层级解析需要核对：' if table.checks.get('standalone_summary_hierarchy') else '续表解析需要核对：')
                        kind = ('layout_review' if table.checks.get('layout_rejected') else
                                'hierarchy_review' if table.checks.get('standalone_summary_hierarchy') else 'continuation_review')
                        raise ToolError('format_not_supported',prefix+issue.message[:500]+('（'+refs+'）' if refs else '')+' 未强行导出。',
                                        kind=kind, review=not hard_error, locations=_result_locations([(table, issue)]))
            unit_issues = [(table, issue) for table, issue in problems if issue.severity == 'review' and issue.code in
                           {'conflicting_global_units', 'conflicting_column_units', 'unit_semantics_conflict', 'unspecified_unit'}]
            if unit_issues:
                raise ToolError('format_not_supported', '计量单位不明确或存在冲突，请核对全表单位、各列单位及数量级后重试；未修改数据或强行导出。',
                                kind='unspecified_unit' if all(issue.code == 'unspecified_unit' for _, issue in unit_issues) else 'unit_review',
                                review=not hard_error, locations=_result_locations(unit_issues))
            raise ToolError('format_not_supported', '暂不支持此表结构，存在缺失表头或解析歧义，未导出文件。',
                            kind='structure_review' if problems and not hard_error else None,
                            review=bool(problems) and not hard_error,
                            locations=_result_locations([(t, i) for t, i in problems if not hard_error or i.severity == 'error']))
        # Do not expose a server absolute path produced by the original parser.
        for table in tables: table.source_file = name
        audit = _continuation_audit(tables, grids, name)
        if audit is not None: tables.append(audit)
        payload = export_memory(tables)
        # Independently read the generated workbook back entirely in memory.
        from openpyxl import load_workbook
        book = load_workbook(BytesIO(payload), data_only=False, keep_links=False)
        try:
            if len(book.worksheets) != len(tables): raise ValueError('lost sheet')
            for sheet, table in zip(book.worksheets, tables):
                expected = [[f.name for f in table.fields]] + [r.values for r in table.records]
                if sheet.max_row != len(expected) or sheet.max_column != len(table.fields) or sheet.merged_cells.ranges: raise ValueError('dimensions changed')
                for row, values in zip(sheet.iter_rows(), expected):
                    for cell, value in zip(row, values):
                        if cell.data_type == 'f' or cell.value != value or isinstance(cell.value,bool) != isinstance(value,bool): raise ValueError('value changed')
        finally:
            book.close()
        return payload
    except ToolError:
        raise
    except ImportError:
        raise ToolError('runtime_unavailable', '工具依赖未就绪，请管理员配置内置工具环境。')
    except MemoryError:
        raise ToolError('limit_exceeded', '文件过大，超出内存处理上限。')
    except Exception:
        raise ToolError('format_not_supported', '格式不支持、文件已损坏或表格无法自动识别。')
