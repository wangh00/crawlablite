"""2-D continuation regression, semantic key verification and visible audit."""
from collections import Counter
import copy
import csv
from hashlib import sha256
from io import BytesIO, StringIO
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
import unittest
from unittest.mock import patch
import zipfile

ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'tools'))
from test_yearbook import workbook, archive
from test_yearbook_compat import no_disk_writes
from memory_io import convert, read_memory, ToolError
from batch import process
from yearbook_parser.model import Cell, Grid, address, colindex
from yearbook_parser.parser import parse_grid
from yearbook_parser.verify import verify_source_bindings
from yearbook_parser.continuation_units import caption, identity
from openpyxl import load_workbook


def source_grid(specs):
    """Each spec is (top,left,title,headers,rows); coordinates are zero-based."""
    height=max(top+2+len(rows) for top,left,title,headers,rows in specs)
    width=max(left+len(headers) for top,left,title,headers,rows in specs)
    cells=[[Cell() for _ in range(width)] for _ in range(height)]
    for top,left,title,headers,rows in specs:
        cells[top][left]=Cell(title)
        for r,values in enumerate([headers]+rows,top+1):
            for c,value in enumerate(values,left):
                cells[r][c]=value if isinstance(value,Cell) else Cell(value)
    return Grid('sample',cells)


def horizontal(left=None,right=None):
    return source_grid([(0,0,'1-1 示例',['地区','甲指标'],left or [['甲','1.2300'],['乙','2']]),
                        (2,5,'1-1 续表1',['地区','乙指标'],right or [['乙','20'],['甲','10']])])


def alias_grid():
    specs=[]
    for i in range(4):
        rows=[[Cell('城市A',bold=True),Cell('City A',bold=True),None],
              ['甲',' Alpha','1'],['中' if i<3 else '中误',' Middle','2'],['乙',' Beta','3']]
        specs.append((0,i*5,'1-1 示例' if i==0 else f'1-1 续表{i}',
                      ['地区','Region',f'指标{i}'],rows))
    return source_grid(specs)


def parsed(grid,**options):
    return parse_grid(grid,'renamed.xlsx','',options)


class SyntheticContinuationTests(unittest.TestCase):
    def test_offsets_reordered_keys_and_numeric_text(self):
        grid=horizontal();result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values for r in result.records],[['甲','1.2300','10'],['乙','2','20']])
        self.assertTrue(result.checks['continuation_keys_exact'])
        self.assertEqual(result.records[0].cell_sources[-1],['G6'])

    def test_literal_hyphens_and_blank_metric_records_are_retained(self):
        result=parsed(horizontal([['A-B',None],['C','2']],[['C','3'],['A-B','4']]))
        self.assertEqual(result.status,'ok')
        self.assertEqual(result.records[0].values,['A-B',None,'4'])

    def test_missing_key_is_rejected_not_inner_joined(self):
        result=parsed(horizontal(right=[['甲','10']]))
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_key_mismatch',[i.code for i in result.issues])

    def test_duplicate_composite_keys_are_rejected(self):
        result=parsed(horizontal(right=[['甲','10'],['甲','11']]))
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_duplicate_key',[i.code for i in result.issues])

    def test_key_verifier_rejects_value_and_source_pairs_swapped_between_rows(self):
        grid=horizontal();result=parsed(grid)
        a,b=result.records
        a.values[-1],b.values[-1]=b.values[-1],a.values[-1]
        a.cell_sources[-1],b.cell_sources[-1]=b.cell_sources[-1],a.cell_sources[-1]
        verification=verify_source_bindings(result,grid)
        self.assertFalse(verification['source_binding_exact'])
        self.assertTrue(any('field/dimension key' in e for e in verification['source_binding_errors']))

    def test_key_verifier_rejects_correct_source_values_in_wrong_fields(self):
        grid=horizontal();result=parsed(grid)
        for r in result.records:
            r.values[1],r.values[2]=r.values[2],r.values[1]
            r.cell_sources[1],r.cell_sources[2]=r.cell_sources[2],r.cell_sources[1]
        self.assertFalse(verify_source_bindings(result,grid)['source_binding_exact'])

    def test_strict_bilingual_alias_requires_majority_and_neighbors(self):
        grid=alias_grid();result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市A → 甲','城市A → 中','城市A → 乙'])
        self.assertEqual(sum(i.code=='continuation_key_alias' for i in result.issues),1)
        self.assertEqual(grid.value(4,15),'中误')
        self.assertTrue(result.checks['continuation_keys_exact'])

    def test_alias_can_be_disabled(self):
        result=parsed(alias_grid(),continuation_key_aliases=False)
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_key_mismatch',[i.code for i in result.issues])

    def test_alias_uses_majority_even_when_first_band_has_the_bad_primary_label(self):
        grid=alias_grid();grid.cells[4][0].value='中误';grid.cells[4][15].value='中'
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual(result.records[1].values[0],'城市A → 中')
        self.assertEqual(result.records[1].original_label,'中误')
        self.assertEqual(grid.value(4,0),'中误')

    def test_bold_child_record_does_not_reset_its_group(self):
        grid=alias_grid()
        for left in (0,5,10,15):
            grid.cells[3][left].bold=grid.cells[3][left+1].bold=True
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual(result.records[0].values[0],'城市A → 甲')

    def test_fully_blank_bold_child_is_not_a_section_or_dropped(self):
        grid=alias_grid()
        for left in (0,5,10,15):
            grid.cells[3][left].bold=grid.cells[3][left+1].bold=True
            grid.cells[3][left+2].value=None
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual(result.records[0].values,['城市A → 甲','Alpha',None,None,None,None])

    def test_alias_rejects_nonunique_secondary_name(self):
        grid=alias_grid();grid.cells[3][16].value=' Middle'
        self.assertEqual(parsed(grid).status,'review')

    def test_alias_rejects_inconsistent_neighbors(self):
        grid=alias_grid()
        grid.cells[3][15:18],grid.cells[5][15:18]=grid.cells[5][15:18],grid.cells[3][15:18]
        self.assertEqual(parsed(grid).status,'review')

    def test_alias_rejects_no_majority(self):
        grid=alias_grid();grid.cells[4][10].value='中误'
        self.assertEqual(parsed(grid).status,'review')

    def test_numeric_codes_are_not_bilingual_spelling_aliases(self):
        grid=alias_grid()
        for left in (0,5,10): grid.cells[4][left].value='001'
        grid.cells[4][15].value='009'
        self.assertEqual(parsed(grid).status,'review')

    def test_verifier_rechecks_alias_evidence(self):
        grid=alias_grid();result=parsed(grid)
        entry=next(e for e in result.checks['continuation_key_rows'] if e['alias'])
        entry['alias']['confirmations']=[]
        self.assertFalse(verify_source_bindings(result,grid)['source_binding_exact'])

    def test_all_blank_record_cannot_be_lost_from_provenance(self):
        grid=horizontal([['甲',None],['乙','2']]);result=parsed(grid)
        result.checks['continuation_key_rows']=[e for e in result.checks['continuation_key_rows']
                                              if not (e['block']==0 and e['row']==3)]
        self.assertFalse(verify_source_bindings(result,grid)['source_binding_exact'])

    def test_duplicate_continuation_numbers_are_rejected(self):
        grid=alias_grid();grid.cells[0][15].value='1-1 续表2'
        self.assertEqual(parsed(grid).status,'review')

    def test_missing_continuation_numbers_are_not_silently_accepted(self):
        grid=horizontal();grid.cells[2][5].value='1-1 续表3'
        result=parsed(grid)
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_sequence',[i.code for i in result.issues])

    def test_vertical_repeat_headers_append_records_not_fields(self):
        grid=source_grid([(0,0,'1-1 示例',['地区','甲指标'],[['甲','1'],['乙','2']]),
                          (6,0,'1-1 续表1',['地区','甲指标'],[['丙','3'],['丁','4']])])
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values for r in result.records],[['甲','1'],['乙','2'],['丙','3'],['丁','4']])

    def test_conflicting_vertical_schemas_do_not_force_append(self):
        grid=source_grid([(0,0,'1-1 示例',['地区','收入 Revenue(元)'],[['甲','1']]),
                          (5,0,'1-1 续表1',['地区','支出 Expenditure(元)'],[['乙','2']])])
        result=parsed(grid)
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_schema_mismatch',[i.code for i in result.issues])

    def test_non_continuation_tables_keep_the_legacy_path(self):
        grid=Grid('plain',[[Cell('地区'),Cell('企业数(个)')],[Cell('甲'),Cell('1.00')]])
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertNotIn('continuation_blocks',result.checks)


class ContinuationUnitTests(unittest.TestCase):
    def test_all_bilingual_units_are_extracted_without_scaling(self):
        issues=[]
        label,unit,_=caption('常住人口（万人） Permanent Population (10000 persons)','A1',issues)
        self.assertEqual(label,'常住人口 Permanent Population')
        self.assertEqual(unit,'万人')
        self.assertFalse(any(i.severity=='review' for i in issues))
        self.assertEqual(identity('亿元'),identity('100 million yuan'))

    def test_generic_suffix_does_not_hide_embedded_concrete_unit(self):
        label,unit,_=caption('乡镇个数（个） Number (unit)','A1',[])
        self.assertEqual((label,unit),('乡镇个数 Number','个'))

    def test_caption_qualifier_is_not_a_measurement_unit(self):
        label,unit,_=caption('在园（所）人数（人） Enrolment(person)','A1',[])
        self.assertEqual((label,unit),('在园(所)人数 Enrolment','人'))

    def test_known_malformed_translation_needs_explicit_chinese_evidence(self):
        for chinese,translation in [('吨','tom'),('人','peron')]:
            issues=[]
            _,unit,_=caption('数量('+chinese+') Count('+translation+')','A1',issues)
            self.assertEqual(unit,chinese)
            self.assertIn('unit_translation_annotation',[i.code for i in issues])
        issues=[];caption('Count(peron)','A1',issues)
        self.assertTrue(any(i.severity=='review' for i in issues))

    def test_real_conflicting_units_still_fail(self):
        for text in ['人数(人) Count(ton)','人数(人) Count(10000 persons)']:
            issues=[];caption(text,'A1',issues)
            self.assertIn('conflicting_column_units',[i.code for i in issues])

    def test_index_aliases_keep_distinct_bases_distinct(self):
        self.assertEqual(identity('上年=100'),identity('preceding year=100'))
        self.assertNotEqual(identity('上年=100'),identity('2010=100'))


class RealContinuationTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.expected=json.loads((ROOT/'tools/fixtures/yearbook-continuations.json').read_text(encoding='utf-8'))
        directory=Path(os.environ.get('CRAWLABLITE_TEST_YEARBOOK_CONTINUATIONS_DIR',
                                     ROOT/'artifacts/yearbook-continuations-analysis-20261118'))
        cls.fixtures=[]
        for expected in cls.expected:
            path=directory/expected['name']
            if not path.exists(): path=directory/'mixed-layout-0446'/expected['name']
            if not path.exists(): raise unittest.SkipTest('Continuation fixture unavailable: '+str(path))
            data=path.read_bytes()
            if sha256(data).hexdigest()!=expected['sha256']: raise AssertionError('Continuation fixture changed')
            grid,=read_memory(data,path.name)
            result=parse_grid(grid,path.name,expected['sha256'],{'number_duplicate_fields':True})
            cls.fixtures.append((expected,path,data,grid,result,convert(data,path.name)))

    def test_four_real_shapes_and_every_metric_source(self):
        for expected,path,data,grid,result,output in self.fixtures:
            with self.subTest(file=path.name):
                self.assertEqual(result.status,'ok')
                self.assertEqual((len(result.records),len(result.fields)),(expected['records'],expected['columns']))
                self.assertEqual(len(result.checks['continuation_blocks']),expected['blocks'])
                self.assertEqual(result.checks['numeric_metric_cells_covered'],expected['numeric_cells'])
                self.assertTrue(result.checks['source_binding_exact'])
                self.assertTrue(result.checks['continuation_keys_exact'])
                seen=set()
                for record in result.records:
                    for field,value,refs in zip(result.fields,record.values,record.cell_sources):
                        if field.dimension: continue
                        ref,=refs
                        letters=''.join(c for c in ref if c.isalpha())
                        row=int(ref[len(letters):])-1
                        raw=grid.value(row,colindex(letters))
                        self.assertEqual(value,raw)
                        self.assertEqual(type(value),type(raw))
                        self.assertNotIn(ref,seen);seen.add(ref)
                book=load_workbook(BytesIO(output))
                try:
                    self.assertEqual(list(book.worksheets[0].values),
                                     [tuple(f.name for f in result.fields)]+[tuple(r.values) for r in result.records])
                    self.assertFalse(book.worksheets[0].merged_cells.ranges)
                finally: book.close()
                self.assertEqual(path.read_bytes(),data)

    def test_four_original_field_record_and_source_fingerprints_unchanged(self):
        for expected,path,_,_,result,_ in self.fixtures:
            payload=result.to_dict()
            semantic={k:payload[k] for k in ['sheet','title','fields','records','source_hash','status']}
            digest=sha256(json.dumps(semantic,ensure_ascii=False,sort_keys=True).encode()).hexdigest()
            self.assertEqual(digest,expected['before_summary_rows_semantic_sha256'],path.name)

    def test_gdp_year_offsets_and_inherited_parent(self):
        _,_,_,grid,result,_=self.fixtures[0]
        self.assertEqual(result.records[0].values[8],grid.value(5,11))
        self.assertNotEqual(result.records[0].values[8],grid.value(8,11))
        self.assertTrue(result.fields[8].path[0].startswith('国内生产总值'))
        self.assertEqual(len(result.fields[-1].path),1)
        self.assertEqual({f.unit for f in result.fields[1:]},{'上年=100'})

    def test_cpi_multilevel_ancestors_cross_all_panel_boundaries(self):
        result=self.fixtures[2][4]
        by_leaf={f.path[-1]:f for f in result.fields[2:]}
        meat=next(f for leaf,f in by_leaf.items() if leaf.startswith('畜肉类'))
        tourism=next(f for leaf,f in by_leaf.items() if leaf.startswith('旅游'))
        self.assertEqual([p.split(' ')[0] for p in meat.path],['食品烟酒','食品Food','畜肉类'])
        self.assertEqual([p.split(' ')[0] for p in tourism.path],['教育文化娱乐','文化娱乐','旅游'])
        self.assertTrue(all('Region' not in f.path for f in result.fields[2:]))

    def test_mixed_layout_preserves_groups_empty_rows_and_top_level_records(self):
        result=self.fixtures[3][4]
        records={r.values[0]:r for r in result.records}
        for key in ['石家庄市 → 桥西区','张家口市 → 桥西区','唐山市 → 唐山湾国际旅游岛',
                    '邢台市 → 临城县','沧州市 → 肃宁县','定州市','辛集市']:
            self.assertIn(key,records)
        sparse=records['石家庄市 → 经开区']
        self.assertEqual(sparse.values[2:16],[None]*14)
        self.assertTrue(any(v is not None for v in sparse.values[26:39]))
        self.assertEqual(result.fields[23].path[-2],'城镇居民 Urban Residents')
        self.assertEqual(result.fields[25].path[-2],'农村居民 Rural Residents')
        self.assertEqual(result.fields[51].path[0],'主要农产品产量 Output of Major Farm Products')
        self.assertEqual(result.fields[33].unit,'亿元')
        self.assertEqual(result.fields[37].unit,'万千瓦时')
        self.assertEqual(result.fields[62].unit,'人')

    def test_name_alias_and_all_original_variants_are_visible_in_audit_sheet(self):
        _,_,_,grid,result,output=self.fixtures[3]
        self.assertEqual(grid.value(72,65),'临津县')
        record=next(r for r in result.records if r.values[0]=='邯郸市 → 临漳县')
        self.assertEqual(record.values[51],grid.value(72,67))
        book=load_workbook(BytesIO(output))
        try:
            self.assertEqual(len(book.worksheets),2)
            audit=list(book['解析说明'].values)
            self.assertTrue(any(row[2]=='BN73' and row[3]=='临津县' and '多数：5/6' in row[4]
                                and 'Linzhang County' in row[4] and '相邻位置' in row[4] for row in audit[1:]))
            self.assertTrue(any(row[2]=='S88' and row[1]=='分组样式差异' for row in audit[1:]))
            self.assertTrue(any('收人' in (row[3] or '') for row in audit[1:]))
        finally: book.close()

    def test_new_fixtures_remain_memory_only_and_filename_independent(self):
        for _,_,data,_,_,expected in self.fixtures:
            with no_disk_writes():
                result=convert(data,'unrelated-renamed.xls')
            with zipfile.ZipFile(BytesIO(result)) as actual,zipfile.ZipFile(BytesIO(expected)) as original:
                self.assertEqual(actual.namelist(),original.namelist())
                for name in actual.namelist(): self.assertEqual(actual.read(name),original.read(name))

    def test_real_worker_stdout_is_only_zip_bytes_for_all_four(self):
        for expected,path,data,_,_,_ in self.fixtures:
            metadata=json.dumps({'mode':'single','numbered':True,'files':[{'name':'renamed.xls','size':len(data)}]}).encode()
            process_result=subprocess.run([sys.executable,'-I','-B','-X','utf8',str(ROOT/'tools/yearbook/worker.py')],
                input=struct.pack('>I',len(metadata))+metadata+data,capture_output=True,timeout=30)
            self.assertEqual(process_result.returncode,0,process_result.stderr.decode())
            self.assertTrue(process_result.stdout.startswith(b'PK\x03\x04'))
            events=[json.loads(line) for line in process_result.stderr.decode().splitlines()]
            self.assertEqual(events[-1]['success'],1)
            book=load_workbook(BytesIO(process_result.stdout))
            self.assertEqual(book.worksheets[0].max_row-1,expected['records']);book.close()

    def test_four_samples_use_existing_all_success_and_partial_batch_layout(self):
        entries=[('原目录/'+path.name,data) for _,path,data,_,_,_ in self.fixtures]
        for failed in (False,True):
            output=process(iter(entries+([('原目录/broken.xls',b'broken')] if failed else [])),True,lambda e:None)
            with zipfile.ZipFile(BytesIO(output)) as result:
                report,=[n for n in result.namelist() if n.endswith('.csv')]
                rows=list(csv.DictReader(StringIO(result.read(report).decode('utf-8-sig'))))
                self.assertEqual(Counter(row['状态'] for row in rows),{'成功':4,'失败':1} if failed else {'成功':4})
                files=[n for n in result.namelist() if n.endswith('.xlsx')]
                self.assertEqual(len(files),4)
                prefix='解析结果/原目录/成功/' if failed else '解析结果/原目录/'
                self.assertTrue(all(n.startswith(prefix) for n in files))
                if failed: self.assertEqual(result.read('解析结果/原目录/失败/broken.xls'),b'broken')

    def test_unresolved_real_key_conflict_has_actionable_message(self):
        _,path,data,grid,_,_=self.fixtures[3]
        # Change only the name, not its independent leading-space hierarchy.
        grid=copy.deepcopy(grid);grid.cells[72][66].value=' Different Secondary Name'
        result=parsed(grid)
        self.assertEqual(result.status,'review')
        issue=next(i for i in result.issues if i.code=='continuation_key_mismatch')
        self.assertIn('临津县',issue.message)
        self.assertIn('BN73',issue.cells)
        with patch('memory_io.read_memory',return_value=[grid]),self.assertRaises(ToolError) as error:
            convert(data,path.name)
        self.assertIn('BN73',error.exception.message)
        self.assertIn('临津县',error.exception.message)


if __name__=='__main__': unittest.main(verbosity=2)
