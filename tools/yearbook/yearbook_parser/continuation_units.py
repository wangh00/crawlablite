"""Scoped bilingual unit extraction for continuation headers (no data scaling)."""
import re

from .model import Issue
from .text import PARENS, clean, is_generic_unit, is_unit, split_unit, unit_identity


def identity(unit):
    text = clean(unit).casefold().replace("＝", "=")
    previous = re.fullmatch(r"(?:上年|(?:preceding|previous)\s+year)\s*=\s*(\d+(?:\.\d+)?)", text)
    if previous:
        return "previous-year-index", float(previous[1])
    base = re.fullmatch(r"((?:18|19|20|21)\d{2})年?\s*=\s*(\d+(?:\.\d+)?)", text)
    if base:
        return "fixed-year-index", int(base[1]), float(base[2])
    aliases = {"ton": "吨", "tons": "吨", "tonne": "吨", "tonnes": "吨",
               "bed": "张", "beds": "张", "km": "公里", "千米": "公里",
               "kwh": "千瓦时", "kw·h": "千瓦时"}
    text = aliases.get(text, text)
    scaled = re.fullmatch(r"([\d\s,.]+)\s*(million|billion)\s+(.+)", text)
    if scaled:
        count = float(re.sub(r"[\s,]", "", scaled[1]))
        base_id = identity(scaled[3])
        if base_id[0] != "literal":
            return base_id[0], count * {"million": 10**6, "billion": 10**9}[scaled[2]]
    # These additional quantities are deliberately scoped to the new reader.
    if text in {"张", "公里", "千瓦时"}:
        return text, 1
    scaled = re.fullmatch(r"([千万亿])(.+)", text)
    if scaled and scaled[2] in {"张", "公里", "千瓦时"}:
        return scaled[2], {"千": 1000, "万": 10000, "亿": 10**8}[scaled[1]]
    scaled = re.fullmatch(r"(10[ ,]?000|1[ ,]?000)\s+(.+)", text)
    if scaled and aliases.get(scaled[2], scaled[2]) in {"张", "公里", "千瓦时"}:
        return aliases.get(scaled[2], scaled[2]), int(re.sub(r"[ ,]", "", scaled[1]))
    return unit_identity(text)


def _annotation_target(unit):
    text = clean(unit).casefold()
    # Exact malformed translation forms, never edit distance or fuzzy matching.
    if text == "tom":
        return identity("吨")
    if text == "peron":
        return identity("人")
    if re.fullmatch(r"preceding\s+yar\s*=\s*100|preceding\s+year\s*=\s*l100", text):
        return identity("上年=100")
    return None


def resolve(candidates, issues, conflict_code):
    candidates = list(dict.fromkeys((clean(unit), ref) for unit, ref in candidates if unit))
    concrete = [(u, r) for u, r in candidates if not is_generic_unit(u)]
    good = [(u, r) for u, r in concrete if _annotation_target(u) is None]
    concrete_chinese = [(u, r) for u, r in good if re.search(r"[\u3400-\u9fff]", u)]
    kept = []
    for unit, ref in concrete:
        target = _annotation_target(unit)
        if target is not None and any(identity(u) == target for u, _ in concrete_chinese):
            issues.append(Issue("unit_translation_annotation",
                                "Malformed parallel unit retained as an annotation: " + unit,
                                "info", [ref] + [r for u, r in concrete_chinese if identity(u) == target]))
        else:
            kept.append((unit, ref))
            if target is not None:
                issues.append(Issue("invalid_unit_translation", "No explicit Chinese unit corroborates " + unit,
                                    cells=[ref]))
    if not kept:
        return candidates[0] if candidates else ("", "")
    selected = next(((u, r) for u, r in kept if re.search(r"[\u3400-\u9fff]", u)), kept[0])
    if len({identity(u) for u, _ in kept}) > 1:
        issues.append(Issue(conflict_code, "Conflicting units in the same scope: " + " / ".join(u for u, _ in kept),
                            cells=list(dict.fromkeys(r for _, r in kept))))
    elif len({u for u, _ in kept}) > 1:
        issues.append(Issue("unit_alias", "Equivalent bilingual units resolved as " + selected[0],
                            "info", list(dict.fromkeys(r for _, r in kept))))
    if len(concrete) < len(candidates):
        issues.append(Issue("unit_placeholder", "Bare unit/units does not override " + selected[0],
                            "info", list(dict.fromkeys(r for _, r in candidates))))
    return selected


def caption(value, ref, issues):
    """Extract ALL explicit unit annotations from a bilingual caption."""
    text = clean(value)
    if re.match(r"^(?:单位|Units?)\s*[:：]", text, re.I):
        label, unit = split_unit(text)
        return label, *resolve([(unit, ref)], issues, "conflicting_column_units")
    candidates = []

    def remove(match):
        unit = clean(match[1])
        if unit == "柜" and text[:match.start()].endswith("冰箱"):
            return match[0]
        # 在园(所)人数 is a caption qualifier, not a second unit of "所".
        if re.match(r"\s*[\u3400-\u9fff]", text[match.end():]):
            return match[0]
        if is_unit(unit) or _annotation_target(unit) is not None:
            candidates.append((unit, ref))
            return " "
        return match[0]

    label = clean(PARENS.sub(remove, text))
    if not candidates:
        label, unit = split_unit(text)
        candidates = [(unit, ref)] if unit else []
    return label, *resolve(candidates, issues, "conflicting_column_units")
