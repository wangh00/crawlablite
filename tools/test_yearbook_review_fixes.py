"""Review regressions: leading missing rows, identifier units, errors and audit text."""
from io import BytesIO
import csv
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
import unittest
import zipfile

ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'tools'))
from test_yearbook import workbook
from test_yearbook_continuations import source_grid
from test_yearbook_compat import no_disk_writes
from memory_io import convert,read_memory,ToolError
from batch import process
from yearbook_parser.model import Cell,Grid
from yearbook_parser.parser import parse_grid
from openpyxl import load_workbook


def parsed(rows,merges=(),options=None):
    grid,=read_memory(workbook(rows,merges),'sample.xlsx')
    return parse_grid(grid,'sample.xlsx','',options or {'number_duplicate_fields':True})


def exported(data):
    book=load_workbook(BytesIO(convert(data,'sample.xlsx')))
    try:return {s.title:list(s.values) for s in book.worksheets}
    finally:book.close()


def error_cell(data,ref='B4',error='#DIV/0!'):
    from xml.etree import ElementTree as ET
    out=BytesIO();ns='http://schemas.openxmlformats.org/spreadsheetml/2006/main'
    with zipfile.ZipFile(BytesIO(data)) as src,zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED) as dst:
        for item in src.infolist():
            value=src.read(item)
            if item.filename=='xl/worksheets/sheet1.xml':
                root=ET.fromstring(value);cell=root.find('.//{'+ns+'}c[@r="'+ref+'"]')
                cell.clear();cell.set('r',ref);cell.set('t','e');ET.SubElement(cell,'{'+ns+'}v').text=error
                value=ET.tostring(root)
            dst.writestr(item,value)
    return out.getvalue()


class ReviewFixTests(unittest.TestCase):
    def test_first_missing_record_is_not_absorbed_into_header(self):
        for missing in [None,'—','-','...']:
            with self.subTest(missing=missing):
                result=parsed([['地区','人口(人)'],['甲',missing],['乙',10],['丙',20]])
                self.assertEqual(result.status,'ok')
                self.assertEqual([f.name for f in result.fields],['地区','人口(人)'])
                self.assertEqual([r.values for r in result.records],[['甲',missing],['乙',10],['丙',20]])
                self.assertTrue(result.checks['source_binding_exact'])

    def test_multiple_leading_missing_records_and_zero_survive(self):
        result=parsed([['地区','人口(人)'],['甲',None],['乙',None],['丙',0],['丁',2]])
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['甲','乙','丙','丁'])
        self.assertEqual(result.records[2].values[1],0)

    def test_bilingual_leading_missing_record_survives(self):
        result=parsed([['地区','Region','人口(人)'],['甲','Alpha',None],['乙','Beta',10]])
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values for r in result.records],[['甲','Alpha',None],['乙','Beta',10]])

    def test_ambiguous_unseparated_empty_row_requires_review(self):
        result=parsed([['地区','数量'],['可能是换行标题',None],['乙',10]])
        self.assertEqual(result.status,'review')
        self.assertIn('ambiguous_leading_empty_rows',[i.code for i in result.issues])

    def test_vertical_header_merge_is_not_split_to_force_success(self):
        result=parsed([['地区','人口(人)'],['甲',None],['乙',10]],['B1:B2'])
        self.assertEqual(result.status,'review')
        self.assertIn('ambiguous_leading_empty_rows',[i.code for i in result.issues])

    def test_explicit_header_boundary_keeps_its_meaning(self):
        rows=[['地区','数量'],['标题续行',None],['乙',10]]
        result=parsed(rows,options={'header_start':1,'header_end':2,'data_start':3})
        self.assertEqual(result.status,'ok')
        self.assertEqual(len(result.records),1)

    def test_blank_separator_and_wrapped_headers_still_work(self):
        result=parsed([['地区','人口'],[None,'总量(人)'],[],['甲',None],['乙',10]])
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values for r in result.records],[['甲',None],['乙',10]])

    def test_numeric_identifiers_never_inherit_global_measurement_unit(self):
        for codes in [('130102','130104'),('001302','001304'),(130102,130104)]:
            with self.subTest(codes=codes):
                result=parsed([['单位：人'],['地区','代码','人口'],[],['甲',codes[0],10],['乙',codes[1],20]])
                self.assertEqual(result.status,'ok')
                self.assertEqual((result.fields[1].name,result.fields[1].unit,result.fields[1].dimension),('代码','',True))
                self.assertEqual([r.values[1] for r in result.records],list(codes))

    def test_nonleading_identifier_and_english_code_are_dimensions(self):
        result=parsed([['Units: persons'],['Region','Population','Region Code'],[],['Alpha',10,'001'],['Beta',20,'002']])
        self.assertEqual(result.status,'ok')
        self.assertTrue(result.fields[2].dimension)
        self.assertEqual(result.fields[2].unit,'')
        self.assertFalse(result.fields[1].dimension)

    def test_id_and_entirely_blank_identifier_columns_are_dimensions(self):
        for header in ['ID','代码','行政区划代码','Region Code']:
            for codes in [(None,None),('001','002')]:
                result=parsed([['单位：人'],['地区',header,'人口'],[],['甲',codes[0],10],['乙',codes[1],20]])
                with self.subTest(header=header,codes=codes):
                    self.assertEqual(result.status,'ok')
                    self.assertTrue(result.fields[1].dimension)
                    self.assertEqual(result.fields[1].unit,'')

    def test_numeric_identifier_in_continuations_is_a_dimension(self):
        grid=source_grid([(0,0,'1-1 示例',['地区','代码','甲指标(人)'],[['甲','001',10],['乙','002',20]]),
                          (0,5,'1-1 续表1',['地区','代码','乙指标(人)'],[['甲','001',30],['乙','002',40]])])
        result=parse_grid(grid,'sample.xlsx','',{})
        self.assertEqual(result.status,'ok')
        self.assertTrue(result.fields[1].dimension)
        self.assertEqual(result.fields[1].unit,'')
        self.assertEqual(result.records[0].values,['甲','001',10,30])

    def test_conflicting_identifier_in_parallel_blocks_requires_review(self):
        grid=source_grid([(0,0,'1-1 示例',['地区','代码','甲指标'],[['甲','001',10],['乙','002',20]]),
                          (0,5,'1-1 续表1',['地区','代码','乙指标'],[['甲','999',30],['乙','002',40]])])
        result=parse_grid(grid,'sample.xlsx','',{})
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_identifier_mismatch',[i.code for i in result.issues])

    def test_plain_and_continuation_excel_errors_both_block_export(self):
        grid=source_grid([(0,0,'1-1 示例',['地区','甲指标'],[['甲',10],['乙',0]]),
                          (0,4,'1-1 续表1',['地区','乙指标'],[['甲',20],['乙',30]])])
        cases=[workbook([['地区','数量'],[],['甲',10],['乙',0]]),workbook([[c.value for c in row] for row in grid.cells])]
        for data in cases:
            with self.subTest(continued=data==cases[1]),self.assertRaises(ToolError) as caught:
                convert(error_cell(data),'sample.xlsx')
            self.assertIn('Excel',caught.exception.message)
            self.assertIn('B4',caught.exception.message)

    def test_error_before_first_numeric_record_cannot_hide_in_headers(self):
        data=error_cell(workbook([['地区','数量'],['甲',0],['乙',10]]),ref='B2')
        with self.assertRaises(ToolError) as caught:convert(data,'sample.xlsx')
        self.assertIn('Excel',caught.exception.message)

    def test_error_only_sheet_and_new_error_tokens_are_still_actionable(self):
        for error in ['#DIV/0!','#SPILL!','#BLOCKED!']:
            data=error_cell(workbook([['地区','数量'],['甲',0]]),ref='B2',error=error)
            with self.subTest(error=error),self.assertRaises(ToolError) as caught:convert(data,'sample.xlsx')
            self.assertIn('Excel',caught.exception.message);self.assertIn('B2',caught.exception.message)

    def test_error_type_is_preserved_for_formula_cache_errors(self):
        data=error_cell(workbook([['地区','数量'],[],['甲',10],['乙',0]]))
        out=BytesIO()
        with zipfile.ZipFile(BytesIO(data)) as src,zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED) as dst:
            for item in src.infolist():
                content=src.read(item)
                if item.filename=='xl/worksheets/sheet1.xml':
                    from xml.etree import ElementTree as ET
                    ns='http://schemas.openxmlformats.org/spreadsheetml/2006/main'
                    root=ET.fromstring(content);cell=root.find('.//{'+ns+'}c[@r="B4"]')
                    ET.SubElement(cell,'{'+ns+'}f').text='1/0';content=ET.tostring(root)
                dst.writestr(item,content)
        grid,=read_memory(out.getvalue(),'formula.xlsx')
        self.assertTrue(grid.cell(3,1).error)
        with self.assertRaises(ToolError):convert(out.getvalue(),'formula.xlsx')

    def test_literal_error_like_header_is_not_a_typed_excel_error(self):
        data=workbook([['地区','#N/A'],['甲',10],['乙',20]])
        self.assertEqual(exported(data)['Sheet1'],[('地区','#N/A'),('甲',10),('乙',20)])

    def test_literal_identifier_marker_is_not_a_typed_excel_error(self):
        data=workbook([['地区','代码','数量'],['甲','#N/A',10],['乙','001',20]])
        self.assertEqual(exported(data)['Sheet1'],[('地区','代码','数量'),('甲','#N/A',10),('乙','001',20)])

    def test_legacy_metric_error_token_policy_is_shared_by_continuations(self):
        grid=source_grid([(0,0,'1-1 示例',['地区','甲指标'],[['甲',10],['乙','#DIV/0!']]),
                          (0,4,'1-1 续表1',['地区','乙指标'],[['甲',20],['乙',30]])])
        result=parse_grid(grid,'sample.xlsx','',{})
        self.assertEqual(result.status,'error')
        self.assertIn('source_excel_error',[i.code for i in result.issues])

    def test_audit_retains_xml_sensitive_originals_without_double_encoding(self):
        for original in ['A & B','A < B','A > B']:
            grid=source_grid([(0,0,'1-1 示例',['地区','Region','甲指标'],[['甲',original,10],['乙','Beta',20]]),
                              (0,5,'1-1 续表1',['地区','Region','乙指标'],[['甲','Different',30],['乙','Beta',40]])])
            data=workbook([[c.value for c in row] for row in grid.cells])
            with self.subTest(original=original),no_disk_writes():sheets=exported(data)
            self.assertEqual(sheets['Sheet1'][1][1],original)
            self.assertEqual(sheets['解析说明'][1][3],original)

    def test_scoped_width_cache_does_not_change_mutation_semantics(self):
        grid=Grid('data',[[Cell('地区'),Cell('数量')],[Cell('甲'),Cell(1)]])
        first=parse_grid(grid,'sample.xlsx','',{})
        self.assertEqual(len(first.fields),2)
        grid.cells[0].append(Cell('新增指标'));grid.cells[1].append(Cell(2))
        self.assertEqual(grid.ncols,3)
        second=parse_grid(grid,'sample.xlsx','',{})
        self.assertEqual(second.records[0].values,['甲',1,2])

    def test_parsing_width_work_is_linear_not_full_scan_per_row(self):
        class Rows(list):
            visits=0
            def __iter__(self):
                for row in super().__iter__():self.visits+=1;yield row
        cells=Rows([[Cell('地区'),Cell('数量')]]+[[Cell(f'地区{i}'),Cell(i)] for i in range(500)])
        grid=Grid('large',cells);result=parse_grid(grid,'sample.xlsx','',{})
        self.assertEqual(result.status,'ok')
        self.assertLess(cells.visits,20*len(cells),'Width lookup repeatedly scanned the whole grid')

    def test_width_snapshot_is_released_after_parse_failure(self):
        grid=Grid('empty',[])
        with self.assertRaises(ValueError):parse_grid(grid,'sample.xlsx','',{})
        self.assertNotIn('_scoped_ncols',grid.__dict__)
        grid.cells.extend([[Cell('地区'),Cell('数量')],[Cell('甲'),Cell(1)]])
        self.assertEqual(grid.ncols,2)
        self.assertEqual(parse_grid(grid,'sample.xlsx','',{}).status,'ok')

    def test_identifier_conflicts_in_third_dimension_are_not_hidden(self):
        grid=source_grid([(0,0,'1-1 示例',['地区','Region','代码','甲指标'],[['甲','Alpha','001',10],['乙','Beta','002',20]]),
                          (0,6,'1-1 续表1',['地区','Region','代码','乙指标'],[['甲','Alpha','999',30],['乙','Beta','002',40]])])
        result=parse_grid(grid,'sample.xlsx','',{})
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_identifier_mismatch',[i.code for i in result.issues])

    def test_partial_batch_keeps_error_file_as_failure_and_valid_output(self):
        valid=workbook([['地区','人口(人)'],['甲',None],['乙',10]])
        bad=error_cell(workbook([['地区','数量'],[],['甲',10],['乙',0]]))
        output=process(iter([('valid.xlsx',valid),('bad.xlsx',bad)]),True,lambda _:None)
        with zipfile.ZipFile(BytesIO(output)) as archive:
            report,=[n for n in archive.namelist() if n.endswith('.csv')]
            rows=list(csv.DictReader(archive.read(report).decode('utf-8-sig').splitlines()))
            self.assertEqual([r['状态'] for r in rows],['成功','失败'])
            self.assertIn('Excel',rows[1]['说明'])
            self.assertIn('B4',rows[1]['说明'])
            self.assertEqual(archive.read('解析结果/'+rows[1]['导出路径']),bad)
            book=load_workbook(BytesIO(archive.read('解析结果/'+rows[0]['导出路径'])))
            try:self.assertEqual(list(book.active.values),[('地区','人口(人)'),('甲',None),('乙',10)])
            finally:book.close()

    def run_worker(self,data):
        metadata=json.dumps({'mode':'single','numbered':True,'files':[{'name':'sample.xlsx','size':len(data)}]}).encode()
        env={k:os.environ[k] for k in ['PATH','SystemRoot','WINDIR','LANG','LC_ALL','TZ'] if k in os.environ}
        return subprocess.run([sys.executable,'-I','-B','-X','utf8',str(ROOT/'tools/yearbook/worker.py')],
                              input=struct.pack('>I',len(metadata))+metadata+data,capture_output=True,env=env,timeout=20)

    def test_real_worker_keeps_missing_record_numeric_text_and_identifier(self):
        data=workbook([['单位：人'],['地区','代码','人口(人)'],['甲','001',None],['乙','002','10.00']])
        result=self.run_worker(data)
        self.assertEqual(result.returncode,0,result.stderr.decode())
        book=load_workbook(BytesIO(result.stdout))
        try:self.assertEqual(list(book.active.values),[('地区','代码','人口(人)'),('甲','001',None),('乙','002','10.00')])
        finally:book.close()

    def test_real_worker_error_is_not_a_successful_workbook(self):
        data=error_cell(workbook([['地区','数量'],[],['甲',10],['乙',0]]))
        result=self.run_worker(data)
        self.assertEqual(result.returncode,2)
        self.assertEqual(result.stdout,b'')
        event=json.loads(result.stderr.decode().splitlines()[-1])
        self.assertEqual(event['error'],'format_not_supported')
        self.assertIn('Excel',event['message']);self.assertIn('B4',event['message'])


if __name__=='__main__':unittest.main(verbosity=2)
