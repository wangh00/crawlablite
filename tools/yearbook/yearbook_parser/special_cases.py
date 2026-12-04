"""Feature-based exceptions, applied before final output names are numbered.

Keep exceptional parsing policies here rather than adding filename branches to
the general parser. Handlers may correct metadata, but must preserve positional
values and source coordinates. Add new handlers to SPECIAL_CASE_HANDLERS.
"""

from .model import Issue, ParsedTable
from .text import clean, join_hierarchy, with_unit


POPULATION_PROPORTION_CASE = "population_proportion_percent"


def _normalized(value):
    return clean(value).casefold()


def fix_population_proportion_units(table: ParsedTable, options: dict) -> None:
    """Three-level Population/Proportion siblings measured in 10 000 persons.

    Only the Proportion sibling becomes %. Population and all source values stay
    unchanged. Explicit column_units rules take precedence over automatic fixes.
    """
    def is_population_unit(field):
        return _normalized(field.unit) == "10 000 persons"

    def parent(field):
        return tuple(_normalized(part) for part in field.path[:2])

    populations = {
        parent(field) for field in table.fields
        if not field.dimension and not field.derived and len(field.path) == 3
        and _normalized(field.path[2]) == "population"
        and is_population_unit(field)
    }
    corrected = [
        field for field in table.fields
        if not field.dimension and not field.derived and len(field.path) == 3
        and _normalized(field.path[2]) == "proportion"
        and parent(field) in populations and is_population_unit(field)
        and field.unit_source != "rule"
    ]
    if not corrected:
        return

    changes = []
    for field in corrected:
        changes.append({
            "source_col": field.source_col,
            "source_columns": list(field.source_columns or [field.source_col]),
            "path": list(field.path),
            "header_cells": list(field.header_cells),
            "old_unit": field.unit,
            "new_unit": "%",
            "previous_unit_source": field.unit_source,
        })
        field.unit = "%"
        field.unit_source = "special_case:" + POPULATION_PROPORTION_CASE
        field.name = with_unit(join_hierarchy(field.path), field.unit)

    # Resolve only warnings belonging to corrected fields. A stacked panel's
    # field contains all panel header refs, while each warning has local refs.
    # Keep ambiguous shared-header warnings and every unrelated/error issue.
    corrected_ids = {id(field) for field in corrected}
    corrected_headers = [set(field.header_cells) for field in corrected]
    other_headers = [set(field.header_cells) for field in table.fields
                     if id(field) not in corrected_ids and not field.dimension]

    def resolved(issue):
        cells = set(issue.cells)
        return (issue.code == "unit_semantics_conflict" and issue.severity == "review"
                and bool(cells) and any(cells <= refs for refs in corrected_headers)
                and not any(cells <= refs for refs in other_headers))

    table.issues[:] = [issue for issue in table.issues if not resolved(issue)]
    cells = list(dict.fromkeys(ref for field in corrected for ref in field.header_cells))
    message = ("Three-level Population/Proportion siblings in 10 000 persons: "
               "changed only Proportion units to %, without scaling source values")
    table.issues.append(Issue("special_case_applied", message, "info", cells))
    table.notes.append({
        "kind": "special_case",
        "handler": POPULATION_PROPORTION_CASE,
        "rows": list(range(table.header_start, table.header_end + 1)),
        "text": message,
        "changes": changes,
    })
    table.checks.setdefault("special_cases_applied", []).append(POPULATION_PROPORTION_CASE)


SPECIAL_CASE_HANDLERS = (fix_population_proportion_units,)


def apply_special_cases(table: ParsedTable, options: dict | None = None) -> ParsedTable:
    """Run registered exceptions once on the complete, source-bound table."""
    for handler in SPECIAL_CASE_HANDLERS:
        handler(table, options or {})
    return table
