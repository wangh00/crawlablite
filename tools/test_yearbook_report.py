"""Diagnostic rows are bounded display metadata, not a new export format."""
import csv
from io import BytesIO, StringIO
import unittest
import zipfile

from test_yearbook import workbook
from batch import process
from memory_io import ToolError, convert


class YearbookReportTests(unittest.TestCase):
    def test_mixed_report_does_not_change_archive_or_csv(self):
        unclear = workbook([['(unit)'], ['地区', '数量'], [], ['甲', '10']])
        inputs = [('统计/正常.xlsx', workbook()), ('统计/单位.xlsx', unclear),
                  ('统计/损坏.xlsx', b'not Excel')]
        rows, progress = [], []
        result = process(inputs, True, progress.append, rows.append)
        self.assertEqual(result, process(inputs, True, lambda _: None))
        by_name = {row['source']: row for row in rows}
        self.assertEqual(rows[0]['status'], 'review', 'issues should be sent before successes')
        review = by_name['统计/单位.xlsx']
        self.assertEqual((review['status'], review['code']), ('review', 'unspecified_unit'))
        self.assertIn({'sheet': 'Sheet1', 'cell': 'A1'}, review['locations'])
        self.assertEqual(by_name['统计/损坏.xlsx']['status'], 'failed')
        self.assertEqual(by_name['统计/正常.xlsx']['status'], 'success')
        self.assertEqual((progress[-1]['success'], progress[-1]['failed']), (1, 2))
        with zipfile.ZipFile(BytesIO(result)) as archive:
            self.assertEqual([name for name in archive.namelist() if name.endswith('.csv')],
                             ['解析结果/处理清单.csv'])
            self.assertNotIn('解析结果/统计/成功/单位.xlsx', archive.namelist())
            self.assertEqual(archive.read('解析结果/统计/失败/单位.xlsx'), unclear)
            report = list(csv.reader(StringIO(archive.read('解析结果/处理清单.csv').decode('utf-8-sig'))))
            self.assertEqual(report[0], ['原始路径', '状态', '导出路径', '说明'])
            self.assertEqual({row[0]: row[1] for row in report[1:]},
                             {'统计/正常.xlsx': '成功', '统计/单位.xlsx': '失败', '统计/损坏.xlsx': '失败'})

    def test_formula_cache_is_a_failure_with_exact_location(self):
        with self.assertRaises(ToolError) as failure:
            convert(workbook(formula=True), '公式.xlsx')
        row = failure.exception.file_result('公式.xlsx')
        self.assertEqual((row['status'], row['code']), ('failed', 'formula_cache'))
        self.assertEqual(row['locations'], [{'sheet': 'Sheet1', 'cell': 'B4'}])

    def test_no_workbook_report_has_no_fake_filenames(self):
        rows = []
        process([('README.txt', b'not a workbook')], True, lambda _: None, rows.append)
        self.assertEqual(len(rows), 1)
        self.assertEqual((rows[0]['source'], rows[0]['status'], rows[0]['code']), ('', 'failed', 'no_workbooks'))


if __name__ == '__main__':
    unittest.main()
