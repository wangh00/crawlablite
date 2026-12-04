"""Conservative normalization of horizontally repeated year panels.

The original grid is never modified. Each panel is parsed independently and
only identical schemas are stacked. Per-record cell provenance is rebound to
the original worksheet before an independent value/coverage verification.
"""
import copy
import re

from .headers import detect_layout
from .model import Grid, Issue, address, colindex
from .text import clean, is_blank, is_number, split_unit
from .verify import verify_source_bindings


def panel_columns(grid, options):
    if any(key in options for key in ("column_paths", "column_units", "stub_columns")):
        return None
    start,end,data_start,data_end=detect_layout(grid,options)
    label=next((clean(grid.value(r,0)) for r in range(start,end+1)
                if re.fullmatch(r"年份|Year",clean(grid.value(r,0)),re.I)),None)
    if label is None:
        return None
    anchors=[c for c in range(grid.ncols) if any(clean(grid.value(r,c)).casefold()==label.casefold()
                                               for r in range(start,end+1))]
    if len(anchors)<2 or anchors[0]!=0:
        return None
    panels=[]
    for index,left in enumerate(anchors):
        right=anchors[index+1] if index+1<len(anchors) else grid.ncols
        columns=[c for c in range(left,right) if any(not is_blank(grid.value(r,c)) for r in range(start,data_end+1))]
        values=[grid.value(r,left) for r in range(data_start,data_end+1)
                if any(is_number(grid.value(r,c)) for c in columns[1:])]
        if len(columns)<2 or len(values)<2 or any(not re.fullmatch(r"(?:18|19|20|21)\d{2}",clean(v)) for v in values):
            return None
        panels.append(columns)
    if len({len(p) for p in panels})!=1:
        return None
    return panels


def _rebind(table, columns):
    def ref(value):
        if value.startswith("shared:"):
            return value[7:]
        match=re.fullmatch(r"([A-Z]+)(\d+)",value)
        if match:
            return address(int(match[2])-1,columns[colindex(match[1])])
        return value
    for field in table.fields:
        if field.source_col>=0:
            field.source_col=columns[field.source_col]
            field.source_columns=[field.source_col]
        field.header_cells=[ref(v) for v in field.header_cells]
        field.unit_source=ref(field.unit_source)
    for record in table.records:
        record.cell_sources=[[ref(v) for v in refs] for refs in record.cell_sources]
    for issue in table.issues:
        issue.cells=[ref(v) for v in issue.cells]
    for note in table.notes:
        if "cells" in note:
            note["cells"]=[ref(v) for v in note["cells"]]
        for cell in note.get("covered_values",[]):
            cell["cell"]=ref(cell["cell"])


def normalize_panels(grid, source, digest, options, parse_core):
    columns=panel_columns(grid,options)
    if not columns:
        return None
    start,_,_,_=detect_layout(grid,options)
    units=[(unit,address(r,c)) for r in range(start) for c in range(grid.ncols)
           if (parts:=split_unit(clean(grid.value(r,c))))[1] and not parts[0] for unit in [parts[1]]]
    shared_unit=units[-1] if units and len({u for u,_ in units})==1 else None
    tables=[]
    for panel in columns:
        cells=[[grid.cell(r,c) for c in panel] for r in range(grid.nrows)]
        merges=[]
        for rlo,rhi,clo,chi in grid.merges:
            members=[i for i,c in enumerate(panel) if clo<=c<chi]
            if members:
                merges.append((rlo,rhi,min(members),max(members)+1))
        view=Grid(grid.name,cells,merges)
        local_options=dict(options)
        if shared_unit:
            local_options["_global_unit"]=(shared_unit[0],"shared:"+shared_unit[1])
        table=parse_core(view,source,digest,local_options)
        _rebind(table,panel)
        tables.append(table)
    schema=lambda table:[(f.name,f.unit,f.dimension,f.derived) for f in table.fields]
    if any(schema(table)!=schema(tables[0]) for table in tables[1:]):
        table=parse_core(grid,source,digest,options)
        table.issues.append(Issue("panel_schema_mismatch","Repeated year panels have different schemas; no automatic stacking"))
        return table
    table=copy.deepcopy(tables[0])
    table.title=clean(grid.value(0,0))
    table.records=[record for panel in tables for record in panel.records]
    table.issues=[issue for panel in tables for issue in panel.issues]
    table.notes=[]
    for panel in tables:
        for note in panel.notes:
            if note not in table.notes:
                table.notes.append(note)
    for index,field in enumerate(table.fields):
        peers=[panel.fields[index] for panel in tables]
        field.source_columns=list(dict.fromkeys(c for peer in peers for c in peer.source_columns))
        field.header_cells=list(dict.fromkeys(c for peer in peers for c in peer.header_cells))
        field.unit_source=", ".join(dict.fromkeys(peer.unit_source for peer in peers if peer.unit_source))
    table.checks={
        "source_nonempty_data_cells":sum(t.checks["source_nonempty_data_cells"] for t in tables),
        "output_nonempty_data_cells":sum(t.checks["output_nonempty_data_cells"] for t in tables),
        "cell_mapping_exact":all(t.checks["cell_mapping_exact"] for t in tables),
        "source_columns":grid.ncols,"output_columns":len(table.fields),
        "field_names_unique":len({f.name for f in table.fields})==len(table.fields),
        "discarded_blank_columns":[c for c in range(grid.ncols) if all(c not in panel for panel in columns)],
        "records":len(table.records),"joined_label_rows":sum(t.checks["joined_label_rows"] for t in tables),
        "global_unit":tables[0].checks["global_unit"],"panel_columns":columns,
        "panel_record_counts":[len(t.records) for t in tables]}
    table.notes.append({"kind":"stacked_panels","rows":list(range(table.header_start,table.header_end+1)),
                        "text":"Stacked identical year panels in left-to-right reading order", "source_columns":columns})
    table.issues.append(Issue("stacked_panels","Normalized repeated year panels into one table","info"))
    table.checks.update(verify_source_bindings(table,grid))
    if not table.checks["source_binding_exact"]:
        table.issues.append(Issue("source_binding_mismatch","Independent source-cell verification failed","error",table.checks["source_binding_errors"]))
    return table
