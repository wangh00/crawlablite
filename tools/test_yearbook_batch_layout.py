"""Conditional success/failure directories and safe, bounded original-file retention."""
from io import BytesIO, StringIO
import csv
from pathlib import Path
import struct
import subprocess
import sys
import json
import unittest
from unittest.mock import patch
import zipfile

ROOT = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(ROOT / 'tools'))
from test_yearbook import workbook, archive
from test_yearbook_compat import no_disk_writes
from batch import process, _stored_zip_size, SUCCESS_ENTRY, ORIGINAL_ENTRY
from memory_io import ToolError


def unpack(inputs, events=None):
    events = events if events is not None else []
    output = process(iter(inputs), True, events.append)
    with zipfile.ZipFile(BytesIO(output)) as result:
        return {entry.filename: result.read(entry) for entry in result.infolist()}


def report(payload):
    return list(csv.DictReader(StringIO(payload.decode('utf-8-sig'))))


class BatchLayoutTests(unittest.TestCase):
    def test_all_success_preserves_the_original_parent_layout(self):
        data = workbook()
        result = unpack([('2024/a.xls', data), ('2024/b.xlsx', data)])
        self.assertEqual(set(result), {'解析结果/2024/a.xlsx', '解析结果/2024/b.xlsx', '解析结果/处理清单.csv'})
        self.assertFalse(any(name.startswith(('解析结果/成功/', '解析结果/失败/')) for name in result))
        self.assertEqual([row['导出路径'] for row in report(result['解析结果/处理清单.csv'])], ['2024/a.xlsx', '2024/b.xlsx'])

    def test_partial_failure_adds_one_classification_level_and_keeps_original_bytes(self):
        bad = workbook([['指标', None], [], ['甲', 1]])
        events = []
        result = unpack([('2024/good.xlsx', workbook()), ('2024/review.xlsx', bad)], events)
        self.assertEqual(result['解析结果/2024/失败/review.xlsx'], bad)
        self.assertIn('解析结果/2024/成功/good.xlsx', result)
        self.assertNotIn('解析结果/2024/good.xlsx', result)
        rows = report(result['解析结果/处理清单.csv'])
        self.assertEqual([row['状态'] for row in rows], ['成功', '失败'])
        self.assertEqual([row['导出路径'] for row in rows], ['2024/成功/good.xlsx', '2024/失败/review.xlsx'])
        self.assertEqual([name for name in result if name.endswith('.csv')], ['解析结果/处理清单.csv'])
        self.assertEqual((events[-1]['success'], events[-1]['failed'], events[-1]['completed']), (1, 1, 2))

    def test_failure_before_or_after_success_has_the_same_layout(self):
        good, bad = ('good.xls', workbook()), ('bad.xls', b'broken')
        for items in [[good, bad], [bad, good]]:
            with self.subTest(order=[name for name, _ in items]):
                result = unpack(items)
                self.assertIn('解析结果/成功/good.xlsx', result)
                self.assertEqual(result['解析结果/失败/bad.xls'], bad[1])

    def test_all_failed_has_no_fake_parsed_files(self):
        result = unpack([('bad.xls', b'broken'), ('sub/bad.xlsx', b'also broken')])
        self.assertEqual(result['解析结果/成功/'], b'')
        self.assertEqual(result['解析结果/失败/bad.xls'], b'broken')
        self.assertEqual(result['解析结果/sub/失败/bad.xlsx'], b'also broken')
        self.assertEqual(len(report(result['解析结果/处理清单.csv'])), 2)
        self.assertFalse(any(name.startswith('解析结果/成功/') and not name.endswith('/') for name in result))

    def test_ignored_files_do_not_create_failure_directories(self):
        events = []
        result = unpack([('year.zip', archive([('good.xlsx', workbook()), ('readme.txt', b'note')]))], events)
        self.assertIn('解析结果/year/good.xlsx', result)
        self.assertNotIn('解析结果/失败/', result)
        self.assertEqual((events[-1]['success'], events[-1]['failed'], events[-1]['ignored']), (1, 0, 1))

    def test_nested_relative_directories_are_preserved_in_each_category(self):
        data = archive([('2024/a.xls', workbook()), ('2024/b.xls', b'broken')])
        result = unpack([('year.zip', archive([('nested.zip', data)]))])
        self.assertIn('解析结果/year/nested/2024/成功/a.xlsx', result)
        self.assertEqual(result['解析结果/year/nested/2024/失败/b.xls'], b'broken')

    def test_duplicate_and_case_colliding_originals_never_overwrite(self):
        result = unpack([('A/bad.xlsx', b'first'), ('a/BAD.xlsx', b'second')])
        originals = {name: data for name, data in result.items() if name.lower().endswith('.xlsx')}
        self.assertEqual(set(originals.values()), {b'first', b'second'})
        self.assertEqual(len({name.casefold() for name in originals}), 2)
        self.assertTrue(any('/失败_2/' in name for name in originals))
        self.assertEqual({name.split('/')[1] for name in originals}, {'A', 'a'})

    def test_report_names_and_file_directory_collisions_are_resolved(self):
        result = unpack([('处理清单.csv/a.xlsx', workbook()), ('foo.xls', workbook()), ('foo.xlsx/a.xlsx', workbook())])
        self.assertIn('解析结果/处理清单_2.csv', result)
        self.assertIn('解析结果/处理清单.csv/a.xlsx', result)
        self.assertIn('解析结果/foo_2.xlsx', result)
        self.assertIn('解析结果/foo.xlsx/a.xlsx', result)
        result = unpack([('失败清单.csv/bad.xlsx', b'broken')])
        self.assertEqual(result['解析结果/失败清单.csv/失败/bad.xlsx'], b'broken')
        self.assertEqual([name for name in result if name.endswith('.csv')], ['解析结果/处理清单.csv'])

    def test_unsafe_archives_are_reported_without_copying_unsafe_members(self):
        result = unpack([('bad.zip', archive([('good.xlsx', workbook()), ('../escape.xlsx', workbook())])),
                         ('safe.xlsx', workbook())])
        self.assertIn('解析结果/成功/safe.xlsx', result)
        self.assertFalse(any('escape' in name or name.endswith('.zip') for name in result))
        self.assertFalse(any('..' in name.split('/') for name in result))
        self.assertEqual(sum(row['状态']=='失败' for row in report(result['解析结果/处理清单.csv'])), 1)
        self.assertFalse(any('/bad/' in name for name in result))

    def test_original_retention_never_crowds_out_successful_results(self):
        limit = 12000
        with patch('batch.MAX_OUTPUT', limit), patch('memory_io.MAX_OUTPUT', limit):
            result = unpack([('good.xlsx', workbook()), ('bad.xlsx', b'broken' * 4000)])
        self.assertIn('解析结果/成功/good.xlsx', result)
        self.assertNotIn('解析结果/失败/bad.xlsx', result)
        failure = next(row for row in report(result['解析结果/处理清单.csv']) if row['状态']=='失败')
        self.assertEqual(failure['导出路径'], '')
        self.assertIn('原文件未附', failure['说明'])

    def test_combined_success_output_is_still_bounded(self):
        with patch('batch.MAX_OUTPUT', 4), patch('batch.convert', return_value=b'12345'):
            with self.assertRaises(ToolError) as caught:
                process(iter([('a.xlsx', b'source')]), True, lambda event: None)
        self.assertEqual(caught.exception.code, 'limit_exceeded')

    def test_zip_size_estimate_matches_actual_unicode_archive_size(self):
        entries = [('解析结果/成功/', b'', b''), ('解析结果/成功/中文.xlsx', b'content', SUCCESS_ENTRY),
                   ('解析结果/失败/原件.xlsx', b'original', ORIGINAL_ENTRY), ('解析结果/处理清单.csv', b'\xef\xbb\xbfreport', b'')]
        output = BytesIO()
        with zipfile.ZipFile(output, 'w', zipfile.ZIP_STORED, allowZip64=False) as result:
            for name, data, comment in entries:
                entry=zipfile.ZipInfo(name);entry.comment=comment
                result.writestr(entry, data)
        self.assertEqual(len(output.getvalue()), _stored_zip_size(entries))

    def test_partial_conversion_remains_memory_only(self):
        good = workbook()
        with no_disk_writes():
            result = unpack([('good.xlsx', good), ('bad.xlsx', b'broken')])
        self.assertIn('解析结果/失败/bad.xlsx', result)

    def test_worker_binary_protocol_returns_the_same_conditional_structure(self):
        files = [('good.xlsx', workbook()), ('bad.xlsx', b'broken')]
        metadata = json.dumps({'mode': 'batch', 'numbered': True, 'files': [{'name': name, 'size': len(data)} for name, data in files]}).encode()
        result = subprocess.run([sys.executable, '-I', '-B', '-X', 'utf8', str(ROOT / 'tools/yearbook/worker.py')],
                                input=struct.pack('>I', len(metadata)) + metadata + b''.join(data for _, data in files), capture_output=True, timeout=20)
        self.assertEqual(result.returncode, 0, result.stderr.decode())
        events = [json.loads(line) for line in result.stderr.decode().splitlines()]
        self.assertEqual((events[-1]['success'], events[-1]['failed']), (1, 1))
        with zipfile.ZipFile(BytesIO(result.stdout)) as output:
            self.assertIn('解析结果/成功/good.xlsx', output.namelist())
            self.assertEqual(output.read('解析结果/失败/bad.xlsx'), b'broken')

    def test_only_the_direct_parent_with_failures_is_classified(self):
        result = unpack([('年鉴/A/good.xls', workbook()), ('年鉴/A/bad.xls', b'broken'),
                         ('年鉴/A/子目录/child.xls', workbook()), ('年鉴/B/other.xls', workbook())])
        self.assertIn('解析结果/年鉴/A/成功/good.xlsx', result)
        self.assertEqual(result['解析结果/年鉴/A/失败/bad.xls'], b'broken')
        self.assertIn('解析结果/年鉴/A/子目录/child.xlsx', result)
        self.assertIn('解析结果/年鉴/B/other.xlsx', result)
        self.assertNotIn('解析结果/成功/', result)
        rows = report(result['解析结果/处理清单.csv'])
        self.assertEqual(len(rows), 4)
        self.assertEqual([row['状态'] for row in rows].count('成功'), 3)
        self.assertEqual([row['状态'] for row in rows].count('失败'), 1)
        self.assertEqual([name for name in result if name.endswith('.csv')], ['解析结果/处理清单.csv'])

    def test_original_folders_named_success_or_failure_are_never_renamed(self):
        result = unpack([('A/good.xls', workbook()), ('A/bad.xls', b'broken'),
                         ('A/成功/source.xls', workbook()), ('A/失败/source.xls', workbook())])
        self.assertIn('解析结果/A/成功/source.xlsx', result)
        self.assertIn('解析结果/A/失败/source.xlsx', result)
        self.assertIn('解析结果/A/成功_2/good.xlsx', result)
        self.assertEqual(result['解析结果/A/失败_2/bad.xls'], b'broken')

    def test_scan_failures_only_classify_their_own_parent(self):
        result = unpack([('A/bad.zip', b'broken archive'), ('A/good.xls', workbook()), ('B/good.xls', workbook())])
        self.assertIn('解析结果/A/成功/good.xlsx', result)
        self.assertIn('解析结果/A/失败/', result)
        self.assertIn('解析结果/B/good.xlsx', result)
        self.assertFalse(any(name.endswith('.zip') for name in result))
        rows = report(result['解析结果/处理清单.csv'])
        self.assertEqual(sorted(row['状态'] for row in rows), ['失败', '成功', '成功'])

    def test_entry_metadata_identifies_outputs_without_an_extra_manifest(self):
        data = process(iter([('A/good.xls', workbook()), ('A/bad.xlsx', b'broken'), ('B/失败/good.xls', workbook())]), True, lambda event: None)
        with zipfile.ZipFile(BytesIO(data)) as result:
            self.assertEqual(result.getinfo('解析结果/A/成功/good.xlsx').comment, SUCCESS_ENTRY)
            self.assertEqual(result.getinfo('解析结果/A/失败/bad.xlsx').comment, ORIGINAL_ENTRY)
            self.assertEqual(result.getinfo('解析结果/B/失败/good.xlsx').comment, SUCCESS_ENTRY)
            self.assertEqual([entry.filename for entry in result.infolist() if entry.filename.endswith('.csv')], ['解析结果/处理清单.csv'])


if __name__ == '__main__':
    unittest.main(verbosity=2)
