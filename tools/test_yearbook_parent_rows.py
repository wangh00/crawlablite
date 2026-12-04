"""Value-bearing parent rows, depth transitions and independent key verification."""
import copy
from hashlib import sha256
import json
import os
from pathlib import Path
import sys
import unittest

ROOT=Path(__file__).resolve().parents[1]
sys.path.insert(0,str(ROOT/'tools'))
from test_yearbook_continuations import source_grid, parsed
from test_yearbook import workbook
from test_yearbook_compat import no_disk_writes
from memory_io import convert,read_memory
from yearbook_parser.model import Cell
from yearbook_parser.verify import verify_source_bindings
from io import BytesIO
from openpyxl import load_workbook


def summary_grid(bands=2, city_bold=True):
    specs=[]
    for band in range(bands):
        rows=[[Cell('城市甲',bold=city_bold),Cell('City A',bold=city_bold),'999'],
              ['一区',' District One','10'],['二区',' District Two','20'],
              [Cell('独立市',bold=True),Cell('Independent City',bold=True),'7']]
        specs.append((0,band*5,'1-1 示例' if band==0 else f'1-1 续表{band}',
                      ['地区','Region',f'指标{band}'],rows))
    return source_grid(specs)


class ParentRowTests(unittest.TestCase):
    def test_value_parent_and_children_both_retained_without_summing(self):
        grid=summary_grid();result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','城市甲 → 一区','城市甲 → 二区','独立市'])
        self.assertEqual(result.records[0].values[2:],['999','999'])
        self.assertTrue(result.checks['continuation_keys_exact'])

    def test_plain_sheet_without_continued_titles_supports_summary_parent(self):
        result=parsed(summary_grid(bands=1))
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','城市甲 → 一区','城市甲 → 二区','独立市'])

    def test_primary_excel_indent_supports_three_levels_without_bold(self):
        rows=[[Cell('省甲',indent=0),'1000'],[Cell('城市甲',indent=1),'999'],
              [Cell('一区',indent=2),'10'],[Cell('城市乙',indent=1),'1'],[Cell('县乙',indent=2),'1'],
              [Cell('独立省',indent=0),'2']]
        result=parsed(source_grid([(0,0,'1-1 示例',['地区','指标'],rows)]))
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],
                         ['省甲','省甲 → 城市甲','省甲 → 城市甲 → 一区','省甲 → 城市乙','省甲 → 城市乙 → 县乙','独立省'])

    def test_numeric_parent_at_page_end_carries_into_next_page(self):
        grid=source_grid([(0,0,'1-1 示例',['地区','Region','指标'],
                           [[Cell('城市甲',bold=True),Cell('City A',bold=True),'999']]),
                          (5,0,'1-1 续表1',['地区','Region','指标'],
                           [['一区',' District One','10'],['二区',' District Two','20']])])
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','城市甲 → 一区','城市甲 → 二区'])
        self.assertIn('A3',result.records[1].cell_sources[0])

    def test_parent_with_blank_metrics_in_one_band_still_gets_a_record(self):
        grid=summary_grid();grid.cells[2][7].value=None
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual(result.records[0].values,['城市甲','City A','999',None])

    def test_child_in_bold_does_not_end_the_parent(self):
        grid=summary_grid()
        for col in (0,5):grid.cells[3][col].bold=grid.cells[3][col+1].bold=True
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual(result.records[1].values[0],'城市甲 → 一区')

    def test_repeated_evidence_can_corroborate_unbold_value_parent(self):
        result=parsed(summary_grid(city_bold=False))
        self.assertEqual(result.status,'ok')
        self.assertEqual(result.records[1].values[0],'城市甲 → 一区')

    def test_verifier_rejects_correct_values_attached_to_wrong_parent(self):
        grid=summary_grid();result=parsed(grid)
        self.assertEqual(result.records[1].groups,['城市甲'])
        row=result.records[1]
        row.groups=[];row.values[0]='一区'
        result.checks['continuation_output_keys'][1]=['一区']
        self.assertFalse(verify_source_bindings(result,grid)['source_binding_exact'])

    def test_next_peer_closes_summary_parent_and_opens_its_own_subtree(self):
        rows=[[Cell('城市甲',bold=True),Cell('City A',bold=True),'999'],['一区',' District One','10'],
              [Cell('城市乙',bold=True),Cell('City B',bold=True),'777'],['二区',' District Two','20'],
              [Cell('独立市',bold=True),Cell('Independent',bold=True),'9']]
        result=parsed(source_grid([(0,0,'1-1 示例',['地区','Region','指标'],rows)]))
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','城市甲 → 一区','城市乙','城市乙 → 二区','独立市'])

    def test_zero_and_text_metric_values_are_retained_exactly(self):
        grid=summary_grid()
        grid.cells[2][2].value=0;grid.cells[2][7].value='—'
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual(result.records[0].values[2:],[0,'—'])
        self.assertEqual(result.records[1].values[0],'城市甲 → 一区')

    def test_flat_numeric_rows_in_bold_do_not_become_parents(self):
        grid=summary_grid()
        for r in (3,4):
            for c in (1,6):grid.cells[r][c].value=grid.cells[r][c].value.lstrip()
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','一区','二区','独立市'])

    def test_repeated_empty_page_heading_does_not_duplicate_total(self):
        head=['地区','Region','指标']
        city=[Cell('城市甲',bold=True),Cell('City A',bold=True),'999']
        repeated=[Cell('城市甲',bold=True),Cell('City A',bold=True),None]
        grid=source_grid([(0,0,'1-1 示例',head,[city,['一区',' District One','10']]),
                          (6,0,'1-1 续表1',head,[repeated,['二区',' District Two','20']])])
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','城市甲 → 一区','城市甲 → 二区'])
        self.assertEqual(sum(r.values[0]=='城市甲' for r in result.records),1)

    def test_repeated_populated_total_requires_review_not_summing(self):
        head=['地区','Region','指标']
        city=[Cell('城市甲',bold=True),Cell('City A',bold=True),'999']
        grid=source_grid([(0,0,'1-1 示例',head,[city,['一区',' District One','10']]),
                          (6,0,'1-1 续表1',head,[copy.deepcopy(city),['二区',' District Two','20']])])
        result=parsed(grid)
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_duplicate_key',[i.code for i in result.issues])

    def test_verifier_rejects_forged_ancestor_reference(self):
        grid=summary_grid();result=parsed(grid)
        entry=next(e for e in result.checks['continuation_key_rows'] if e['raw_key']==['城市甲','一区'])
        entry['group_refs']=['A6'];entry['group_ref']='A6'
        self.assertFalse(verify_source_bindings(result,grid)['source_binding_exact'])

    def test_verifier_catches_dropped_summary_metrics(self):
        grid=summary_grid();result=parsed(grid)
        result.records.pop(0);result.checks['continuation_output_keys'].pop(0)
        self.assertFalse(verify_source_bindings(result,grid)['source_binding_exact'])

    def test_verifier_rechecks_changed_child_indentation_in_source(self):
        grid=summary_grid();result=parsed(grid)
        for c in (1,6):
            grid.cells[3][c].value=grid.cells[3][c].value.lstrip()
            grid.cells[4][c].value=grid.cells[4][c].value.lstrip()
        self.assertFalse(verify_source_bindings(result,grid)['source_binding_exact'])

    def test_plain_conversion_is_memory_only_and_preserves_numeric_text(self):
        data=workbook([['地区','数量'],['城市甲','999.00'],['  一区','10.00'],['  二区','20.00'],['独立市','7.00']])
        with no_disk_writes():output=convert(data,'summary.xlsx')
        book=load_workbook(BytesIO(output))
        try:
            self.assertEqual(list(book.worksheets[0].values),
                             [('地区','数量'),('城市甲','999.00'),('城市甲 → 一区','10.00'),('城市甲 → 二区','20.00'),('独立市','7.00')])
        finally:book.close()

    def test_ambiguous_english_only_rise_does_not_guess_a_parent(self):
        result=parsed(summary_grid(bands=1,city_bold=False))
        self.assertEqual(result.status,'review')
        self.assertIn('continuation_row_hierarchy',[i.code for i in result.issues])

    def test_flatten_option_changes_display_only_not_parent_binding(self):
        grid=summary_grid();result=parsed(grid,flatten_row_groups=False)
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','一区','二区','独立市'])
        self.assertEqual(result.records[1].groups,['城市甲'])
        self.assertTrue(verify_source_bindings(result,grid)['source_binding_exact'])

    def test_same_county_name_in_two_numeric_parent_groups_stays_separate(self):
        rows=[[Cell('城市甲',bold=True),Cell('City A',bold=True),'999'],['一区',' District One','10'],
              [Cell('城市乙',bold=True),Cell('City B',bold=True),'888'],['一区',' District One','20']]
        result=parsed(source_grid([(0,0,'1-1 示例',['地区','Region','指标'],rows)]))
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','城市甲 → 一区','城市乙','城市乙 → 一区'])
        self.assertEqual([r.values[2] for r in result.records],['999','10','888','20'])

    def test_real_county_template_with_a_derived_numeric_city_summary(self):
        fixture=json.loads((ROOT/'tools/fixtures/yearbook-continuations.json').read_text(encoding='utf-8'))[-1]
        directory=Path(os.environ.get('CRAWLABLITE_TEST_YEARBOOK_CONTINUATIONS_DIR',ROOT/'artifacts/yearbook-continuations-analysis-20261118'))
        path=directory/fixture['name']
        if not path.exists():path=directory/'mixed-layout-0446'/fixture['name']
        if not path.exists():self.skipTest('County continuation fixture unavailable')
        data=path.read_bytes();self.assertEqual(sha256(data).hexdigest(),fixture['sha256'])
        grid,=read_memory(data,path.name);before=parsed(grid)
        derived=copy.deepcopy(grid)
        derived.cells[4][2].value='999999'  # Derived test ONLY; original XLS is never changed.
        result=parsed(derived)
        self.assertEqual(result.status,'ok')
        self.assertEqual((len(result.records),len(result.fields)),(189,75))
        self.assertEqual(result.records[0].values[:3],['石家庄市','Shijiazhuang','999999'])
        self.assertTrue(all(v is None for v in result.records[0].values[3:]))
        self.assertEqual([r.values for r in result.records[1:]],[r.values for r in before.records])
        self.assertEqual(result.checks['numeric_metric_cells_covered'],12224)
        self.assertTrue(result.checks['continuation_keys_exact'])
        self.assertEqual(path.read_bytes(),data)

    def test_generic_single_table_total_retains_existing_flat_view(self):
        rows=[[Cell('整表总计',bold=True),Cell('Table Total',bold=True),'999'],
              ['甲地区',' Area A','10'],['乙地区',' Area B','20']]
        result=parsed(source_grid([(0,0,'1-1 示例',['地区','Region','指标'],rows)]))
        self.assertEqual(result.status,'ok')
        self.assertNotIn('continuation_blocks',result.checks)
        self.assertEqual([r.values[0] for r in result.records],['整表总计','甲地区','乙地区'])

    def test_explicit_county_scope_allows_a_single_numeric_city_parent(self):
        rows=[[Cell('城市甲',bold=True),Cell('City A',bold=True),'999'],['一区',' District One','10']]
        result=parsed(source_grid([(0,0,'1-1 示例',['县(市、区)','County (City or District)','指标'],rows)]))
        self.assertEqual(result.status,'ok')
        self.assertEqual([r.values[0] for r in result.records],['城市甲','城市甲 → 一区'])

    def test_summary_with_trailing_wrapped_footnote_keeps_only_data_records(self):
        grid=summary_grid(bands=1)
        extra=[[Cell('a) This is a long trailing explanatory footnote, not another geographical record.'),Cell(),Cell()],
               [Cell('(continued annotation)'),Cell(),Cell()]]
        grid.cells.extend(extra)
        result=parsed(grid)
        self.assertEqual(result.status,'ok')
        self.assertEqual(len(result.records),4)
        self.assertEqual(result.records[1].values[0],'城市甲 → 一区')


if __name__=='__main__':unittest.main(verbosity=2)
