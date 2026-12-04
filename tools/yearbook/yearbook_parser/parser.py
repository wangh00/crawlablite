import fnmatch
import hashlib
import json
import re
from collections import Counter
from itertools import islice
from pathlib import Path

from .headers import STUB, LayoutAmbiguity, build_fields, detect_layout, finalize_field_names
from .model import Field, Issue, ParsedTable, Record, address
from .readers import read_workbook
from .special_cases import apply_special_cases
from .text import clean, indentation, is_blank, is_excel_error, is_identifier_header, is_metadata, is_note, is_number, join_fragments, join_hierarchy, split_unit, with_unit


RULE_KEYS = {"header_start", "header_end", "data_start", "data_end", "stub_columns",
             "column_paths", "column_units", "join_header_cells", "separate_header_cells",
             "continuation_rows", "group_rows", "keep_rows", "skip_rows", "flatten_row_groups", "number_duplicate_fields",
             "continuation_key_aliases"}


def load_rules(path=None):
    if not path:
        return {"defaults": {}, "tables": []}
    rules = json.loads(Path(path).read_text(encoding="utf-8-sig"))
    if not isinstance(rules,dict) or set(rules) - {"defaults", "tables"}:
        raise ValueError("Rules support only defaults and tables")
    if not isinstance(rules.get("defaults",{}),dict) or not isinstance(rules.get("tables",[]),list) or not all(isinstance(r,dict) for r in rules.get("tables",[])):
        raise ValueError("defaults must be an object; tables must be an array of objects")
    return {**rules,"_base_dir":str(Path(path).resolve().parent)}


def _rule_evidence(path, sheet, rule, base):
    required=rule.get("source_sha256")
    if required and hashlib.sha256(Path(path).read_bytes()).hexdigest()!=required:
        raise ValueError(f"Validated rule source hash changed: {Path(path).name}; revalidate instead of applying stale rules")
    evidence=rule.get("evidence",[])
    if evidence and not required:
        raise ValueError("Rules with evidence must pin source_sha256")
    verified=[]
    target_grid=None
    for item in evidence:
        source=(Path(base)/item["source"]).resolve()
        if hashlib.sha256(source.read_bytes()).hexdigest()!=item["sha256"]:
            raise ValueError(f"Rule evidence hash changed: {source.name}")
        if target_grid is None:
            target_grid=next(g for g in read_workbook(path) if g.name==sheet)
        source_grid=next(g for g in read_workbook(source) if g.name==item.get("sheet",sheet))
        target_start=detect_layout(target_grid,{})[2]
        source_start=detect_layout(source_grid,{})[2]
        from .model import colindex
        for left,right in item.get("numeric_columns",{}).items():
            a=[target_grid.value(r,colindex(left)) for r in range(target_start,target_grid.nrows)
               if is_number(target_grid.value(r,colindex(left)))]
            b=[source_grid.value(r,colindex(right)) for r in range(source_start,source_grid.nrows)
               if is_number(source_grid.value(r,colindex(right)))]
            if not a or a!=b:
                raise ValueError(f"Rule evidence numeric columns differ: {Path(path).name}!{left} / {source.name}!{right}")
        verified.append({**item,"source":str(source),"numeric_columns_verified":True})
    return verified


def options_for(path, sheet, rules):
    options = dict(rules.get("defaults", {}))
    for rule in rules.get("tables", []):
        if fnmatch.fnmatch(Path(path).name, rule.get("match", "*")) and fnmatch.fnmatch(sheet,rule.get("sheet","*")):
            evidence=_rule_evidence(path,sheet,rule,rules.get("_base_dir",Path(__file__).resolve().parents[1]))
            options.update({k:v for k,v in rule.items() if k not in {"match","sheet","source_sha256","evidence","reason"}})
            if evidence:
                options.setdefault("_rule_provenance",[]).append({"match":rule.get("match","*"),"reason":rule.get("reason",""),
                                                                "source_sha256":rule["source_sha256"],"evidence":evidence})
    unknown = set(options) - RULE_KEYS - {"_rule_provenance"}
    if unknown:
        raise ValueError(f"Unknown parser rules: {sorted(unknown)}")
    for key in ("number_duplicate_fields", "continuation_key_aliases"):
        if key in options and type(options[key]) is not bool:
            raise ValueError(f"{key} must be a boolean")
    for key in ("header_start", "header_end", "data_start", "data_end", "stub_columns"):
        if key in options and (type(options[key]) is not int or options[key] < 1):
            raise ValueError(f"{key} must be a positive integer (Excel coordinates are 1-based)")
    for key in ("continuation_rows", "group_rows", "keep_rows", "skip_rows"):
        if not all(type(r) is int and r > 0 for r in options.get(key,[])):
            raise ValueError(f"{key} must contain positive row numbers")
    row_sets = [set(options.get(key,[])) for key in ("continuation_rows","group_rows","keep_rows","skip_rows")]
    if any(a & b for i,a in enumerate(row_sets) for b in row_sets[i+1:]):
        raise ValueError("A row cannot have multiple conflicting rule actions")
    return options


def _continuation(grid, row, previous, label, col=0, value_index=None):
    if not previous or previous.source_row + len(previous.label_rows) != row + 1:
        return False
    raw = grid.value(row, col)
    if not isinstance(raw, str) or not raw[:1].isspace():
        return False
    prev = clean(previous.values[col if value_index is None else value_index])
    if not prev:
        return False
    if re.search(r"[A-Za-z]", prev + label):
        return len(label) <= 120 and bool(re.search(r"(?:\band|\bof|\bfor|\bthe|\bOther|\bSatellite|\bProgramme|,|-)\s*$",prev,re.I) or re.match(r"^(?:and|of|for|in|services|manufacturing)\b",label,re.I))
    if len(label) > 18:
        return False
    endings = ("及", "和", "与", "、", "用品", "技术", "及水", "设备", "录音")
    return len(prev) >= 8 and (prev.endswith(endings) or label in {"制造业","服务业","生产和供应业","成员组织","修理业","制作业","制鞋业","草制品业","运输设备制造业","设备制造业"})


def _group_row(grid, row, last, stub_count):
    label = clean(grid.value(row,0))
    if not label:
        return False
    current_indent = indentation(grid.cell(row,0))
    for next_row in range(row+1,min(last+1,row+5)):
        if all(is_blank(v) for v in grid.row(next_row)):
            continue
        if is_note(grid.value(next_row,0)):
            return False
        if clean(grid.value(next_row,0)) and indentation(grid.cell(next_row,0)) > current_indent:
            return True
        return False
    return False


def _section_context(grid, row):
    cells=[(c,clean(v)) for c,v in enumerate(grid.row(row)) if not is_blank(v)]
    if any(is_number(v) for v in grid.row(row)):
        return None
    cells=[(c,text) for c,text in cells if grid.merge(row,c)[0]==row and grid.merge(row,c)[2]==c]
    if len(cells)!=1 or not isinstance(grid.value(row,cells[0][0]),str):
        return None
    col,text=cells[0]
    patterns=[r"(?:国内生产总值)?按(?:19|20)\d{2}年(?:可比)?价格计算",
              r"Price Base Year\s*=\s*(?:19|20)\d{2}",
              r"(?:GDP\s+)?at\s+(?:19|20)\d{2}\s+(?:constant\s+)?prices?",
              r"Calculated at\s+(?:19|20)\d{2}\s+(?:constant\s+)?prices?"]
    if any(re.fullmatch(pattern,text,re.I) for pattern in patterns):
        return text,address(row,col)
    return None


def _infer_stub_columns(grid,start,end,data_start,data_end,descriptors=None):
    width=max((m[3] for m in grid.merges if start<=m[0]<=end and m[2]==0),default=1)
    if not (1<width<grid.ncols and any(isinstance(grid.value(r,c),str) and not is_blank(grid.value(r,c))
                                     for r in range(data_start,data_end+1) for c in range(1,width))):
        width=1
    numeric_rows=list(islice((r for r in range(data_start,data_end+1) if any(is_number(v) for v in grid.row(r)[1:])),50))
    if descriptors is None:descriptors=_descriptor_columns(grid,start,end,data_start,data_end)
    for col in range(width,grid.ncols-1):
        values=[grid.value(r,col) for r in numeric_rows if not is_blank(grid.value(r,col))]
        if col not in descriptors or not values:
            break
        width=col+1
    return width


def _descriptor_columns(grid,start,end,data_start,data_end):
    rows=list(islice((r for r in range(data_start,data_end+1) if any(is_number(v) for v in grid.row(r))),50))
    result=set()
    for col in range(1,grid.ncols):
        header=" ".join(clean(grid.value(r,col)) for r in range(start,end+1))
        if is_identifier_header(header):
            result.add(col)
            continue
        if not re.search(r"名称|分布|地区|国家|民族|代码|编码|类别|城市|行业|组别|Diseases|Distribution|Name\b|Country|Region|Category|Code\b|City\b|Sector\b|Industry\b|Group\b|Type\b",header,re.I):
            continue
        values=[grid.value(r,col) for r in rows if not is_blank(grid.value(r,col))]
        if values and all(isinstance(v,str) and re.search(r"[\u3400-\u9fffA-Za-z]{2,}",v) for v in values):
            result.add(col)
    return result


def _parse_grid(grid, source, digest, options):
    with grid.fixed_width():
        return _parse_grid_inner(grid,source,digest,options)


def _parse_grid_inner(grid, source, digest, options):
    issues = []
    notes = []
    start,end,data_start,data_end = detect_layout(grid,options)
    descriptors = _descriptor_columns(grid,start,end,data_start,data_end)
    if "stub_columns" not in options:
        width = _infer_stub_columns(grid,start,end,data_start,data_end,descriptors)
        if width>1:
            options = {**options,"stub_columns":width}
    options={**options,"_dimension_columns":descriptors}
    fields,global_unit = build_fields(grid,start,end,options,issues)
    stub_count = options.get("stub_columns",1)
    output_columns={f.source_col:i for i,f in enumerate(fields)}
    metric_columns={f.source_col for f in fields if not f.dimension}
    dimension_columns={f.source_col for f in fields if f.dimension}
    for provenance in options.get("_rule_provenance",[]):
        notes.append({"kind":"validated_rule","rows":[],"text":provenance["reason"],**provenance})
    for row in range(start):
        values = [clean(v) for v in grid.row(row) if not is_blank(v)]
        if values:
            notes.append({"kind":"preamble","rows":[row+1],"text":" ".join(values)})
    records = []
    groups = []
    source_cells = {}
    note_mode = False
    explicit_continuations = set(options.get("continuation_rows",[]))
    explicit_groups = set(options.get("group_rows",[]))
    keep_rows = set(options.get("keep_rows",[]))
    skipped = set(options.get("skip_rows",[]))
    header_labels = {clean(grid.value(r,0)) for r in range(start,end+1) if not is_blank(grid.value(r,0))}
    contexts={r:context for r in range(data_start,data_end+1) if (context:=_section_context(grid,r))}
    context_by_record=[]
    current_context=None
    for row in range(data_start,data_end+1):
        values = grid.row(row)
        if all(is_blank(v) for v in values):
            continue
        if row+1 in skipped:
            if any(not is_blank(v) for v in values[stub_count:]):
                issues.append(Issue("excluded_data", "Rule excludes populated source data", "review", [address(row,c) for c,v in enumerate(values) if not is_blank(v)]))
            notes.append({"kind":"excluded_by_rule","rows":[row+1],"text":" | ".join(clean(v) for v in values)})
            continue
        footer_note = (len(clean(values[0]))>50 and bool(re.match(r"^[a-z]\)\s",clean(values[0]),re.I))
                       and not any(not is_blank(v) for v in values[stub_count:])
                       and not any(is_number(v) for r in range(row+1,data_end+1) for v in grid.row(r)[stub_count:]))
        if (is_note(values[0]) or footer_note) and row+1 not in keep_rows:
            note_mode = True
        if note_mode:
            if any(is_number(v) for v in values[stub_count:]):
                issues.append(Issue("data_after_note", "Data found after notes; configure data_end/keep_rows", cells=[address(row,0)]))
                note_mode = False
            else:
                notes.append({"kind":"note","rows":[row+1],"text":" ".join(clean(v) for v in values if not is_blank(v))})
                continue
        if row in contexts:
            current_context=contexts[row]
            notes.append({"kind":"section_context","rows":[row+1],"text":current_context[0],"cells":[current_context[1]],
                          "covered_values":[{"cell":address(row,c),"value":v} for c,v in enumerate(values)
                                            if not is_blank(v) and address(row,c)!=current_context[1]]})
            continue
        label = clean(values[0])
        populated = any(not is_blank(values[c]) for c in metric_columns)
        if label in header_labels and populated and not any(is_number(v) for v in values[stub_count:]):
            issues.append(Issue("repeated_header", "Repeated header detected in data region", "info", [address(row,0)]))
            notes.append({"kind":"repeated_header","rows":[row+1],"text":" | ".join(clean(v) for v in values)})
            continue
        extra_labels = [c for c in sorted(dimension_columns) if c>0 and not is_blank(values[c])]
        if not populated and not label and len(extra_labels) == 1 and row+1 not in keep_rows:
            col = extra_labels[0]
            out_col = output_columns[col]
            fragment = clean(values[col])
            dimension_wrap = records and records[-1].source_row+len(records[-1].label_rows)==row+1 and records[-1].values[out_col] is not None and not is_note(fragment) and not is_metadata(fragment)
            if records and (dimension_wrap or row+1 in explicit_continuations or _continuation(grid,row,records[-1],fragment,col,out_col)):
                previous = records[-1]
                if re.search(r"(?:名称|Name)$",join_hierarchy(fields[out_col].path),re.I):
                    previous.values[out_col] = join_fragments(clean(previous.values[out_col]),fragment)
                else:
                    previous.values[out_col] = str(previous.values[out_col]).rstrip()+"\n"+fragment
                previous.label_rows.append(row+1)
                previous.cell_sources[out_col].append(address(row,col))
                notes.append({"kind":"joined_label","rows":[previous.source_row,row+1],"text":previous.values[out_col]})
                continue
            issues.append(Issue("ambiguous_dimension_row","Unattached descriptive-dimension row; no implicit forward fill",cells=[address(row,col)]))
        if not populated and label and row+1 not in keep_rows:
            continuation = row+1 in explicit_continuations or _continuation(grid,row,records[-1] if records else None,label)
            if continuation:
                if not records:
                    issues.append(Issue("orphan_continuation", "Continuation row has no preceding record", "error", [address(row,0)]))
                else:
                    previous = records[-1]
                    previous.values[0] = join_fragments(previous.values[0],label)
                    previous.label_rows.append(row+1)
                    previous.cell_sources[0].append(address(row,0))
                    previous.original_label = join_fragments(clean(previous.original_label),label)
                    notes.append({"kind":"joined_label","rows":[previous.source_row,row+1],"text":previous.values[0]})
                    continue
            if row+1 in explicit_groups or _group_row(grid,row,data_end,stub_count):
                indent = indentation(grid.cell(row,0))
                while groups and groups[-1][0] >= indent:
                    groups.pop()
                text,unit = split_unit(label)
                groups.append((indent,text,unit,row+1))
                notes.append({"kind":"row_group","rows":[row+1],"text":label})
                continue
        context_values = [clean(v) for v in values if not is_blank(v)]
        if not any(is_number(v) for v in values) and len(context_values) == 1 and re.match(r"^(?:按.*(?:计算|价格)|At .*prices|Calculated at)",context_values[0],re.I):
            notes.append({"kind":"section_context","rows":[row+1],"text":context_values[0]})
            issues.append(Issue("section_context", "Changing statistical basis must be modeled as a dimension", cells=[address(row,c) for c,v in enumerate(values) if not is_blank(v)]))
            continue
        if populated and not label and stub_count == 1:
            merge = grid.merge(row,0)
            if merge[0] < row and merge[2] == 0 and merge[3] == 1:
                label = clean(grid.value(merge[0],0))
            else:
                issues.append(Issue("missing_row_label", "Populated data row has no identifying label", cells=[address(row,0)]))
        indent = indentation(grid.cell(row,0))
        if groups and label and not is_blank(values[0]):
            while groups and groups[-1][0] >= indent:
                groups.pop()
        label_unit = split_unit(label)[1]
        if groups and options.get("flatten_row_groups",True):
            if not label_unit:
                inherited_unit = next((g[2] for g in reversed(groups) if g[2]),"")
                label = with_unit(label,inherited_unit)
            label = join_hierarchy([g[1] for g in groups] + [label])
        result = [None if is_blank(v) else v for v in values]
        if isinstance(values[0], str) or label and is_blank(values[0]):
            result[0] = label or None
        for col in sorted(dimension_columns-{0}):
            if isinstance(result[col],str):
                result[col] = clean(result[col])
            if result[col] is None:
                merge = grid.merge(row,col)
                if merge[0] < row and merge[2] == col and merge[3] == col+1:
                    result[col] = grid.value(merge[0],col)
        split_description = False
        if stub_count>1 and result[1] is None and isinstance(result[0],str):
            match=re.fullmatch(r"(第[一二三四五六七八九十百零〇两\d]+(?:类|章))(.+)",result[0])
            if match:
                result[0],result[1]=match[1],match[2].strip()
                split_description=True
        cell_sources=[]
        for f in fields:
            origin_row,origin_col=row,f.source_col
            if f.dimension and is_blank(values[f.source_col]) and result[f.source_col] is not None:
                merge=grid.merge(row,f.source_col)
                origin_row,origin_col=merge[0],merge[2]
            refs=[address(origin_row,origin_col)]
            if f.source_col==1 and split_description:
                refs=[address(row,0)]
            if f.source_col==0 and groups:
                refs=[address(g[3]-1,0) for g in groups]+refs
            cell_sources.append(refs)
        records.append(Record([result[f.source_col] for f in fields],row+1,[row+1],values[0],[g[1] for g in groups],cell_sources))
        context_by_record.append(current_context)
        for col in sorted(metric_columns):
            value = values[col]
            if not is_blank(value):
                source_cells[address(row,col)] = value
    mapped = {}
    for record in records:
        for output_col,field in enumerate(fields):
            if field.dimension:
                continue
            value = record.values[output_col]
            if value is not None:
                mapped[address(record.source_row-1,field.source_col)] = value
    all_data = {address(r,c):grid.value(r,c) for r in range(data_start,data_end+1)
                for c in metric_columns if not is_blank(grid.value(r,c))
                and r+1 not in skipped
                and not any(n["kind"] in {"note","repeated_header","section_context"} and r+1 in n["rows"] for n in notes)}
    mapping_ok = source_cells == mapped == all_data
    if not mapping_ok:
        issues.append(Issue("value_mapping_mismatch","Source/output cell mapping is not lossless","error",sorted(set(all_data)^set(mapped))[:20]))
    for m in grid.merges:
        if m[0] >= data_start and m[0] not in contexts and m[2] in metric_columns and not is_blank(grid.value(m[0],m[2])) and (m[1]-m[0])*(m[3]-m[2]) > 1:
            issues.append(Issue("merged_data","Merged numerical/text data requires explicit interpretation",cells=[address(m[0],m[2])]))
    if not records:
        issues.append(Issue("no_records","No data records extracted","error"))
    if contexts:
        position=stub_count
        refs=[context[1] for context in contexts.values()]
        fields.insert(position,Field(-1,"统计口径",["统计口径"],header_cells=refs,dimension=True,derived=True))
        for record,context in zip(records,context_by_record):
            record.values.insert(position,context[0] if context else None)
            record.cell_sources.insert(position,[context[1]] if context else [])
            if context is None:
                issues.append(Issue("missing_section_context","Data precedes the first explicit statistical basis",cells=[address(record.source_row-1,0)]))
        issues.append(Issue("section_context_dimension","Preserved changing statistical basis as an explicit dimension","info",refs))
    checks = {"source_nonempty_data_cells":len(source_cells),"output_nonempty_data_cells":len(mapped),
              "cell_mapping_exact":mapping_ok,"source_columns":grid.ncols,"output_columns":len(fields),
              "field_names_unique":len({f.name for f in fields})==len(fields),
              "discarded_blank_columns":[c for c in range(grid.ncols) if c not in {f.source_col for f in fields}],
              "records":len(records),"joined_label_rows":sum(len(r.label_rows)-1 for r in records),
              "global_unit":global_unit}
    table=ParsedTable(str(Path(source).resolve()),grid.name,clean(grid.value(0,0)),
                      start+1,end+1,data_start+1,data_end+1,fields,records,notes,issues,checks,digest)
    from .verify import verify_source_bindings
    table.checks.update(verify_source_bindings(table,grid))
    if not table.checks["source_binding_exact"]:
        table.issues.append(Issue("source_binding_mismatch","Independent source-cell verification failed","error",table.checks["source_binding_errors"]))
    return table


def parse_grid(grid, source, digest, options):
    with grid.fixed_width():
        return _parse_grid_pipeline(grid,source,digest,options)


def _parse_grid_pipeline(grid, source, digest, options):
    from .continuations import normalize_continuations
    from .panels import normalize_panels
    errors=[]
    for r in range(grid.nrows):
        for c in range(grid.ncols):
            cell=grid.cell(r,c)
            if cell.error:
                errors.append(address(r,c))
                if len(errors)>=20:break
        if len(errors)>=20:break
    if errors:
        table=ParsedTable(str(Path(source).resolve()),grid.name,clean(grid.value(0,0)),1,1,1,grid.nrows,
                          [],[],[],[Issue('source_excel_error','Source contains an Excel error','error',errors)],
                          {'source_error_rejected':True},digest)
        return finalize_field_names(table,options.get('number_duplicate_fields',False))
    try:
        table=normalize_continuations(grid,source,digest,options)
        if table is None:
            table=normalize_panels(grid,source,digest,options,_parse_grid)
        if table is None:
            table = _parse_grid(grid,source,digest,options)
    except LayoutAmbiguity as error:
        table=ParsedTable(str(Path(source).resolve()),grid.name,clean(grid.value(0,0)),1,1,1,grid.nrows,
                          [],[],[],[Issue('ambiguous_leading_empty_rows',str(error),'review',error.cells)],
                          {'layout_rejected':True},digest)
    # Keep the legacy metric-token policy on every path, but do not mistake
    # literal text in captions/identifiers for a typed Excel error cell.
    errors=[]
    for record in table.records:
        for field,value,refs in zip(table.fields,record.values,record.cell_sources):
            if not field.dimension and is_excel_error(value):
                errors.extend(refs)
    if errors:
        table.issues.append(Issue('source_excel_error','Source contains an Excel error','error',errors[:20]))
    table = apply_special_cases(table,options)
    return finalize_field_names(table,options.get("number_duplicate_fields",False))


def parse_workbook(path, rules=None, *, number_duplicate_fields=None):
    if number_duplicate_fields is not None and type(number_duplicate_fields) is not bool:
        raise ValueError("number_duplicate_fields must be a boolean")
    path = Path(path)
    rules = rules or load_rules()
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    tables = []
    for grid in read_workbook(path):
        options = options_for(path,grid.name,rules)
        if number_duplicate_fields is not None:
            options["number_duplicate_fields"] = number_duplicate_fields
        tables.append(parse_grid(grid,path,digest,options))
    return tables

