"""Units, lossless numeric-text recognition, hierarchy display and hidden markers."""
from contextlib import ExitStack
from hashlib import sha256
from io import BytesIO
import builtins
import copy
import io
import json
from pathlib import Path
import struct
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch
from xml.etree import ElementTree as ET
import zipfile

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / 'tools'))
from test_yearbook import workbook, archive, USER_FIXTURE, LEGACY_FIXTURES
from memory_io import convert, read_memory, ToolError
from batch import process
from openpyxl import load_workbook
from yearbook_parser import parse_workbook
from yearbook_parser.parser import parse_grid
from yearbook_parser.readers import read_workbook
from yearbook_parser.model import Cell, Grid
from yearbook_parser.text import is_number, unit_identity


def values(data):
    book = load_workbook(BytesIO(data))
    try:
        return [list(sheet.values) for sheet in book.worksheets]
    finally:
        book.close()


def table(rows, merges=(), options=None):
    grid = read_memory(workbook(rows, merges), 'source.xlsx')[0]
    return parse_grid(grid, 'source.xlsx', '', options or {})


def append_sheet(data, name='CNKI', state='hidden', rows=None):
    rows = rows or [['http://www.cnki.net/']]
    with zipfile.ZipFile(BytesIO(data)) as source, zipfile.ZipFile(BytesIO(workbook(rows))) as extra:
        members = {entry.filename: source.read(entry) for entry in source.infolist()}
        members['xl/worksheets/sheet2.xml'] = extra.read('xl/worksheets/sheet1.xml')
    main = 'http://schemas.openxmlformats.org/spreadsheetml/2006/main'
    rel = 'http://schemas.openxmlformats.org/officeDocument/2006/relationships'
    document = ET.fromstring(members['xl/workbook.xml'])
    ET.SubElement(document.find(f'{{{main}}}sheets'), f'{{{main}}}sheet',
                  {'name': name, 'sheetId': '2', 'state': state, f'{{{rel}}}id': 'rId2'})
    members['xl/workbook.xml'] = ET.tostring(document)
    document = ET.fromstring(members['xl/_rels/workbook.xml.rels'])
    ns = 'http://schemas.openxmlformats.org/package/2006/relationships'
    ET.SubElement(document, f'{{{ns}}}Relationship',
                  {'Id': 'rId2', 'Type': rel + '/worksheet', 'Target': 'worksheets/sheet2.xml'})
    members['xl/_rels/workbook.xml.rels'] = ET.tostring(document)
    document = ET.fromstring(members['[Content_Types].xml'])
    ns = 'http://schemas.openxmlformats.org/package/2006/content-types'
    ET.SubElement(document, f'{{{ns}}}Override', {'PartName': '/xl/worksheets/sheet2.xml',
                  'ContentType': 'application/vnd.openxmlformats-officedocument.spreadsheetml.worksheet+xml'})
    members['[Content_Types].xml'] = ET.tostring(document)
    output = BytesIO()
    with zipfile.ZipFile(output, 'w', zipfile.ZIP_DEFLATED) as result:
        for name, content in members.items():
            result.writestr(name, content)
    return output.getvalue()


def no_disk_writes():
    stack = ExitStack()
    def checked(original):
        def call(file, mode='r', *args, **kwargs):
            if any(flag in str(mode) for flag in ('w', 'a', 'x', '+')):
                raise AssertionError('Unexpected write: ' + str(file))
            return original(file, mode, *args, **kwargs)
        return call
    stack.enter_context(patch('builtins.open', checked(builtins.open)))
    stack.enter_context(patch('io.open', checked(io.open)))
    for name in ['NamedTemporaryFile', 'TemporaryFile', 'SpooledTemporaryFile', 'mkstemp', 'mkdtemp']:
        stack.enter_context(patch.object(tempfile, name, side_effect=AssertionError('Unexpected tempfile')))
    return stack


class UnitTests(unittest.TestCase):
    def test_explicit_unit_beats_bare_placeholder_in_either_order(self):
        for prefix in [['单位：个', '(unit)'], ['(units)', '单位：个']]:
            with self.subTest(prefix=prefix):
                rows = [[prefix[0]], [prefix[1]], ['地区', '企业数'], [], ['甲', '10']]
                parsed = table(rows)
                self.assertEqual(parsed.status, 'ok')
                self.assertEqual(parsed.fields[1].unit, '个')
                self.assertTrue(any(i.code == 'unit_placeholder' and i.cells == ['A1', 'A2'] for i in parsed.issues))
                self.assertEqual(values(convert(workbook(rows), 'source.xlsx'))[0], [('地区', '企业数(个)'), ('甲', '10')])

    def test_known_bilingual_aliases_compare_scale_without_changing_values(self):
        for chinese, english in [('人', 'persons'), ('万人', '10 000 persons'), ('户', 'households')]:
            with self.subTest(unit=chinese):
                self.assertEqual(unit_identity(chinese), unit_identity(english))
                rows = [['单位：' + chinese], ['(' + english + ')'], ['地区', '数量'], [], ['甲', '1.2300']]
                parsed = table(rows)
                self.assertEqual(parsed.status, 'ok')
                self.assertEqual(parsed.fields[1].unit, chinese)
                self.assertEqual(parsed.records[0].values[1], '1.2300')

    def test_real_unit_or_scale_conflicts_still_block_export(self):
        for first, second in [('人', '万人'), ('人', '个'), ('元', '美元')]:
            with self.subTest(units=(first, second)):
                rows = [['单位：' + first], ['单位：' + second], ['地区', '数量'], [], ['甲', '10']]
                parsed = table(rows)
                self.assertEqual(parsed.status, 'review')
                self.assertTrue(any(i.code == 'conflicting_global_units' for i in parsed.issues))
                with self.assertRaises(ToolError) as caught:
                    convert(workbook(rows), 'source.xlsx')
                self.assertIn('计量单位', caught.exception.message)
        parsed = table([['地区', '数量(人)'], [None, '数量(万人)'], [], ['甲', '10']])
        self.assertEqual(parsed.status, 'review')
        self.assertTrue(any(i.code == 'conflicting_column_units' for i in parsed.issues))
        self.assertNotEqual(unit_identity('亿元'), unit_identity('100 million yuan'))

    def test_generic_only_units_are_not_guessed_as_counts(self):
        parsed = table([['(unit)'], ['地区', '数量'], [], ['甲', '10']])
        self.assertEqual(parsed.status, 'review')
        self.assertEqual(parsed.fields[1].unit, '')
        self.assertTrue(any(i.code == 'unspecified_unit' for i in parsed.issues))

    def test_explicit_column_units_override_table_defaults(self):
        rows = [['单位：个'], ['地区', '人数(人)', '比重(%)'], [], ['甲', '10', '5.00']]
        parsed = table(rows)
        self.assertEqual(parsed.status, 'ok')
        self.assertEqual([(f.name, f.unit) for f in parsed.fields], [('地区', ''), ('人数(人)', '人'), ('比重(%)', '%')])
        rows[0] = ['(unit)']
        self.assertEqual(table(rows).status, 'ok')

    def test_generic_column_unit_inherits_concrete_parent_or_table_unit(self):
        parsed = table([['单位：人'], ['地区', '人数(unit)'], [], ['甲', '10']])
        self.assertEqual(parsed.status, 'ok')
        self.assertEqual(parsed.fields[1].name, '人数(人)')

    def test_leaf_units_and_explicit_rules_take_precedence(self):
        rows = [['单位：个'], ['地区', '人口(万人)', None], [None, '男(人)', '女(人)'], [], ['甲', 1, 2]]
        parsed = table(rows, ['A2:A3', 'B2:C2'])
        self.assertEqual(parsed.status, 'ok')
        self.assertEqual([f.unit for f in parsed.fields], ['', '人', '人'])
        parsed = table(rows, ['A2:A3', 'B2:C2'], {'column_units': {'B': '户'}})
        self.assertEqual(parsed.fields[1].unit, '户')
        self.assertEqual(parsed.fields[1].unit_source, 'rule')


class HierarchyAndTextTests(unittest.TestCase):
    def test_numeric_text_recognition_does_not_coerce_or_strip_source_values(self):
        rows = [['编码', '数值'], [], ['0012', '33570060'], ['0007', '1.2300'], ['0008', '-3.00'],
                ['0009', '1,234.50'], ['0010', ' 0 '], ['0011', None]]
        parsed = table(rows)
        self.assertEqual(parsed.status, 'ok')
        self.assertTrue(parsed.checks['source_binding_exact'])
        self.assertEqual(parsed.checks['numeric_metric_cells_covered'], 5)
        self.assertEqual(values(convert(workbook(rows), 'source.xlsx'))[0], [tuple(rows[0])] + [tuple(r) for r in rows[2:]])
        for value in [True, False, '0012', '15-64', '2024-01-01', '12%', '=1+1', '1,2', 'NaN', 'Infinity']:
            self.assertFalse(is_number(value), repr(value))
        for value in ['0', '-0.50', '.5', '1e-3', '1,234.50', '−3', ' 42 ']:
            self.assertTrue(is_number(value), repr(value))

    def test_hyphens_inside_source_labels_are_not_hierarchy_delimiters(self):
        rows = [['地区', '人口', None], [None, '15-64岁', '65岁及以上'], [], ['甲', '123', '45']]
        parsed = table(rows, ['A1:A2', 'B1:C1'])
        self.assertEqual(parsed.status, 'ok')
        self.assertEqual(parsed.fields[1].path, ['人口', '15-64岁'])
        self.assertEqual(parsed.fields[1].name, '人口 → 15-64岁')
        self.assertEqual(values(convert(workbook(rows, ['A1:A2', 'B1:C1']), 'source.xlsx'))[0][0],
                         ('地区', '人口 → 15-64岁', '人口 → 65岁及以上'))

    def test_numbering_uses_new_separator_and_preserves_structured_paths(self):
        rows = [['地区', 'x', 'y'], [], ['甲', 1, 2]]
        parsed = table(rows, options={'column_paths': {'B': ['A-B', 'C'], 'C': ['A', 'B-C']}})
        self.assertEqual([f.name for f in parsed.fields[1:]], ['A-B → C', 'A → B-C'])
        parsed = table(rows, options={'column_paths': {'B': ['人口', '15-64岁'], 'C': ['人口', '15-64岁']}, 'number_duplicate_fields': True})
        self.assertEqual([f.name for f in parsed.fields[1:]], ['人口 → 15-64岁[1]', '人口 → 15-64岁[2]'])
        self.assertEqual(parsed.fields[1].path, ['人口', '15-64岁'])
        parsed = table(rows, options={'column_paths': {'B': ['A → B', 'C-D']}})
        self.assertEqual(parsed.fields[1].path, ['A → B', 'C-D'])

    def test_flattened_row_groups_use_arrow_without_touching_literal_hyphens(self):
        grid = Grid('Sheet1', [[Cell('指标'), Cell('数量')], [], [Cell('一级A-B'), Cell()],
                               [Cell('子C-D', indent=1), Cell('10')]])
        parsed = parse_grid(grid, 'source.xlsx', '', {})
        self.assertEqual(parsed.status, 'ok')
        self.assertEqual(parsed.records[0].values, ['一级A-B → 子C-D', '10'])


class HiddenSheetTests(unittest.TestCase):
    def test_only_hidden_pure_cnki_link_pages_are_skipped(self):
        for state in ['hidden', 'veryHidden']:
            data = append_sheet(workbook(), state=state)
            self.assertEqual(len(read_memory(data, 'source.xlsx')), 1)
            self.assertEqual(len(values(convert(data, 'source.xlsx'))), 1)
            with tempfile.TemporaryDirectory() as directory:
                path = Path(directory) / 'source.xlsx';path.write_bytes(data)
                self.assertEqual(len(read_workbook(path)), 1)

    def test_visible_other_named_or_non_marker_sheets_are_not_silently_skipped(self):
        for name, state, rows in [('CNKI', 'visible', [['http://www.cnki.net/']]),
                                  ('Other', 'hidden', [['http://www.cnki.net/']]),
                                  ('CNKI', 'hidden', [['http://www.cnki.net/', 123]]),
                                  ('CNKI', 'hidden', [['http://www.cnki.net/extra']])]:
            with self.subTest(name=name, state=state, rows=rows):
                self.assertEqual(len(read_memory(append_sheet(workbook(), name, state, rows), 'source.xlsx')), 2)

    def test_real_hidden_data_is_exported_even_when_named_cnki(self):
        for name in ['CNKI', 'Other']:
            data = append_sheet(workbook(), name=name, rows=[['项目', '数量'], [], ['乙', '2']])
            result = values(convert(data, 'source.xlsx'))
            self.assertEqual(len(result), 2)
            self.assertEqual(result[1], [('项目', '数量'), ('乙', '2')])


class RealSourceTests(unittest.TestCase):
    def source(self):
        source = USER_FIXTURE
        if not source.exists():
            self.skipTest('User fixture unavailable')
        data = source.read_bytes()
        if sha256(data).hexdigest() != 'a27812fd42090ee7ed2820b759e33fdb0f9cfa3f383945112c19bde4f81fef13':
            self.skipTest('User fixture changed')
        return source, data

    def test_encrypted_user_workbook_converts_losslessly_without_disk_writes(self):
        source, data = self.source()
        with no_disk_writes():
            output = convert(data, source.name)
        grid = read_memory(data, source.name)[0]
        book = load_workbook(BytesIO(output))
        try:
            self.assertEqual(book.sheetnames, ['1'])
            self.assertEqual((book.active.max_row, book.active.max_column), (33, 12))
            expected = [tuple([grid.value(r, 0).strip(), grid.value(r, 1).strip()] + grid.row(r)[2:]) for r in range(7, 39)]
            self.assertEqual(list(book.active.values)[1:], expected)
            headers = list(book.active.values)[0]
            self.assertEqual(headers[:2], ('地区', 'Region'))
            self.assertTrue(all(h.endswith('(个)') for h in headers[2:]))
            self.assertIn('Share- holding', headers[5])
            self.assertIn(' → ', headers[3])
        finally:
            book.close()
        self.assertEqual(source.read_bytes(), data)

    def test_encrypted_workbook_succeeds_through_worker_and_batch_protocols(self):
        source, data = self.source()
        metadata = json.dumps({'mode': 'single', 'numbered': True, 'files': [{'name': source.name, 'size': len(data)}]}).encode()
        process_result = subprocess.run([sys.executable, '-I', '-B', '-X', 'utf8', str(ROOT / 'tools/yearbook/worker.py')],
                                        input=struct.pack('>I', len(metadata)) + metadata + data, capture_output=True, timeout=20)
        self.assertEqual(process_result.returncode, 0, process_result.stderr.decode())
        self.assertEqual(len(values(process_result.stdout)[0]), 33)
        events = [json.loads(line) for line in process_result.stderr.decode().splitlines()]
        self.assertEqual(events[-1]['success'], 1)
        output = process(iter([('sample.zip', archive([(source.name, data)]))]), True, lambda event: None)
        with zipfile.ZipFile(BytesIO(output)) as result:
            workbooks = [name for name in result.namelist() if name.endswith('.xlsx')]
            self.assertEqual(len(workbooks), 1)
            self.assertEqual(len(values(result.read(workbooks[0]))[0]), 33)

    @unittest.skipUnless((LEGACY_FIXTURES / 'C01-01.xls').exists(), 'Legacy sources unavailable')
    def test_legacy_samples_match_frozen_prechange_semantics(self):
        baseline = json.loads((ROOT / 'tools/fixtures/yearbook-legacy.json').read_text(encoding='utf-8'))
        for name, expected in baseline.items():
            with self.subTest(source=name):
                source = LEGACY_FIXTURES / name
                self.assertEqual(sha256(source.read_bytes()).hexdigest(), expected['source_sha256'])
                tables = parse_workbook(source, number_duplicate_fields=True)
                payload = [copy.deepcopy(t.to_dict()) for t in tables]
                for parsed in payload:
                    parsed.pop('source_file')
                    for field in parsed['fields']:
                        field.pop('name')  # The display separator is the one intentional change.
                digest = sha256(json.dumps(payload, ensure_ascii=False, sort_keys=True, separators=(',', ':')).encode()).hexdigest()
                self.assertEqual(digest, expected['semantic_sha256'])
                names = [[f.name for f in t.fields] for t in tables]
                self.assertEqual(sha256(json.dumps(names, ensure_ascii=False, separators=(',', ':')).encode()).hexdigest(),
                                 expected['display_sha256'])
                self.assertTrue(all(t.status == 'ok' for t in tables))
                self.assertEqual(values(convert(source.read_bytes(), name)),
                                 [[tuple(f.name for f in t.fields)] + [tuple(r.values) for r in t.records] for t in tables])


if __name__ == '__main__':
    unittest.main(verbosity=2)
