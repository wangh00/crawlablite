import html
import re
import unicodedata


CJK = r"\u3400-\u9fff"
PARENS = re.compile(r"\(([^()]*)\)")
QUALIFIER = re.compile(r"^(?:年末|年底|年底数|年初|年中|年平均|期末|当年价格|可比价格|现价|不变价|法人单位|企业|农村|城镇|R&D|PM.*|O3|[12]\d{3}年?)$", re.I)
BASE_UNIT = re.compile(r"(?:%|‰|人|户|个|件|起|次|处|家|所|辆|艘|架|台|套|间|位|张|本|头|只|羽|座|条|项|元|美元|港元|新台币|欧元|吨|克|升|米|公里|公顷|亩|瓦|焦|时|秒|分钟|小时|天|年|立方|平方|千瓦时|摄氏度|分贝|度|TEU|dB|kW|kWh|kg|mg|μg|m3|m2|km|USD|RMB|yuan|person|people|household|ton|hectare|metre|meter|million|billion|thousand|percent|unit|number|case|piece|hour|day)", re.I)
CN_UNIT_WORDS = "百分点 人 户 个 件 起 次 处 家 所 辆 艘 架 台 套 间 位 张 本 头 只 羽 座 条 项 元 美元 港元 澳门元 新台币 欧元 人民币 吨 标准煤 公斤 千克 克 升 米 公里 公顷 亩 瓦 焦 时 秒 分钟 小时 天 日 年 立方 平方 千瓦时 摄氏度 分贝 度 部 种 栋 柜 股 份 站 册 支 令 笔 枚 盎司 对 对开 色令 箱 标准箱 桶 尺 票 瓶 平方米 立方米 海里 吨公里 人年 人次 千瓦".split()
EN_UNIT_WORDS = set("sq cu m km kg g mg μg kwh kw h tce usd hkd mop rmb nt yuan million billion thousand persons person people households household unit units set sets kind kinds pcs pc piece pieces copies copy bed beds reel reels line lines man year years man-year man-years station stations subscriber subscribers item items ream reams litre litres liter liters time times percent percentage point points ton tons tonne tonnes hectare hectares metre metres meter meters hour hours day days watt watts joule joules kilo kilo-joule kilojoule gb teu db a celsius degree degrees number case cases per registered live births birth of foreign currency".split())
EN_UNIT_WORDS.update({"bisect","color","oz","passenger","passengers","p",
                      "kilometer","kilometers","kilometre","kilometres",
                      "foot","feet","minute","minutes","message","messages",
                      "microgram","micrograms"})
CN_UNIT_WORDS.extend("例 卷 场 客位 根 片 组 重量 盒 块 印张 盏 床 批 点 吉焦".split())
CN_UNITS = re.compile(r"^(?:(?:\d+(?:\.\d+)?|[千万亿百十兆]|[\s/、,·×*²³^()%-])|" + "|".join(map(re.escape,sorted(CN_UNIT_WORDS,key=len,reverse=True))) + r")+$")
EN_UNIT_WORDS.update("sheet sheets cassette cassettes disc discs couple couples gigajoule gigajoules head heads kiloliter kiloliters kilolitre kilolitres page pages port ports room rooms seat seats show shows volume volumes weight mega teus batch film films kgce local us dollar dollars milimeter millimeter millimeters millimetre millimetres series".split())
EN_UNIT_ANCHORS=EN_UNIT_WORDS-{"million","billion","thousand","sq","cu","per","of","foreign","currency","registered","live","kilo","bisect","color","passenger","passengers","p"}
EN_UNIT_ANCHORS -= {"weight","mega","local","us"}


def unit_label(text):
    return re.split(r"[,，]?\s*(?:unless otherwise specified|除另有说明外|另有注明除外)",clean(text),flags=re.I)[0].rstrip(" ,，")


def clean(value):
    if value is None:
        return ""
    if isinstance(value, (int, float)) and not isinstance(value, bool):
        return str(int(value)) if float(value).is_integer() else str(value)
    text = html.unescape(str(value)).replace("\u00a0", " ").replace("\u3000", " ")
    text = unicodedata.normalize("NFC", text).replace("（", "(").replace("）", ")")
    text = re.sub(r"\s+", " ", text).strip()
    text = re.sub(rf"(?<=[{CJK}])\s+(?=[{CJK}])", "", text)
    text = re.sub(rf"([#(])\s+(?=[{CJK}])", r"\1", text)
    text = re.sub(r"\s+\)", ")", text)
    return text


def join_fragments(left, right):
    if not left:
        return right
    if not right:
        return left
    if re.search(r"[A-Za-z0-9%]$", left) and re.match(r"[A-Za-z0-9%]", right):
        return left + " " + right
    if re.search(r"[A-Za-z0-9][,;']$", left) and re.match(r"[A-Za-z0-9]", right):
        return left + " " + right
    if re.search(r"[A-Za-z]$", left) and right.startswith("("):
        return left + " " + right
    return left + right


def is_unit(content):
    text = unit_label(content)
    if not text or QUALIFIER.fullmatch(text):
        return False
    # A nested period qualifier is part of the unit's context, not a new
    # header. Remove it only for recognition; split_unit retains its wording.
    text = re.sub(r"\((?:年底数字|as at end of year)\)", "", text, flags=re.I).strip()
    text = re.sub(r"[,，]\s*as at end of year$", "", text, flags=re.I).strip()
    if text in {"%","‰","℃"}:
        return True
    if re.fullmatch(r"[1-9]\d{0,2}(?:\s\d{3})+",text):
        return True
    if re.fullmatch(r"[\d\s.]+\s+kl\s+oil\s+equivalent",text,re.I):
        return True
    if re.fullmatch(r"%\s*[,，]?\s*p\.?\s*a\.?|%\s+annual|annual\s+%|年息%",text,re.I):
        return True
    if re.fullmatch(r"[\d\s.]+\s*oz\.?",text,re.I):
        return True
    if re.search(r"(?:=|＝)", text):
        return True
    if re.search(r"(?:包括|不包括|不含|含有|其中|以上|以下|见|按.*计算|excluding|including|year.end|balance at|end of)",text,re.I):
        return False
    if re.match(r"^(?:19|20)\d{2}(?:年|\s*(?:-|至|to))",text,re.I) or re.fullmatch(r"(?:19|20)\d{2}",text):
        return False
    if re.fullmatch(r"1/(?:10万|100\s*000)",text):
        return True
    if CN_UNITS.fullmatch(text) and any(word in text for word in CN_UNIT_WORDS):
        return True
    words = re.findall(r"[A-Za-zμ]+",text.lower())
    return bool(words) and all(word in EN_UNIT_WORDS for word in words) and any(word in EN_UNIT_ANCHORS for word in words)


def unknown_scaled_units(text):
    """Conservatively flag scale-and-word units missing from the vocabulary.

    Keep the wording untouched; a review is safer than inventing a unit.
    Year/index and age qualifiers must not be treated as unit candidates.
    """
    result=[]
    for content in PARENS.findall(clean(text)):
        if is_unit(content) or re.match(r"(?:19|20)\d{2}\b|Aged\b",content,re.I):
            continue
        if re.match(r"^(?:\d[\d\s.,]*\s+[A-Za-zμ]|(?:million|billion|thousand)\s+)",content,re.I):
            result.append(content)
    return result


def split_unit(text):
    text = clean(text)
    prefix = re.match(r"^(?:单位|Units?)\s*[:：]\s*(.+)$", text, re.I)
    if prefix:
        unit = clean(prefix.group(1))
        return "", unit_label(unit[1:-1] if unit.startswith("(") and unit.endswith(")") else unit)
    if re.fullmatch(r"[^()=＝]+[=＝]\s*(?:100|1)(?:\.0+)?",text):
        return "",text
    if text.startswith("dB("):
        return "", text
    # A footnote belongs to the caption, not to the unit. Retain it even
    # when the original puts it after a parenthesized unit on another row.
    marker_match = re.search(r"[①-⑳⓪*†‡]+$",text)
    marker = marker_match.group() if marker_match else ""
    body = text[:-len(marker)].rstrip() if marker else text
    if body.endswith(")"):
        depth = 0
        for pos in range(len(body)-1, -1, -1):
            depth += (body[pos] == ")") - (body[pos] == "(")
            if depth == 0 and body[pos] == "(":
                content = body[pos+1:-1]
                if is_unit(content):
                    if content == "柜" and body[:pos].endswith("冰箱"):
                        return text,""
                    return body[:pos].rstrip()+marker,unit_label(content)
                break
    return text, ""


def unit_suffix(unit):
    return (" " if "=" in unit or "＝" in unit else "") + "(" + unit + ")" if unit else ""


def with_unit(label, unit):
    return label + unit_suffix(unit)


HIERARCHY_SEPARATOR = " → "


def join_hierarchy(parts):
    return HIERARCHY_SEPARATOR.join(parts)


def is_generic_unit(unit):
    return clean(unit).casefold() in {"unit", "units"}


def is_identifier_header(value):
    label = split_unit(clean(value))[0]
    return bool(re.search(r'(?:代码|编码)(?:\s+[A-Za-z ]+)?$|\b(?:Code|ID)$', label, re.I))


def is_excel_error(value):
    return isinstance(value,str) and bool(re.fullmatch(
        r'#(?:REF!|DIV/0!|VALUE!|NAME\?|N/A|NUM!|NULL!|SPILL!|CALC!|GETTING_DATA|ERROR:\d+)',value))


def unit_identity(unit):
    """Compare known bilingual units including their scale; never scale data."""
    text = clean(unit).casefold()
    aliases = {
        "人": "person", "person": "person", "persons": "person", "people": "person",
        "户": "household", "household": "household", "households": "household",
        "个": "count", "item": "count", "items": "count", "unit": "count", "units": "count",
        "元": "CNY", "yuan": "CNY", "rmb": "CNY", "cny": "CNY",
        "美元": "USD", "usd": "USD", "us dollar": "USD", "us dollars": "USD",
        "吨": "tonne", "tonne": "tonne", "tonnes": "tonne",
        "%": "percent", "percent": "percent", "percentage": "percent", "‰": "permille",
    }
    if text in aliases:
        return aliases[text], 1
    chinese = re.fullmatch(r"([十百千万亿])(.+)", text)
    if chinese and chinese[2] in aliases:
        scale = {"十": 10, "百": 100, "千": 1000, "万": 10000, "亿": 100000000}[chinese[1]]
        return aliases[chinese[2]], scale
    english = re.fullmatch(r"(10[ ,]?000|1[ ,]?000|100|thousand|million|billion)\s+(.+)", text)
    if english and english[2] in aliases:
        prefix = english[1].replace(" ", "").replace(",", "")
        scale = {"thousand": 1000, "million": 1000000, "billion": 1000000000}.get(prefix)
        return aliases[english[2]], scale if scale is not None else int(prefix)
    return "literal", text


def is_blank(value):
    return value is None or (isinstance(value, str) and not value.strip())


def is_number(value):
    if isinstance(value, (int, float)):
        return not isinstance(value, bool)
    # Recognition only: keep the exact string, including precision and spacing.
    # Exclude codes with leading zeros, ranges, dates, percentages and formulas.
    return isinstance(value, str) and bool(re.fullmatch(
        r"[+\-−]?(?:(?:0|[1-9][0-9]*|[1-9][0-9]{0,2}(?:,[0-9]{3})+)(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+\-]?[0-9]+)?",
        value.strip()))


def indentation(cell):
    raw = str(cell.value or "").replace("\u3000", "  ")
    return cell.indent * 2 + len(raw) - len(raw.lstrip())


def is_note(value):
    return bool(re.match(r"^(?:注[：:\d①一]|注$|注释|资料来源|数据来源|说明[：:]|Notes?\b|Sources?\b)", clean(value), re.I))


def is_metadata(value):
    text = clean(value)
    label, unit = split_unit(text)
    return bool(unit and not label) or is_note(text) or bool(re.match(r"^(?:本表|按当年|按可比|按不变|本资料|数据按|本指标)", text))

