import re
from dataclasses import dataclass, field

from .model import Field, Issue, address, colindex
from .text import clean, indentation, is_blank, is_generic_unit, is_identifier_header, is_metadata, is_number, join_fragments, join_hierarchy, split_unit, unit_identity, unknown_scaled_units, with_unit


STUB = re.compile(r"^(?:指标|项目|项目名称|地区|年份|年份地区|年地区|国家|城市|省级区划名称|交易项目|行业|名称|类别|组别|年龄|矿产|产出投入|投入产出|债务类型|流域名称|民族|Ethnic\s*Minority|Region|Item|Indicator|Year|Country|City|Age|Sector|Transaction|Province)", re.I)
LEVEL_LABEL = re.compile(r"^(?:男|女|人口数|比重|占比|数量|总计|合计|小计|Male|Female|Total|Number|Share|Proportion|(?:19|20)\d{2})(?:\b|$|\s|\()", re.I)


class LayoutAmbiguity(ValueError):
    def __init__(self,cells):
        self.cells=cells
        super().__init__('首条空值对象行与表头边界不明确，请核对表头或增加表头与数据之间的空白分隔行')


def _leading_missing_start(grid,start,numeric_row,options):
    """Do not silently consume missing observations while seeking a number.

    A placeholder, explicit metric units or a header/body style boundary can
    corroborate the start. Otherwise return a review, not a guessed header.
    """
    stubs=options.get('stub_columns',1)
    if 'stub_columns' not in options:
        while stubs<grid.ncols-1 and (STUB.fullmatch(clean(grid.value(start,stubs)))
                                      or is_identifier_header(grid.value(start,stubs))):
            stubs+=1
    columns=[c for c in range(stubs,grid.ncols)
             if any(not is_blank(grid.value(r,c)) for r in range(start,numeric_row+1))]
    markers={'—','–','-','－','--','...','…','..'}
    first=numeric_row
    for r in range(numeric_row-1,start,-1):
        label=clean(grid.value(r,0))
        if (not label or STUB.fullmatch(label) or is_identifier_header(label) or is_metadata(label)
                or not columns or not all(is_blank(grid.value(r,c)) or clean(grid.value(r,c)) in markers for c in columns)):
            break
        first=r
    if first==numeric_row:
        return numeric_row
    refs=[address(r,0) for r in range(first,numeric_row)]
    crossing=any(r0<first<r1 and not is_blank(grid.value(r0,c0)) for r0,r1,c0,c1 in grid.merges)
    units=all(any(split_unit(clean(grid.value(r,c)))[1] for r in range(start,first)) for c in columns)
    placeholder=any(not is_blank(grid.value(r,c)) for r in range(first,numeric_row) for c in columns)
    styled=(grid.cell(start,0).bold and not grid.cell(first,0).bold
            and all(grid.cell(r,0).bold==grid.cell(numeric_row,0).bold
                    and indentation(grid.cell(r,0))==indentation(grid.cell(numeric_row,0))
                    for r in range(first,numeric_row)))
    primary_header=grid.value(start,0)
    if crossing or not (STUB.fullmatch(clean(primary_header)) or is_identifier_header(primary_header)) or not (units or placeholder or styled):
        raise LayoutAmbiguity(refs)
    return first


def detect_layout(grid, options):
    if not grid.nrows or grid.ncols < 2:
        raise ValueError("No rectangular table with at least two columns")
    first = 0
    row0 = [clean(v) for v in grid.row(0) if not is_blank(v)]
    if len(row0) == 1 and (re.match(r"^(?:\d+[-－]\d+|附录)", row0[0]) or grid.merge(0,0)[3] == grid.ncols):
        first = 1
    if "header_start" in options:
        start = options["header_start"] - 1
    else:
        start = None
        for row in range(first, min(grid.nrows, 40)):
            nonempty = [v for v in grid.row(row) if not is_blank(v)]
            if not nonempty:
                continue
            if len(nonempty) == 1 and is_metadata(nonempty[0]):
                continue
            if len(nonempty) > 1 or STUB.match(clean(grid.value(row,0))) or any(not is_blank(v) for v in grid.row(row)[1:]):
                start = row
                break
        if start is None:
            raise ValueError("Header start not found; set header_start in rules")
    numeric_row = None
    for row in range(start + 1, grid.nrows):
        first_value = grid.value(row, 0)
        numeric = [v for v in grid.row(row)[1:] if is_number(v)]
        if not numeric or is_blank(first_value):
            continue
        if isinstance(first_value, str) and STUB.fullmatch(clean(first_value)):
            continue
        numeric_row = row
        break
    if "data_start" in options:
        data_start = options["data_start"] - 1
        end = options.get("header_end", data_start) - 1
    elif numeric_row is not None:
        gap = None
        for row in range(start + 1, numeric_row):
            if all(is_blank(v) for v in grid.row(row)):
                crossing = any(m[0] <= row < m[1] and m[0] >= start and not is_blank(grid.value(m[0],m[2])) for m in grid.merges)
                if not crossing:
                    gap = row
                    break
        if gap is not None:
            end = gap - 1
            data_start = gap + 1
        else:
            data_start = (_leading_missing_start(grid,start,numeric_row,options)
                          if 'header_end' not in options else numeric_row)
            end = data_start - 1
    else:
        raise ValueError("Numeric data region not found; set data_start/data_end in rules")
    if "header_end" in options:
        end = options["header_end"] - 1
    data_end = options.get("data_end", grid.nrows) - 1
    if not 0 <= start <= end < data_start <= data_end < grid.nrows:
        raise ValueError(f"Invalid layout boundaries: {start+1}, {end+1}, {data_start+1}, {data_end+1}")
    return start, end, data_start, data_end


@dataclass
class Node:
    row: int
    col: int
    end_col: int
    text: str
    refs: list[str]
    last_row: int
    unit: str = ""
    unit_ref: str = ""
    span_end: int = 0
    parent: object = None
    span_start: int = -1
    forced_end: int = 0
    merge_bottom: int = -1


def _level_word(text):
    return bool(LEVEL_LABEL.match(text))


def _repeated_subheader_groups(metrics, issues):
    """Recover unmerged repeated blocks, including their aggregate column.

    A block must contain a different aggregate caption followed by at least
    two distinct, exactly repeated subcaptions. Multiple nodes in one column
    (already explicit levels), numerical years and marker-only columns are
    deliberately excluded rather than guessed from arithmetic alone.
    """
    nodes = sorted((n for n in metrics if n.text), key=lambda n:n.col)
    if len({n.col for n in nodes}) != len(nodes):
        return
    if not nodes or any(b.col != a.col+1 for a,b in zip(nodes,nodes[1:])):
        return
    for period in range(3,len(nodes)//2+1):
        if len(nodes)%period:
            continue
        blocks = [nodes[i:i+period] for i in range(0,len(nodes),period)]
        signature = [n.text.casefold() for n in blocks[0][1:]]
        if len(set(signature))<2 or any(re.fullmatch(r"(?:19|20)\d{2}",s) for s in signature):
            continue
        if len({block[0].text.casefold() for block in blocks}) != len(blocks):
            continue
        if any([n.text.casefold() for n in block[1:]] != signature for block in blocks[1:]):
            continue
        for block in blocks:
            root = block[0]
            root.parent = None
            root.span_end = block[-1].end_col
            for node in block[1:]:
                if node.parent is None or not root.col <= node.parent.col < root.span_end:
                    node.parent = root
                node.span_end = min(node.span_end,root.span_end)
        issues.append(Issue("repeated_subheader_groups", "Recovered aggregate/child groups from repeated subheader blocks", "info",
                            [ref for block in blocks for node in block for ref in node.refs]))
        return


def _resolve_units(candidates, issues, conflict_code):
    candidates = list(dict.fromkeys((unit, ref) for unit, ref in candidates if unit))
    if not candidates:
        return "", ""
    concrete = [(unit, ref) for unit, ref in candidates if not is_generic_unit(unit)]
    if not concrete:
        return candidates[0]
    selected = next((item for item in concrete if re.search(r"[\u3400-\u9fff]", item[0])), concrete[0])
    refs = list(dict.fromkeys(ref for _, ref in candidates))
    if len({unit_identity(unit) for unit, _ in concrete}) > 1:
        issues.append(Issue(conflict_code, "Conflicting units in the same scope: " + " / ".join(unit for unit, _ in concrete), cells=refs))
    elif len({unit for unit, _ in concrete}) > 1:
        issues.append(Issue("unit_alias", "Equivalent bilingual units resolved as " + selected[0], "info", refs))
    if len(concrete) < len(candidates):
        issue = Issue("unit_placeholder", "Bare unit/units label does not override explicit unit " + selected[0], "info", refs)
        if issue not in issues:
            issues.append(issue)
    return selected


def _paired_ratio_groups(metrics, issues):
    """Aggregate/rate pairs in a repeated bilingual continuation header band."""
    groups = {}
    for node in metrics:
        if node.parent and node.text:
            groups.setdefault((id(node.parent), node.row), []).append(node)
    for nodes in groups.values():
        nodes.sort(key=lambda n:n.col)
        if len(nodes)<4 or len(nodes)%2 or any(b.col!=a.col+1 for a,b in zip(nodes,nodes[1:])):
            continue
        pairs=[nodes[i:i+2] for i in range(0,len(nodes),2)]
        if len({pair[1].text.casefold() for pair in pairs})!=1 or len({pair[0].text for pair in pairs})!=len(pairs):
            continue
        if not all(a.unit and a.unit not in {"%","‰"} and b.unit in {"%","‰"}
                   and re.search(r"增速|增长率|\bGrowth\s+Rate\b",b.text,re.I) for a,b in pairs):
            continue
        for aggregate,ratio in pairs:
            aggregate.span_end=ratio.end_col
            ratio.parent=aggregate
        issues.append(Issue("paired_ratio_headers","Bound repeated growth-rate columns to their preceding aggregate captions",
                            "info",[ref for pair in pairs for node in pair for ref in node.refs]))


def build_fields(grid, start, end, options, issues):
    stub_count = options.get("stub_columns", 1)
    if not isinstance(stub_count, int) or not 1 <= stub_count < grid.ncols:
        raise ValueError("stub_columns must be between 1 and number of columns minus one")
    bilingual = options.get("_continuation_headers", False)
    def caption(value, ref):
        if bilingual:
            from .continuation_units import caption as extract
            label, unit, _ = extract(value, ref, issues)
            return label, unit
        return split_unit(clean(value))
    global_unit,global_ref = options.get("_global_unit", ("",""))
    global_candidates = [(global_unit, global_ref)] if global_unit else []
    for row in range(start):
        for col in range(grid.ncols):
            label, unit = split_unit(clean(grid.value(row,col)))
            if unit and not label:
                global_candidates.append((unit, address(row,col)))
    global_unit, global_ref = _resolve_units(global_candidates, issues, "conflicting_global_units")
    raw = []
    unit_cells = []
    for row in range(start, end + 1):
        for col in range(grid.ncols):
            value = grid.value(row, col)
            if is_blank(value):
                continue
            label, unit = caption(value, address(row,col))
            if row > start and re.fullmatch(r"(?:[千百十万亿]*)(?:元|美元|港元|澳门元|欧元|新台币|人|户|个|件|次|起|吨|公里|公顷|亩|平方米|立方米|千瓦时|小时|摄氏度|%|‰)", label):
                label, unit = "", label
            elif row > start and label == "人民币":
                label, unit = "", label
            merge = grid.merge(row,col)
            if merge[:1] != (row,) or merge[2] != col:
                continue
            if not label and unit:
                unit_cells.append((row,col,unit,address(row,col),merge[3]))
            else:
                raw.append(Node(row,col,merge[3],label,[address(row,col)],row,unit,address(row,col) if unit else "",
                                merge_bottom=merge[1]-1 if merge[1]>row+1 else -1))
    force_join = [set(pair) for pair in options.get("join_header_cells", [])]
    force_separate = [set(pair) for pair in options.get("separate_header_cells", [])]
    nodes = []
    for col in range(grid.ncols):
        for node in sorted((n for n in raw if n.col == col), key=lambda n:n.row):
            previous = next((n for n in reversed(nodes) if n.col == col), None)
            pair = set(previous.refs + node.refs) if previous else set()
            english_continuation = bool(re.match(r"^(?:for|and|of|in|over|per|to|at|by|with)\b", node.text, re.I))
            caption_continuation = bool(re.match(r"^(?:或|的|及|与)",node.text))
            same_width = previous and (previous.end_col == node.end_col or
                                       grid.merge(previous.last_row,previous.col)[3] == node.end_col)
            date_wrap = previous and re.fullmatch(r"(?:Jan|Feb|Mar|Apr|May|Jun|June|Jul|July|Aug|Sep|Sept|Oct|Nov|Dec)\.?\s*\d{1,2}\s*,?",previous.text,re.I) and re.fullmatch(r"(?:19|20)\d{2}",node.text)
            # "合计" can finish a wrapped label or be a true child alongside
            # sibling branches. Only siblings inside the preceding caption's
            # inferred span distinguish the latter (unrelated columns do not).
            branch_level = False
            if previous and LEVEL_LABEL.fullmatch(node.text):
                bound = max(previous.end_col,min((n.col for n in raw if n.row==previous.row and n.col>previous.col),default=grid.ncols))
                branch_level = any(n.row==node.row and node.col<n.col<bound for n in raw)
            narrow_wrap = previous and same_width and not branch_level and node.end_col-node.col == 1 and not re.fullmatch(r"(?:19|20)\d{2}(?:年)?",node.text) and not re.fullmatch(r"(?:19|20)\d{2}(?:年)?",previous.text)
            can_join = previous and (same_width or english_continuation or caption_continuation) and (narrow_wrap or not _level_word(node.text))
            if previous and previous.unit and previous.end_col>node.end_col and any(
                    n.row==node.row and node.col<n.col<previous.end_col for n in raw):
                # "In-house" can start a child under a completed percentage
                # group. A preposition alone must not consume a branch.
                can_join = False
            if date_wrap:
                can_join = True
            if any(p <= pair for p in force_separate):
                can_join = False
            if any(p <= pair for p in force_join):
                can_join = True
            if can_join:
                previous.text = join_fragments(previous.text, node.text)
                previous.refs.extend(node.refs)
                previous.last_row = node.row
                previous.merge_bottom = max(previous.merge_bottom,node.merge_bottom)
                if node.unit:
                    previous.unit, previous.unit_ref = _resolve_units(
                        [(previous.unit, previous.unit_ref), (node.unit, node.unit_ref)], issues, "conflicting_column_units")
            else:
                nodes.append(node)
    for node in nodes:
        label,unit = split_unit(node.text)
        if unit:
            node.text = label
            node.unit, node.unit_ref = _resolve_units(
                [(node.unit, node.unit_ref), (unit, node.refs[-1])], issues, "conflicting_column_units")
        if not node.unit and re.search(r"百分比|\b(?:in|as)\s+(?:percentage|percent)\b|\bAs\s*%",node.text,re.I):
            node.unit,node.unit_ref="%",node.refs[0]
            issues.append(Issue("unit_in_caption","Recognized an explicit percent unit written in words","info",node.refs))
        if unknown_scaled_units(node.text):
            issues.append(Issue("unrecognized_scaled_unit", "A scale-like parenthesis is not a recognized unit; wording retained for review", cells=node.refs))
    for row,col,unit,ref,unit_end in unit_cells:
        owners = [n for n in nodes if n.col == col and n.row < row]
        if owners:
            owner = max(owners, key=lambda n:n.row)
            if unit == "人民币" and owner.unit:
                owner.unit, owner.unit_ref = owner.unit + unit, ref
            else:
                owner.unit, owner.unit_ref = _resolve_units(
                    [(owner.unit, owner.unit_ref), (unit, ref)], issues, "conflicting_column_units")
            owner.refs.append(ref)
        else:
            nodes.append(Node(row,col,unit_end,"",[ref],row,unit,ref))
    # Descriptive dimensions can sit beside measures and still belong to a
    # grouped caption (e.g. Cases-Disease / Deaths-Disease). Keep them in the
    # header graph; only the leading row-identifier column stays outside it.
    metrics = [n for n in nodes if n.col >= (stub_count if bilingual else 1)]
    # Repeated year sequences identify groups whose unmerged caption is centered.
    for row in range(start+1,end+1):
        leaves = sorted([n for n in metrics if n.row==row],key=lambda n:n.col)
        if not leaves or not all(re.fullmatch(r"(?:19|20)\d{2}",n.text) for n in leaves):
            continue
        labels = [n.text for n in leaves]
        for period in range(2,len(labels)//2+1):
            if len(labels)%period or labels != labels[:period]*(len(labels)//period):
                continue
            groups = sorted([n for n in metrics if n.row<row and n.text and n.last_row<row],key=lambda n:n.col)
            if len({n.row for n in groups})==1 and len(groups)==len(labels)//period and all(leaves[i*period].col<=n.col<=leaves[(i+1)*period-1].col for i,n in enumerate(groups)):
                for i,n in enumerate(groups):
                    n.span_start=leaves[i*period].col
                    n.forced_end=leaves[(i+1)*period-1].col+1
            break
    for node in sorted(metrics, key=lambda n:(n.row,n.col)):
        if node.span_start<0:
            node.span_start=node.col
        peers = [n.col for n in metrics if n.row == node.row and n.col > node.col]
        node.span_end = max(node.end_col, min(peers,default=grid.ncols))
        if len([n for n in metrics if n.row==node.row])==1 and any(n.row<=node.last_row and n.row>node.row and n.col<node.col for n in metrics):
            node.span_end=node.end_col
        if node.forced_end:
            node.span_end=node.forced_end
        ancestors = [n for n in metrics if n.row < node.row and n.span_start <= node.col < n.span_end]
        if ancestors:
            node.parent = max(ancestors, key=lambda n:(n.row,n.col))
            node.span_end = min(node.span_end, node.parent.span_end)
            # Three or more vertically aligned "of which" captions within
            # the same aggregate establish a sibling band. Shorter marked
            # captions can start a row lower, but are not children of the
            # preceding tall caption. Isolated nested subtotals stay intact.
            aligned = [n for n in metrics if n.row==node.row and n.text.startswith("#") and
                       n.end_col==n.col+1 and n.merge_bottom==end and
                       node.parent.span_start<=n.col<node.parent.span_end]
            if node.text.startswith("#") and node.end_col == node.col+1 and node.merge_bottom == end and len(aligned)>=3:
                if node.span_end>node.end_col:
                    issues.append(Issue("aligned_header_siblings", "Kept lower-aligned marked captions in the same sibling band", "info", node.refs))
                node.span_end = node.end_col
    _repeated_subheader_groups(metrics,issues)
    if bilingual:
        _paired_ratio_groups(metrics,issues)
    fields = []
    paths = options.get("column_paths", {})
    units = options.get("column_units", {})
    for mapping in (paths,units):
        if not isinstance(mapping,dict) or any(colindex(key) >= grid.ncols for key in mapping):
            raise ValueError("column_paths/column_units must use existing Excel column letters")
    if not all(isinstance(unit,str) for unit in units.values()):
        raise ValueError("column_units values must be strings (empty string explicitly removes an inherited unit)")
    for col in range(grid.ncols):
        dim = col < stub_count or col in options.get("_dimension_columns", ())
        if not dim and all(is_blank(grid.value(r,col)) for r in range(grid.nrows)):
            continue
        column_nodes = sorted((n for n in nodes if n.col == col), key=lambda n:n.row)
        leaf = column_nodes[-1] if column_nodes else None
        annotation = False
        if leaf is None and not dim:
            covering = [n for n in metrics if n.span_start <= col < n.span_end]
            if covering:
                leaf = max(covering,key=lambda n:(n.row,n.col))
                values = [clean(grid.value(r,col)) for r in range(end+1,grid.nrows) if not is_blank(grid.value(r,col))]
                annotation = bool(values) and all(v.lower() in {"r","p","e","b","f","*","**","†","‡","#","@"} for v in values)
        chain = []
        while leaf:
            chain.append(leaf)
            leaf = leaf.parent
        chain.reverse()
        path = [n.text for n in chain if n.text]
        refs = [ref for n in chain for ref in n.refs]
        if annotation:
            path.append("标记")
            issues.append(Issue("annotation_column", "Preserved a separate footnote/status marker column", "info", refs))
        explicit = [(n.unit, n.unit_ref) for n in chain if n.unit and not is_generic_unit(n.unit)]
        generic = [(n.unit, n.unit_ref) for n in chain if is_generic_unit(n.unit)]
        default_unit = options.get("_column_default_units", {}).get(col, (global_unit, global_ref))
        unit, unit_ref = explicit[-1] if explicit else (default_unit if not dim else ("", ""))
        if generic:
            unit, unit_ref = _resolve_units([(unit, unit_ref)] + generic, issues, "conflicting_column_units")
        column_name = _colname(col)
        if column_name in paths:
            path = paths[column_name]
            if not isinstance(path, list) or not path or not all(isinstance(p,str) and p for p in path):
                raise ValueError(f"column_paths.{column_name} must be a nonempty string array")
        if column_name in units:
            unit, unit_ref = str(units[column_name]), "rule"
        if is_generic_unit(unit):
            issues.append(Issue("unspecified_unit", "Only a generic unit/units label is available; no measurement unit was guessed",
                                "info" if dim else "review", [unit_ref]))
            unit, unit_ref = "", ""
        if annotation:
            if unit and len(path)>1:
                path[-2]=with_unit(path[-2],unit)
            unit,unit_ref = "",""
        if not path:
            path = ["指标" if dim else f"未识别列{column_name}"]
            if not dim:
                issues.append(Issue("missing_header", "Source data column has no header", cells=[f"{column_name}{start+1}"]))
        if dim:
            path = [p.replace("年份地区","年份/地区").replace("产出投入","投入/产出") for p in path]
            if stub_count > 1 and not column_nodes:
                path = ["名称" if col else "编码"]
        ratio_caption = re.search(r"(?:比重|占比|百分比)|\b(?:Proportion|Percentage)\b|\bAs\s*%",path[-1],re.I)
        if not dim and not annotation and ratio_caption:
            if not unit:
                issues.append(Issue("missing_ratio_unit", "Retained a unitless source field without guessing its scale", "info", refs))
            elif not re.search(r"[%‰]|percent",unit,re.I) and "=" not in unit:
                issues.append(Issue("unit_semantics_conflict", "Ratio field would inherit a non-ratio unit; configure column_units", cells=refs))
        name = with_unit(join_hierarchy(path),unit)
        fields.append(Field(col,name,path,unit,unit_ref,refs,dim))
    return fields, global_unit


def finalize_field_names(table, number_duplicates=False):
    """Keep positional columns; optionally number only repeated full names.

    Run once on the completed table, after panel stacking and insertion of
    derived dimensions. Paths, units, source columns and record values never
    change. Reserve literal source names to avoid generated-name collisions.
    """
    if type(number_duplicates) is not bool:
        raise ValueError("number_duplicate_fields must be a boolean")
    groups = {}
    for field in table.fields:
        groups.setdefault(field.name,[]).append(field)
    reserved = set(groups)
    repeated = [fields for fields in groups.values() if len(fields)>1]
    for fields in repeated:
        original = fields[0].name
        counter = 1
        if number_duplicates:
            for field in fields:
                while True:
                    candidate = with_unit(join_hierarchy(field.path)+f"[{counter}]",field.unit)
                    counter += 1
                    if candidate not in reserved:
                        break
                field.name = candidate
                reserved.add(candidate)
        action = "Numbered" if number_duplicates else "Preserved"
        table.issues.append(Issue("duplicate_field",f"{action} repeated source fields in column order: {original}",
                                  "info",[ref for field in fields for ref in field.header_cells]))
    table.checks["duplicate_field_policy"] = "number" if number_duplicates else "preserve"
    table.checks["duplicate_field_groups"] = len(repeated)
    table.checks["field_names_unique"] = len({f.name for f in table.fields})==len(table.fields)
    return table


def _colname(col):
    from .model import colname
    return colname(col)

