from datetime import date, datetime
from pathlib import Path
import re

from .model import Cell, Grid


def is_hidden_cnki_marker(grid, hidden):
    if not hidden or grid.name.casefold() != "cnki":
        return False
    values = [cell.value for row in grid.cells for cell in row
              if cell.value is not None and (not isinstance(cell.value, str) or cell.value.strip())]
    return (len(values) == 1 and isinstance(values[0], str)
            and re.fullmatch(r"https?://(?:www\.)?cnki\.net/?", values[0].strip(), re.I) is not None)


def _trim(grid):
    while grid.cells and not any(cell.value is not None for cell in grid.cells[-1]):
        grid.cells.pop()
    return grid


def read_workbook(path):
    path = Path(path)
    with path.open("rb") as stream:
        magic = stream.read(8)
    if magic == bytes.fromhex("d0cf11e0a1b11ae1"):
        return _read_xls(path)
    if magic.startswith(b"PK"):
        return _read_xlsx(path)
    raise ValueError(f"Unsupported workbook signature: {path.name}; expected XLS/XLSX, not HTML/CSV")


def _read_xls(path):
    import xlrd
    book = xlrd.open_workbook(path, formatting_info=True)
    grids = []
    try:
        for sheet in book.sheets():
            rows = []
            for row in range(sheet.nrows):
                cells = []
                for col in range(sheet.ncols):
                    original = sheet.cell(row, col)
                    value = original.value
                    if original.ctype in (xlrd.XL_CELL_EMPTY, xlrd.XL_CELL_BLANK):
                        value = None
                    elif original.ctype == xlrd.XL_CELL_DATE:
                        value = xlrd.xldate_as_datetime(value, book.datemode).isoformat()
                    elif original.ctype == xlrd.XL_CELL_BOOLEAN:
                        value = bool(value)
                    elif original.ctype == xlrd.XL_CELL_ERROR:
                        value = xlrd.error_text_from_code.get(value, f"#ERROR:{value}")
                    xf = book.xf_list[original.xf_index]
                    cells.append(Cell(value, book.format_map[xf.format_key].format_str,
                                      bool(book.font_list[xf.font_index].bold),
                                      xf.alignment.indent_level,
                                      {1: "left", 2: "center", 3: "right"}.get(xf.alignment.hor_align, ""),
                                      error=original.ctype==xlrd.XL_CELL_ERROR))
                rows.append(cells)
            grid = _trim(Grid(sheet.name, rows, list(sheet.merged_cells)))
            if not is_hidden_cnki_marker(grid, sheet.visibility != 0):
                grids.append(grid)
    finally:
        book.release_resources()
    return grids


def _read_xlsx(path):
    from openpyxl import load_workbook
    book = load_workbook(path, data_only=False)
    cache = load_workbook(path, data_only=True)
    grids = []
    try:
        for sheet in book.worksheets:
            cached = cache[sheet.title]
            rows = []
            for row in sheet.iter_rows():
                cells = []
                for cell in row:
                    value = cached[cell.coordinate].value if cell.data_type == "f" else cell.value
                    if cell.data_type == "f" and value is None:
                        raise ValueError(f"Formula cache missing: {sheet.title}!{cell.coordinate}; recalculate source first")
                    if isinstance(value, (datetime, date)):
                        value = value.isoformat()
                    cells.append(Cell(value, cell.number_format, bool(cell.font.bold),
                                      int(cell.alignment.indent or 0), cell.alignment.horizontal or "",
                                      error=cell.data_type=='e' or cell.data_type=='f' and cached[cell.coordinate].data_type=='e'))
                rows.append(cells)
            merges = [(m.min_row-1, m.max_row, m.min_col-1, m.max_col) for m in sheet.merged_cells.ranges]
            grid = _trim(Grid(sheet.title, rows, merges))
            if not is_hidden_cnki_marker(grid, sheet.sheet_state != "visible"):
                grids.append(grid)
    finally:
        book.close()
        cache.close()
    return grids

