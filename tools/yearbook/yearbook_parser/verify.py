from pathlib import Path
import re


def _source_data_rows(block,grid,errors):
    from .text import clean,is_blank,is_note,is_number
    mode=False
    for r in range(block["header"][1],block["range"][1]):
        label=clean(grid.value(r,block["stub_columns"][0]))
        columns=block["metric_columns"]
        numeric=any(is_number(grid.value(r,c)) for c in columns)
        footer=(len(label)>50 and bool(re.match(r"^[a-z]\)\s",label,re.I))
                and all(is_blank(grid.value(r,c)) for c in columns)
                and not any(is_number(grid.value(rr,c)) for rr in range(r+1,block["range"][1]) for c in columns))
        if is_note(label) or footer:mode=True
        if mode:
            if numeric:errors.append("Source numeric data occurs after an annotation")
            continue
        yield r


def _source_hierarchy(blocks,grid,errors):
    """Replay raw indentation/neighbor evidence; never read parsed row-role metadata."""
    from collections import Counter,defaultdict
    from .model import address
    from .text import clean,indentation,is_blank,is_note,is_number
    bands=defaultdict(list)
    for block in blocks:bands[tuple(block["field_indices"])].append(block)
    streams=[];depth_votes=defaultdict(list)
    for band_id,band in enumerate(bands.values()):
        stream=[]
        for b in sorted(band,key=lambda b:b["id"]):
            for r in _source_data_rows(b,grid,errors):
                label=clean(grid.value(r,b["stub_columns"][0]))
                if not label:continue
                if is_note(label) and not any(is_number(grid.value(r,c)) for c in b["metric_columns"]):continue
                stream.append({"block":b,"row":r,"label":label,
                               "has":any(not is_blank(grid.value(r,c)) for c in b["metric_columns"]),
                               "bold":all(grid.cell(r,c).bold for c in b["stub_columns"])})
        depths=[[indentation(grid.cell(e["row"],e["block"]["stub_columns"][c])) for e in stream]
                for c in range(len(band[0]["stub_columns"]))]
        column=next((c for c,values in enumerate(depths) if len(set(values))>1),0)
        ranks={value:i for i,value in enumerate(sorted(set(depths[column])))}
        signatures=[(stream[i-1]["label"] if i else None,e["label"],
                     stream[i+1]["label"] if i+1<len(stream) else None) for i,e in enumerate(stream)]
        unique=Counter(signatures)
        for e,value,signature in zip(stream,depths[column],signatures):
            e.update(depth=ranks[value],column=column,signature=signature)
            if len(ranks)>1 and unique[signature]==1:depth_votes[signature].append((band_id,e["depth"]))
        streams.append(stream)
    for stream in streams:
        for e in stream:
            votes=depth_votes[e["signature"]]
            if votes:
                level,count=Counter(level for _,level in votes).most_common(1)[0]
                if count>=max(2,len(streams)//2+1):e["depth"]=level
    edge_votes=defaultdict(set)
    for band_id,stream in enumerate(streams):
        for e,n in zip(stream,stream[1:]):
            e["rises"]=n["depth"]>e["depth"] and bool(re.search(r"[\u3400-\u9fffA-Za-z]",e["label"]))
            if e["rises"]:edge_votes[(e["label"],n["label"])].add(band_id)
    repeated={label for (label,_),ids in edge_votes.items() if len(ids)>=2}
    for stream in streams:
        stack=[]
        for i,e in enumerate(stream):
            supported=i+1<len(stream) and len(edge_votes[(e["label"],stream[i+1]["label"])])>=2
            e["parent"]=e.get("rises",False) and (e["bold"] or e["column"]==0 or supported)
            if not e["has"] and e["label"] in repeated:e["parent"]=True
            if e.get("rises",False) and not e["parent"]:errors.append("Uncorroborated source indentation hierarchy")
            while stack and stack[-1]["depth"]>=e["depth"]:stack.pop()
            e["refs"]=[address(p["row"],p["block"]["stub_columns"][0]) for p in stack]
            e["key"]=[p["label"] for p in stack]+[e["label"]]
            if e["parent"]:stack.append(e)
    populated={tuple(e["key"]) for stream in streams for e in stream if e["has"]}
    result=[]
    for stream in streams:
        seen=set()
        for e in stream:
            key=tuple(e["key"])
            if e["parent"] and (key not in populated or key in seen and not e["has"]):continue
            if key in seen:errors.append("Duplicate source hierarchy key")
            seen.add(key);result.append(e)
    return result


def _continuation_domain(table, grid, errors):
    """Re-read block row roles and dimension keys, independently of record values."""
    from .model import address
    from .text import clean, is_blank, is_note, is_number, join_hierarchy
    blocks=table.checks["continuation_blocks"]
    rows=table.checks["continuation_key_rows"]
    output_keys=table.checks["continuation_output_keys"]
    by_id={b["id"]:b for b in blocks}
    if len(by_id)!=len(blocks) or len(output_keys)!=len(table.records):
        errors.append("Invalid continuation block/key counts")
    band=lambda b:tuple(b["field_indices"])
    band_count=len({band(b) for b in blocks})
    metadata={(e["block"],e["row"]):e for e in rows}
    if len(metadata)!=len(rows):
        errors.append("Duplicate continuation key-row binding")
    numeric,nonempty,owners=set(),set(),{}
    valid_blocks=[]
    for block in blocks:
        top,bottom,left,right=block["range"]
        if not 0<=top<block["header"][1]<=bottom<=grid.nrows or not 0<=left<right<=grid.ncols:
            errors.append("Invalid continuation block rectangle")
            continue
        if len(block["metric_columns"])!=len(block["field_indices"]):
            errors.append("Invalid continuation field-column mapping")
        valid_blocks.append(block)
        for r in _source_data_rows(block,grid,errors):
            label=clean(grid.value(r,block["stub_columns"][0]))
            if is_note(label) and not any(is_number(grid.value(r,c)) for c in block["metric_columns"]):continue
            for c in block["metric_columns"]:
                ref=address(r,c)
                if is_number(grid.value(r,c)): numeric.add(ref)
                if not is_blank(grid.value(r,c)): nonempty.add(ref)
    source_entries={}
    for source in _source_hierarchy(valid_blocks,grid,errors):
        block=source["block"];r=source["row"];metric_band=band(block)
        expected_refs=[address(r,c) for c in block["stub_columns"]]
        raw_key=source["key"];group_refs=source["refs"];context=group_refs[-1] if group_refs else ""
        entry=metadata.get((block["id"],r+1))
        if entry is None:
            errors.append("Lost continuation record: "+expected_refs[0])
            continue
        actual_refs=entry.get("group_refs",[entry["group_ref"]] if entry["group_ref"] else [])
        if (entry["group_ref"]!=context or actual_refs!=group_refs or entry["raw_key"]!=raw_key
                or entry["stub_refs"]!=expected_refs or entry.get("parent",source["parent"])!=source["parent"]):
            errors.append("Continuation raw dimension/group mismatch: "+expected_refs[0])
        source_entries[expected_refs[0]]=(entry,metric_band,raw_key)
        for c,index in zip(block["metric_columns"],block["field_indices"]):
            ref=address(r,c)
            if ref in owners:errors.append("Overlapping continuation source regions: "+ref)
            owners[ref]=(index,entry["key"])
    if len(source_entries)!=len(rows):
        errors.append("Unexpected or missing continuation row metadata")
    for entry,metric_band,raw_key in source_entries.values():
        key=entry["key"]
        if key==raw_key:
            if entry["alias"]:
                errors.append("Unnecessary continuation key alias")
            continue
        proof=entry.get("alias") or {}
        confirmations=proof.get("confirmations",[])
        secondary=clean(_value(grid,entry["stub_refs"][1])) if len(entry["stub_refs"])>1 else ""
        valid=set()
        if proof.get("kind")!="exact_secondary_majority" or key[:-1]!=raw_key[:-1] or not secondary:
            errors.append("Unproven continuation key alias: "+entry["stub_refs"][0])
            continue
        for refs in confirmations:
            peer=source_entries.get(refs[0]) if refs else None
            if (not peer or refs!=peer[0]["stub_refs"] or len(refs)<2 or peer[2]!=key
                    or clean(_value(grid,refs[1]))!=secondary):
                errors.append("Invalid continuation key alias confirmation")
            else:
                valid.add(peer[1])
        if len(valid)<max(3,band_count//2+1) or metric_band in valid:
            errors.append("Continuation key alias lacks independent majority")
        anchor=next((source_entries.get(refs[0]) for refs in confirmations if refs
                     and source_entries.get(refs[0]) and source_entries[refs[0]][1] in valid),None)
        if anchor is None:
            continue
        for relevant_band in valid|{metric_band}:
            matches=[e for e,b,k in source_entries.values() if b==relevant_band and k[:-1]==raw_key[:-1]
                     and len(e["stub_refs"])>1 and clean(_value(grid,e["stub_refs"][1]))==secondary]
            if len(matches)!=1:
                errors.append("Continuation secondary key is not unique")
        neighbor_pairs=proof.get("neighbor_pairs",[])
        if len(neighbor_pairs)!=2:
            errors.append("Continuation key alias lacks neighbor evidence")
        for offset,pair in zip((-1,1),neighbor_pairs):
            a=source_entries.get(pair[0]);b=source_entries.get(pair[1])
            if not a or not b or a[2]!=b[2] or a[1]!=metric_band or b[1] not in valid:
                errors.append("Continuation key alias neighbor mismatch")
                continue
            for neighbor,origin in ((a,entry),(b,anchor[0])):
                ordered=[e for e,bb,_ in source_entries.values() if bb==neighbor[1]]
                if not (origin in ordered and 0<=ordered.index(origin)+offset<len(ordered)
                        and ordered[ordered.index(origin)+offset]==neighbor[0]):
                    errors.append("Continuation key alias neighbor is not adjacent")
    for record,key in zip(table.records,output_keys):
        expected=join_hierarchy(key) if table.checks.get("flatten_row_groups",True) else key[-1]
        if clean(record.values[0])!=expected or record.groups!=key[:-1]:
            errors.append("Output dimension differs from continuation key")
    return numeric,nonempty,owners,output_keys


def _value(grid,ref):
    from .model import colindex
    match=re.fullmatch(r"([A-Z]+)([1-9]\d*)",ref)
    if not match:
        return None
    return grid.value(int(match[2])-1,colindex(match[1]))


def verify_source_bindings(table, grid):
    """Independent lookup of every metric against the original unsliced grid.

    Header names or row/column counts cannot establish losslessness. This
    checks the actual coordinates recorded for each output value, rejects
    double consumption and reconciles all original numeric metric cells.
    Dimensions can combine source fragments; numeric metrics cannot.
    """
    from .model import address, colindex
    from .text import is_blank, is_number
    fields,records = table.fields,table.records
    errors=[];seen=set();numeric_seen=set();checked=0
    continuation=None
    if "continuation_blocks" in table.checks:
        continuation=_continuation_domain(table,grid,errors)
    metric_columns={c for f in fields if not f.dimension for c in (f.source_columns or [f.source_col]) if c>=0}
    for record_index,record in enumerate(records):
        if len(record.cell_sources)!=len(fields):
            errors.append(f"Missing cell provenance at source row {record.source_row}")
            continue
        for index,field in enumerate(fields):
            if field.dimension:
                continue
            refs=record.cell_sources[index]
            if len(refs)!=1 or not re.fullmatch(r"[A-Z]+[1-9]\d*",refs[0]):
                errors.append(f"Metric must bind exactly one source cell: {refs}")
                continue
            ref=refs[0];match=re.fullmatch(r"([A-Z]+)(\d+)",ref)
            if continuation and (record_index>=len(continuation[3]) or continuation[2].get(ref)!=(index,continuation[3][record_index])):
                errors.append("Metric field/dimension key mismatch: "+ref)
            raw=grid.value(int(match[2])-1,colindex(match[1]))
            actual=record.values[index]
            if not (actual is None and is_blank(raw)) and (actual!=raw or isinstance(actual,bool)!=isinstance(raw,bool)):
                errors.append(f"Source value mismatch: {ref}")
            if not is_blank(raw):
                if ref in seen:
                    errors.append(f"Source cell consumed twice: {ref}")
                seen.add(ref)
                if is_number(raw):numeric_seen.add(ref)
            checked+=1
    expected_numeric=continuation[0] if continuation else {address(r,c) for r in range(table.data_start-1,table.data_end)
                      for c in metric_columns if is_number(grid.value(r,c))}
    if continuation and seen!=continuation[1]:
        errors.append("Continuation nonempty metric coverage mismatch")
    if expected_numeric!=numeric_seen:
        errors.append("Numeric coverage mismatch: "+", ".join(sorted(expected_numeric^numeric_seen)[:15]))
    result={"source_binding_exact":not errors,"source_bound_metric_cells":checked,
            "numeric_metric_cells_covered":len(numeric_seen),"source_binding_errors":errors[:20]}
    if continuation:
        result["continuation_keys_exact"]=not errors
    return result


def verify_export(payload, path):
    """Independent, read-only verification of saved XLSX values and schema."""
    from openpyxl import load_workbook
    book=load_workbook(path,data_only=False)
    checked=0
    try:
        if len(book.worksheets)<len(payload["tables"]):
            raise ValueError("Export lost a data sheet")
        for index,table in enumerate(payload["tables"]):
            sheet=book.worksheets[index]
            expected=[[field["name"] for field in table["fields"]]]+[r["values"] for r in table["records"]]
            if (sheet.max_row,sheet.max_column)!=(len(expected),len(expected[0])):
                raise ValueError(f"Export dimensions changed: {sheet.title}")
            if sheet.merged_cells.ranges:
                raise ValueError(f"Normalized data still contains merged cells: {sheet.title}")
            for row_index,row in enumerate(expected,1):
                for col_index,value in enumerate(row,1):
                    cell=sheet.cell(row_index,col_index)
                    if cell.data_type=="f":
                        raise ValueError(f"Unexpected formula: {sheet.title}!{cell.coordinate}")
                    if value!=cell.value or isinstance(value,bool)!=isinstance(cell.value,bool):
                        raise ValueError(f"Export value mismatch at {sheet.title}!{cell.coordinate}: {value!r} != {cell.value!r}")
                    checked+=1
            # Repeated source labels are valid positional columns. Exact
            # header/value comparison above detects any exporter renaming or
            # overwrite without requiring a name-keyed data model.
            if table["checks"].get("duplicate_field_policy")=="number" and len({cell.value for cell in sheet[1]})!=sheet.max_column:
                raise ValueError("Numbered field names are not unique")
        return {"file":str(Path(path).resolve()),"data_sheets":len(payload["tables"]),"checked_cells":checked,"saved_values_exact":True}
    finally:
        book.close()

