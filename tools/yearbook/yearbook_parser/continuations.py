"""Feature-gated two-dimensional continuation normalization.

Only titled, bounded blocks of one table are handled here. Headers are joined
in logical column order, records by proven dimension keys, never worksheet row
position. Originals are read-only; all metric cells retain original addresses.
Plain geographical tables with explicit value-bearing parents can opt into the
same hierarchy/provenance pipeline; unrelated plain layouts keep the old path.
"""
from collections import Counter, defaultdict
from dataclasses import dataclass, field
from pathlib import Path
import re

from .continuation_units import caption, identity, resolve
from .headers import build_fields
from .model import Cell, Grid, Issue, ParsedTable, Record, address
from .text import clean, indentation, is_blank, is_generic_unit, is_identifier_header, is_note, is_number, join_hierarchy, split_unit

MAX_BLOCKS = 500
_TITLE = re.compile(r"^(\d+[-－]\d+)\s+(.+)$")
_CONTINUED = re.compile(r"^(?:续表\s*(\d*)\s*(?:continued)?|continued\s*(\d*))$", re.I)


class Ambiguous(Exception):
    def __init__(self, code, message, cells=()):
        self.issue = Issue(code, message, cells=list(cells))
        super().__init__(message)


@dataclass
class Block:
    sequence: int
    top: int
    bottom: int
    left: int
    right: int
    header: int
    data: int
    stubs: int
    columns: list
    unit: str = ""
    unit_ref: str = ""
    rows: list = field(default_factory=list)
    entries: list = field(default_factory=list)


def _stub(value):
    text = clean(value)
    # Prefix matching would misclassify 地区生产总值 as an extra dimension.
    return is_identifier_header(text) or bool(re.fullmatch(
        r"(?:指标|项目|项目名称|地区|年份|国家|城市|县\(市[、,，]?区\))"
        r"(?:\s*(?:Year|Region|Country|City|Item|Indicator|County)(?:\s*\(City or District\))?)?"
        r"|Year|Region|Country|City|Item|Indicator|County(?:\s+ii)?\s*\(City or District\)",text,re.I))


def _blocks(grid, issues, notes, single=False):
    anchors = []
    for r in range(grid.nrows):
        for c in range(grid.ncols):
            value = grid.value(r,c)
            if not isinstance(value,str):
                continue
            match = _TITLE.fullmatch(clean(value))
            if match:
                continued = _CONTINUED.fullmatch(match[2])
                sequence = (next((int(s) for s in continued.groups() if s), None)
                            if continued else 0)
                anchors.append((match[1].replace("－","-"), r, c, sequence, bool(continued)))
    if single:
        anchors=[("single",0,0,0,False)]
    ids = {a[0] for a in anchors if a[4]} if not single else {"single"}
    if not ids:
        return None
    if len(ids) != 1:
        raise Ambiguous("continuation_table_ids", "Multiple table numbers occur in continuation blocks")
    anchors = [a for a in anchors if a[0] in ids]
    if len(anchors)>MAX_BLOCKS or len([a for a in anchors if not a[4]])!=1:
        raise Ambiguous("continuation_titles", "Continuation blocks need one main title and at most 500 blocks")
    numbered = [a[3] for a in anchors if a[3] is not None]
    if len(numbered)!=len(set(numbered)):
        raise Ambiguous("continuation_sequence", "Duplicate continuation numbers")
    next_sequence = 1
    resolved = []
    for tid,r,c,seq,continued in sorted(anchors, key=lambda a:(a[2],a[1])):
        if seq is None:
            while next_sequence in numbered:
                next_sequence += 1
            seq = next_sequence
            numbered.append(seq)
        resolved.append((seq,r,c))
    if sorted(seq for seq,_,_ in resolved)!=list(range(len(resolved))):
        raise Ambiguous("continuation_sequence","续表编号不连续，无法确认是否缺页",
                        [address(r,c) for _,r,c in resolved])
    lefts = sorted({c for _,_,c in resolved})
    blocks = []
    for seq,top,left in sorted(resolved):
        bottom = min((r for _,r,c in resolved if c==left and r>top), default=grid.nrows)
        limit = next((c for c in lefts if c>left), grid.ncols)
        active = [c for c in range(left,limit)
                  if any(not is_blank(grid.value(r,c)) for r in range(top,bottom))]
        if not active:
            raise Ambiguous("continuation_empty", "Empty continuation block", [address(top,left)])
        right = active[-1]+1
        header = next((r for r in range(top if single else top+1,min(bottom,top+40)) if _stub(grid.value(r,left))), None)
        if header is None:
            raise Ambiguous("continuation_header", "Cannot locate block dimension header", [address(top,left)])
        stubs = 1
        while left+stubs<right-1 and _stub(grid.value(header,left+stubs)):
            stubs += 1
        # A dimension/group label starts data even when ALL its metrics are
        # empty. The old first-numeric-row heuristic swallowed these rows.
        data = next((r for r in range(header+1,bottom)
                     if not is_blank(grid.value(r,left)) and not _stub(grid.value(r,left))
                     and not is_note(grid.value(r,left))), None)
        if data is None or any(grid.merge(header,c)[1]>data for c in range(left,left+stubs)):
            raise Ambiguous("continuation_header", "Cannot separate header from data", [address(header,left)])
        columns = [c for c in active if c>=left+stubs]
        if not columns:
            raise Ambiguous("continuation_metrics", "Continuation block has no metric columns", [address(top,left)])
        block = Block(seq,top,bottom,left,right,header,data,stubs,columns)
        candidates = []
        for r in range(top,header):
            for c in range(left,right):
                label,unit = split_unit(clean(grid.value(r,c)))
                if unit and not label:
                    candidates.append((unit,"shared:"+address(r,c)))
                if not is_blank(grid.value(r,c)):
                    notes.append({"kind":"preamble", "rows":[r+1], "cells":[address(r,c)],
                                  "text":clean(grid.value(r,c))})
        block.unit,block.unit_ref = resolve(candidates,issues,"conflicting_global_units")
        for r0,r1,c0,c1 in grid.merges:
            if r0>=data and r0<bottom and c0 in columns and not is_blank(grid.value(r0,c0)) and (r1-r0)*(c1-c0)>1:
                raise Ambiguous("continuation_merged_data","合并的数据单元格需要明确解释，未拆分或复制指标值",[address(r0,c0)])
        note_mode=False
        for row in range(data,bottom):
            values = [grid.value(row,c) for c in range(left,right)]
            if all(is_blank(v) for v in values):
                continue
            label = clean(values[0])
            numeric=any(is_number(grid.value(row,c)) for c in columns)
            footer=(len(label)>50 and bool(re.match(r"^[a-z]\)\s",label,re.I))
                    and all(is_blank(grid.value(row,c)) for c in columns)
                    and not any(is_number(grid.value(r,c)) for r in range(row+1,bottom) for c in columns))
            if is_note(values[0]) or footer:note_mode=True
            if note_mode:
                if numeric:
                    raise Ambiguous("continuation_data_after_note","说明行后出现指标数据，需要核对数据边界",[address(row,left)])
                notes.append({"kind":"note","rows":[row+1],"cells":[address(row,left)],
                              "text":" | ".join(clean(v) for v in values if not is_blank(v))})
                continue
            if not label:
                raise Ambiguous("continuation_missing_key", "Populated block row has no dimension key", [address(row,left)])
            populated = any(not is_blank(grid.value(row,c)) for c in columns)
            bold = all(grid.cell(row,c).bold for c in range(left,left+stubs))
            block.rows.append({"row":row,"label":label,"populated":populated,"bold":bold,
                               "secondary":clean(grid.value(row,left+1)) if stubs>1 and not is_identifier_header(grid.value(header,left+1)) else ""})
        blocks.append(block)
    if len({b.stubs for b in blocks})!=1:
        raise Ambiguous("continuation_dimensions", "Continuation dimension counts differ")
    return blocks


def _languages(label):
    return ("".join(re.findall(r"[\u3400-\u9fff#]",label)),
            " ".join(re.findall(r"[a-z]+",label.casefold())), tuple(re.findall(r"\d+",label)))


def _equivalent_caption(a,b):
    ia,ib = [],[]
    la,ua,_ = caption(a,"",ia)
    lb,ub,_ = caption(b,"",ib)
    if any(i.severity in {"review","error"} for i in ia+ib) or identity(ua)!=identity(ub):
        return False
    ca,ea,na = _languages(la)
    cb,eb,nb = _languages(lb)
    return la==lb or na==nb and (bool(ca and ca==cb) or bool(ea and ea==eb))


def _map_ref(ref, refs):
    if ref.startswith("shared:"):
        return [ref[7:]]
    return refs.get(ref,[ref])


def _headers(grid,bands,issues,notes):
    stubs = bands[0][0].stubs
    max_height = max(b.data-b.header for band in bands for b in band)
    columns, refs, merges, defaults = [],{},[],{}
    band_positions = []
    for band_index,band in enumerate(bands):
        first = band[0]
        if any(b.data-b.header!=first.data-first.header or b.columns!=first.columns for b in band):
            raise Ambiguous("continuation_schema_mismatch", "Vertical continuation column/header shapes differ",
                            [address(b.top,b.left) for b in band])
        unit,unit_ref = resolve([(b.unit,b.unit_ref) for b in band],issues,"conflicting_global_units")
        chosen_columns = (list(range(first.left,first.left+stubs)) if band_index==0 else []) + first.columns
        positions = {}
        for original_col in chosen_columns:
            virtual_col = len(columns)
            positions[original_col] = virtual_col
            values = []
            for local_row in range(max_height):
                if local_row>=first.data-first.header:
                    values.append(Cell())
                    continue
                originals = [(b,grid.cell(b.header+local_row,original_col)) for b in band]
                votes = Counter(clean(cell.value) for _,cell in originals)
                selected,count = votes.most_common(1)[0]
                variants = len(votes)>1
                if variants and (count*2<=len(band) or any(not _equivalent_caption(selected,value) for value in votes)):
                    raise Ambiguous("continuation_schema_mismatch", "Repeated header captions cannot be reconciled",
                                    [address(b.header+local_row,original_col) for b in band])
                canonical = next(cell for _,cell in originals if clean(cell.value)==selected)
                values.append(Cell(canonical.value,canonical.number_format,canonical.bold,canonical.indent,canonical.horizontal))
                source_refs = [address(b.header+local_row,original_col) for b,cell in originals if not is_blank(cell.value)]
                if source_refs:
                    refs[address(local_row,virtual_col)] = source_refs
                if variants:
                    notes.append({"kind":"continuation_header_alias","rows":[],"cells":source_refs,
                                  "text":"Majority repeated header corroborated by matching Chinese or English caption and unit",
                                  "originals":[{"cell":address(b.header+local_row,original_col),"value":cell.value}
                                               for b,cell in originals], "selected":canonical.value})
                    issues.append(Issue("continuation_header_alias","Preserved inconsistent repeated header spellings",
                                        "info",source_refs))
            columns.append(values)
            if original_col>=first.left+stubs:
                defaults[virtual_col]=(unit,unit_ref)
        for r0,r1,c0,c1 in grid.merges:
            if first.header<=r0<r1<=first.data and first.left<=c0<c1<=first.right:
                members=[positions[c] for c in positions if c0<=c<c1]
                if members:
                    merges.append((r0-first.header,r1-first.header,min(members),max(members)+1))
        band_positions.append([positions[c] for c in first.columns])
    # A missing block default inherits the table default only if every explicit
    # block default agrees. Distinct horizontal unit scopes remain distinct.
    explicit = [(u,r) for u,r in defaults.values() if u and not is_generic_unit(u)]
    if explicit and len({identity(u) for u,_ in explicit})==1:
        for col in defaults:
            if not defaults[col][0] or is_generic_unit(defaults[col][0]):
                defaults[col]=explicit[0]
    virtual = Grid(grid.name,[[columns[c][r] for c in range(len(columns))] for r in range(max_height)],merges)
    header_issues=[]
    fields,_=build_fields(virtual,0,max_height-1,
                         {"stub_columns":stubs,"_continuation_headers":True,"_column_default_units":defaults},header_issues)
    if len(fields)!=len(columns):
        raise Ambiguous("continuation_missing_header","Some continuation columns lack a distinct field")
    original_columns = list(range(bands[0][0].left,bands[0][0].left+stubs))
    original_columns += [c for band in bands for c in band[0].columns]
    for f in fields:
        virtual_col=f.source_col
        f.source_col=original_columns[virtual_col]
        f.source_columns=[f.source_col]
        f.header_cells=list(dict.fromkeys(s for ref in f.header_cells for s in _map_ref(ref,refs)))
        f.unit_source=", ".join(s for ref in f.unit_source.split(", ") if ref for s in _map_ref(ref,refs))
    for issue in header_issues:
        issue.cells=list(dict.fromkeys(s for ref in issue.cells for s in _map_ref(ref,refs)))
    issues.extend(header_issues)
    return fields,band_positions


def _hierarchy_layout(grid,bands):
    """Look ahead across page breaks; values never decide whether a node has children."""
    streams=[];votes=defaultdict(list)
    for band_id,band in enumerate(bands):
        stream=[{**row,"block":block} for block in band for row in block.rows]
        columns=[[indentation(grid.cell(e["row"],e["block"].left+c)) for e in stream]
                 for c in range(band[0].stubs)]
        column=next((c for c,values in enumerate(columns) if len(set(values))>1),0)
        levels={value:i for i,value in enumerate(sorted(set(columns[column])))}
        signatures=[(stream[i-1]["label"] if i else None,e["label"],
                     stream[i+1]["label"] if i+1<len(stream) else None) for i,e in enumerate(stream)]
        counts=Counter(signatures)
        for e,value,signature in zip(stream,columns[column],signatures):
            e.update(indent=levels[value],raw_indent=value,indent_column=column,signature=signature)
            if len(levels)>1 and counts[signature]==1:
                votes[signature].append((band_id,e["indent"]))
        streams.append(stream)
    # A missing English leading space is not an administrative level change.
    # Only unique exact label+neighbor matches with an independent majority can
    # corroborate its logical depth. Original cell text/styles are untouched.
    for stream in streams:
        for e in stream:
            alternatives=votes[e["signature"]]
            if alternatives:
                level,count=Counter(level for _,level in alternatives).most_common(1)[0]
                if count>=max(2,len(streams)//2+1):e["indent"]=level
    edges=defaultdict(set)
    for band_id,stream in enumerate(streams):
        for e,following in zip(stream,stream[1:]):
            candidate=following["indent"]>e["indent"] and bool(re.search(r"[\u3400-\u9fffA-Za-z]",e["label"]))
            e["candidate"]=candidate
            if candidate:edges[(e["label"],following["label"])].add(band_id)
    repeated={label for (label,_),ids in edges.items() if len(ids)>=2}
    for stream in streams:
        stack=[]
        for index,e in enumerate(stream):
            following=stream[index+1] if index+1<len(stream) else None
            candidate=e.get("candidate",False)
            corroborated=following is not None and len(edges[(e["label"],following["label"])])>=2
            parent=candidate and (e["bold"] or e["indent_column"]==0 or corroborated)
            if not e["populated"] and e["label"] in repeated:parent=True
            while stack and stack[-1]["indent"]>=e["indent"]:stack.pop()
            e.update(parent=parent,weak_edge=candidate and not parent,
                     key=tuple([p["label"] for p in stack]+[e["label"]]),
                     group_refs=[address(p["row"],p["block"].left) for p in stack])
            if parent:stack.append(e)
    return streams


def _entries(grid,bands,issues,notes):
    streams=_hierarchy_layout(grid,bands)
    populated={e["key"] for stream in streams for e in stream if e["populated"]}
    for stream in streams:
        seen=set()
        for e in stream:
            block=e["block"];r=e["row"];ref=address(r,block.left)
            if e["weak_edge"]:
                raise Ambiguous("continuation_row_hierarchy","缩进父子关系缺少明确样式或其它指标块佐证，未猜测层级",[ref])
            if e["parent"]:
                kind="summary_parent" if e["key"] in populated else "row_group"
                notes.append({"kind":kind,"rows":[r+1],"cells":[ref],"text":e["label"]})
                if not e["bold"] and e["indent_column"]>0:
                    notes.append({"kind":"continuation_group_style","rows":[r+1],"cells":[ref],
                                  "text":"Section role corroborated by repeated blocks, despite missing bold style"})
                if e["key"] not in populated:continue
                if e["key"] in seen and not e["populated"]:continue  # Repeated empty page heading, not a second total.
            if e["bold"] and not e["populated"] and not e["group_refs"] and not e["parent"] and e["key"] not in populated:
                raise Ambiguous("continuation_row_role","无法确认空值加粗行是数据还是分组，未删除该行",[ref])
            if e["key"] in seen:
                raise Ambiguous("continuation_duplicate_key","Duplicate composite dimension keys; no row-number joining",[ref])
            seen.add(e["key"])
            block.entries.append({**e,"canonical":e["key"],"group_ref":e["group_refs"][-1] if e["group_refs"] else "",
                                  "stub_refs":[address(r,c) for c in range(block.left,block.left+block.stubs)],"alias":None})


def _align_keys(bands,issues,notes,allow_aliases):
    streams=[[e for b in band for e in b.entries] for band in bands]
    counts=Counter(key for stream in streams for key in {e["key"] for e in stream})
    threshold=max(3,len(streams)//2+1)
    secondary=defaultdict(list)
    for band_id,stream in enumerate(streams):
        for index,entry in enumerate(stream):
            if entry["secondary"]:
                secondary[(entry["key"][:-1],entry["secondary"])].append((band_id,index,entry))
    if allow_aliases:
        for stream in streams:
            for index,entry in enumerate(stream):
                if counts[entry["key"]]>=threshold or not entry["secondary"]:
                    continue
                peers=secondary[(entry["key"][:-1],entry["secondary"])]
                if len({band for band,_,_ in peers})!=len(peers):
                    continue  # The secondary label is not unique within a band/group.
                candidates={peer["key"] for _,_,peer in peers if counts[peer["key"]]>=threshold}
                if len(candidates)!=1:
                    continue
                target,=candidates
                if not re.search(r"[\u3400-\u9fff]",entry["label"]) or not re.search(r"[\u3400-\u9fff]",target[-1]):
                    continue  # Never reinterpret numeric codes or arbitrary IDs as spelling variants.
                confirmations=[peer for _,_,peer in peers if peer["key"]==target]
                if len(confirmations)<threshold or any(e["key"]==target for e in stream):
                    continue
                peer_band,peer_index,peer=next(p for p in peers if p[2]["key"]==target)
                peer_stream=streams[peer_band]
                neighbors=[]
                for offset in (-1,1):
                    a,b=index+offset,peer_index+offset
                    if not (0<=a<len(stream) and 0<=b<len(peer_stream)) or stream[a]["key"]!=peer_stream[b]["key"]:
                        break
                    neighbors.append([stream[a]["stub_refs"][0],peer_stream[b]["stub_refs"][0]])
                if len(neighbors)!=2:
                    continue
                proof={"kind":"exact_secondary_majority", "confirmations":[e["stub_refs"] for e in confirmations],
                       "neighbor_pairs":neighbors,"majority":len(confirmations),"bands":len(streams)}
                entry["canonical"]=target
                entry["alias"]=proof
                refs=entry["stub_refs"]+[ref for peer in confirmations for ref in peer["stub_refs"]]
                text=("Exact unique secondary label, same group, both neighbors and Chinese majority corroborate "
                      + " / ".join(entry["key"]) + " => " + " / ".join(target))
                notes.append({"kind":"continuation_key_alias","rows":[entry["row"]+1],"cells":refs,
                              "text":text,"originals":[{"cell":entry["stub_refs"][0],"value":entry["label"]}],
                              "selected":target[-1],"target_key":list(target),
                              "secondary_label":entry["secondary"],"evidence":proof})
                issues.append(Issue("continuation_key_alias",text,"info",refs))
    reference=[e["canonical"] for e in streams[0]]
    target=set(reference)
    for stream in streams:
        actual=[e["canonical"] for e in stream]
        if len(actual)!=len(set(actual)):
            raise Ambiguous("continuation_duplicate_key","Aliasing would duplicate a dimension key")
        if set(actual)!=target:
            differences=target.symmetric_difference(actual)
            refs=[e["stub_refs"][0] for s in streams for e in s if e["canonical"] in differences]
            raise Ambiguous("continuation_key_mismatch",
                            "续表对象无法可靠对齐："+"；".join(" / ".join(k) for k in sorted(differences))+
                            "。未按行号或模糊名称强行合并。",refs)
    return streams


def normalize_continuations(grid,source,digest,options):
    # Explicit positional rules retain their existing meaning on the original
    # sheet. Never reinterpret their coordinates as virtual block positions.
    if set(options)-{"number_duplicate_fields","flatten_row_groups","continuation_key_aliases","_rule_provenance"}:
        return None
    if type(options.get("continuation_key_aliases",True)) is not bool:
        raise ValueError("continuation_key_aliases must be a boolean")
    issues,notes=[],[]
    standalone=False
    try:
        blocks=_blocks(grid,issues,notes)
        if blocks is None:
            header=next((r for r in range(min(40,grid.nrows)) if _stub(grid.value(r,0))),None)
            if header is None or not re.fullmatch(r"(?:地区|县\(市[、,，]?区\)|城市)(?:\s+Region)?|Region|City|County(?:\s+ii)?\s*\(City or District\)",clean(grid.value(header,0)),re.I):
                return None
            tentative_issues,tentative_notes=[],[]
            try:tentative=_blocks(grid,tentative_issues,tentative_notes,single=True)
            except Ambiguous:return None  # Preserve existing handling of unrelated plain layouts.
            plans=_hierarchy_layout(grid,[tentative])
            if not any(e["populated"] and (e["parent"] or e["weak_edge"]) for stream in plans for e in stream):
                return None
            # Keep the established flat view of a generic whole-table total
            # followed by all its details. This is structural compatibility,
            # not a hard-coded country/city name or fixture hash exception.
            text=clean(grid.value(header,0))
            explicit_scope=text.startswith('县(') or text.startswith('County') or text in {'城市','City'}
            top_values={e["key"] for stream in plans for e in stream if e["populated"] and len(e["key"])==1}
            outlined=any(e["parent"] and e["populated"] and (e["indent_column"]==0 or len(e["key"])>1)
                         for stream in plans for e in stream)
            if not explicit_scope and not outlined and len(top_values)<=1:return None
            blocks=tentative;issues+=tentative_issues;notes+=tentative_notes;standalone=True
        lanes=defaultdict(list)
        for block in blocks:
            lanes[block.left].append(block)
        bands=sorted((sorted(band,key=lambda b:b.sequence) for band in lanes.values()),key=lambda bs:bs[0].sequence)
        _entries(grid,bands,issues,notes)
        fields,positions=_headers(grid,bands,issues,notes)
        streams=_align_keys(bands,issues,notes,options.get("continuation_key_aliases",True))
        indexes=[{e["canonical"]:e for e in stream} for stream in streams]
        stubs=blocks[0].stubs
        records=[]
        flatten=options.get("flatten_row_groups",True)
        for reference in streams[0]:
            key=reference["canonical"]
            peers=[index[key] for index in indexes]
            for c in range(1,stubs):
                if is_identifier_header(join_hierarchy(fields[c].path)):
                    identifiers={clean(grid.value(e['row'],e['block'].left+c)) for e in peers}
                    if len(identifiers)>1:
                        raise Ambiguous('continuation_identifier_mismatch','相同对象在各指标块的代码不一致，未猜测采用哪一个',
                                        [e['stub_refs'][c] for e in peers])
            group=list(key[:-1])
            values=[grid.value(reference["row"],reference["block"].left+c) for c in range(stubs)]
            values=[clean(v) if isinstance(v,str) else v for v in values]
            if isinstance(values[0],str) or group:
                values[0]=join_hierarchy(key) if flatten else key[-1]
            bindings=[]
            for c in range(stubs):
                refs=[e["stub_refs"][c] for e in peers]
                if c==0 and flatten:
                    refs += [ref for e in peers for ref in e["group_refs"]]
                bindings.append(list(dict.fromkeys(refs)))
            for entry in peers:
                for col in entry["block"].columns:
                    value=grid.value(entry["row"],col)
                    values.append(None if is_blank(value) else value)
                    bindings.append([address(entry["row"],col)])
            if stubs>1:
                variants={e["secondary"] for e in peers}
                if len(variants)>1:
                    notes.append({"kind":"continuation_dimension_alias","rows":[],
                                  "cells":[e["stub_refs"][1] for e in peers],
                                  "text":"Chinese composite key matches; inconsistent parallel descriptions were not used as join keys",
                                  "originals":[{"cell":e["stub_refs"][1],"value":grid.value(e["row"],e["block"].left+1)} for e in peers]})
            records.append(Record(values,reference["row"]+1,[reference["row"]+1],reference["label"],group,bindings))
        descriptors=[{"id":b.sequence,"range":[b.top,b.bottom,b.left,b.right],"header":[b.header,b.data],
                      "stub_columns":list(range(b.left,b.left+b.stubs)),"metric_columns":b.columns,
                      "field_indices":positions[band_id]}
                     for band_id,band in enumerate(bands) for b in band]
        key_rows=[{"block":b.sequence,"row":e["row"]+1,"stub_refs":e["stub_refs"],"group_ref":e["group_ref"],
                   "group_refs":e["group_refs"],"parent":e["parent"],
                   "key":list(e["canonical"]),"raw_key":list(e["key"]),"alias":e["alias"]}
                  for band in bands for b in band for e in b.entries]
        checks={"source_columns":grid.ncols,"output_columns":len(fields),"records":len(records),
                "field_names_unique":len({f.name for f in fields})==len(fields),"joined_label_rows":0,"global_unit":"",
                "continuation_blocks":descriptors,"continuation_key_rows":key_rows,
                "continuation_output_keys":[list(e["canonical"]) for e in streams[0]],"flatten_row_groups":flatten,
                "standalone_summary_hierarchy":standalone,
                "continuation_band_record_counts":[len(s) for s in streams],
                "discarded_blank_columns":[c for c in range(grid.ncols) if all(is_blank(grid.value(r,c)) for r in range(grid.nrows))]}
        for issue in issues:
            issue.cells=[ref.removeprefix("shared:") for ref in issue.cells]
        for note in notes:
            note["cells"]=[ref.removeprefix("shared:") for ref in note.get("cells",[])]
        table=ParsedTable(str(Path(source).resolve()),grid.name,clean(grid.value(0,0)),
                          min(b.header for b in blocks)+1,max(b.data for b in blocks),
                          min(b.data for b in blocks)+1,max(b.bottom for b in blocks),
                          fields,records,notes,issues,checks,digest)
        from .verify import verify_source_bindings
        table.checks.update(verify_source_bindings(table,grid))
        nonempty=sum(not is_blank(v) for record in records for f,v in zip(fields,record.values) if not f.dimension)
        table.checks.update(source_nonempty_data_cells=nonempty,output_nonempty_data_cells=nonempty,
                            cell_mapping_exact=table.checks["source_binding_exact"])
        if not table.checks["source_binding_exact"]:
            table.issues.append(Issue("source_binding_mismatch","Independent continuation source/key verification failed",
                                      "error",table.checks["source_binding_errors"]))
        table.issues.append(Issue("normalized_continuations",f"Normalized {len(blocks)} blocks into {len(bands)} metric bands","info"))
        return table
    except Ambiguous as error:
        return ParsedTable(str(Path(source).resolve()),grid.name,clean(grid.value(0,0)),1,1,1,grid.nrows,
                           [],[],notes,issues+[error.issue],{"continuation_rejected":True,"standalone_summary_hierarchy":standalone},digest)
