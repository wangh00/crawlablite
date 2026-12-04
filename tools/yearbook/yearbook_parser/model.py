from dataclasses import asdict, dataclass, field
from contextlib import contextmanager
from typing import Any


def colname(col: int) -> str:
    result = ""
    col += 1
    while col:
        col, remainder = divmod(col - 1, 26)
        result = chr(65 + remainder) + result
    return result


def colindex(name: str) -> int:
    result = 0
    for char in name.upper():
        if not "A" <= char <= "Z":
            raise ValueError(f"Invalid column: {name}")
        result = result * 26 + ord(char) - 64
    return result - 1


def address(row: int, col: int) -> str:
    return f"{colname(col)}{row + 1}"


@dataclass
class Cell:
    value: Any = None
    number_format: str = "General"
    bold: bool = False
    indent: int = 0
    horizontal: str = ""
    error: bool = False


@dataclass
class Grid:
    name: str
    cells: list[list[Cell]]
    merges: list[tuple[int, int, int, int]] = field(default_factory=list)

    @property
    def nrows(self):
        return len(self.cells)

    @property
    def ncols(self):
        width = self.__dict__.get('_scoped_ncols')
        return width if width is not None else max((len(row) for row in self.cells), default=0)

    @contextmanager
    def fixed_width(self):
        """Snapshot width during a read-only parse, not across structural edits."""
        outer = '_scoped_ncols' in self.__dict__
        if not outer:
            self._scoped_ncols = self.ncols
        try:
            yield self
        finally:
            if not outer:
                self.__dict__.pop('_scoped_ncols', None)

    def cell(self, row, col):
        if 0 <= row < self.nrows and 0 <= col < len(self.cells[row]):
            return self.cells[row][col]
        return Cell()

    def value(self, row, col):
        return self.cell(row, col).value

    def row(self, row):
        return [self.value(row, col) for col in range(self.ncols)]

    def merge(self, row, col):
        return next((m for m in self.merges if m[0] <= row < m[1] and m[2] <= col < m[3]),
                    (row, row + 1, col, col + 1))


@dataclass
class Issue:
    code: str
    message: str
    severity: str = "review"
    cells: list[str] = field(default_factory=list)


@dataclass
class Field:
    # Canonical column for legacy consumers; -1 denotes a derived dimension.
    source_col: int
    name: str
    path: list[str]
    unit: str = ""
    unit_source: str = ""
    header_cells: list[str] = field(default_factory=list)
    dimension: bool = False
    source_columns: list[int] = field(default_factory=list)
    derived: bool = False


@dataclass
class Record:
    values: list[Any]
    source_row: int
    label_rows: list[int]
    original_label: Any = None
    groups: list[str] = field(default_factory=list)
    # Authoritative per-value provenance, including stacked panels and wraps.
    cell_sources: list[list[str]] = field(default_factory=list)


@dataclass
class ParsedTable:
    source_file: str
    sheet: str
    title: str
    header_start: int
    header_end: int
    data_start: int
    data_end: int
    fields: list[Field]
    records: list[Record]
    notes: list[dict]
    issues: list[Issue]
    checks: dict
    source_hash: str = ""

    @property
    def status(self):
        levels = {issue.severity for issue in self.issues}
        return "error" if "error" in levels else "review" if "review" in levels else "ok"

    def to_dict(self):
        return {**asdict(self), "status": self.status}

