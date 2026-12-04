"""Memory IO, real-source parity, archive safety and the worker wire protocol."""
import builtins
from contextlib import ExitStack
from io import BytesIO
import io
import json
import os
from pathlib import Path
import struct
import subprocess
import sys
import tarfile
import tempfile
from types import SimpleNamespace
import unittest
from unittest.mock import patch
import zipfile

ROOT=Path(__file__).resolve().parents[1]
USER_FIXTURE=Path(os.environ.get('CRAWLABLITE_TEST_YEARBOOK_XLS','fixtures/private/encrypted-sample.xls'))
LEGACY_FIXTURES=Path(os.environ.get('CRAWLABLITE_TEST_YEARBOOK_LEGACY_DIR','fixtures/private/legacy'))
sys.path.insert(0,str(ROOT/'tools/yearbook'))
from memory_io import convert,export_memory,read_memory,ToolError,_cell,_open_xls,_decrypt_xls_memory
from batch import process,safe_path,Scan
from yearbook_parser import parse_workbook
from openpyxl import load_workbook


def workbook(rows=None,merges=(),formula=False):
    rows=rows or [['指标','数量'],[],['甲',0],['乙',2]]
    table=SimpleNamespace(sheet='Sheet1',fields=[SimpleNamespace(name='指标'),SimpleNamespace(name='数量')],records=[SimpleNamespace(values=['甲',0])])
    base=export_memory([table]);out=BytesIO()
    sheet='<worksheet xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"><sheetData>'
    for r,row in enumerate(rows,1):sheet+=f'<row r="{r}">'+''.join(_cell(v,r,c) for c,v in enumerate(row))+'</row>'
    sheet+='</sheetData>'
    if merges:sheet+='<mergeCells>'+''.join(f'<mergeCell ref="{m}"/>' for m in merges)+'</mergeCells>'
    sheet+='</worksheet>'
    if formula:sheet=sheet.replace('<v>2</v>','<f>1+1</f><v></v>')
    with zipfile.ZipFile(BytesIO(base)) as src,zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED) as z:
        for entry in src.infolist():z.writestr(entry.filename,sheet.encode() if entry.filename.endswith('sheet1.xml') else src.read(entry))
    return out.getvalue()


def archive(entries):
    out=BytesIO()
    with zipfile.ZipFile(out,'w',zipfile.ZIP_DEFLATED) as z:
        for n,data in entries:z.writestr(n,data)
    return out.getvalue()


class MemoryTests(unittest.TestCase):
    def test_single_values_headers_null_zero_and_literal_formulas(self):
        data=workbook([['指标','数量','数量'],[],['=literal',0,None],['乙',2,3]])
        out=convert(data,'中文.xlsx',False)
        wb=load_workbook(BytesIO(out))
        try:
            sheet=wb.active
            self.assertEqual(list(sheet.values),[('指标','数量','数量'),('=literal',0,None),('乙',2,3)])
            self.assertNotEqual(sheet['A2'].data_type,'f');self.assertEqual(sheet.freeze_panes,'B2')
            self.assertFalse(sheet.merged_cells.ranges)
        finally:wb.close()

    def test_number_duplicate_headers(self):
        data=workbook([['指标','人数(人)','人数(人)'],[],['甲',1,2]])
        wb=load_workbook(BytesIO(convert(data,'dup.xlsx',True)))
        self.assertEqual(list(wb.active.values)[0],('指标','人数[1](人)','人数[2](人)'));wb.close()

    def test_single_has_no_filesystem_writes_or_tempfiles(self):
        data=workbook();original_open=builtins.open;original_io_open=io.open
        def checked(original):
            def call(file,mode='r',*args,**kw):
                if any(flag in str(mode) for flag in ('w','a','x','+')):raise AssertionError('Unexpected write: '+str(file))
                return original(file,mode,*args,**kw)
            return call
        with ExitStack() as stack:
            stack.enter_context(patch('builtins.open',checked(original_open)))
            stack.enter_context(patch('io.open',checked(original_io_open)))
            for name in ['NamedTemporaryFile','TemporaryFile','SpooledTemporaryFile','mkstemp','mkdtemp']:
                stack.enter_context(patch.object(tempfile,name,side_effect=AssertionError('Unexpected tempfile')))
            self.assertTrue(convert(data,'test.xlsx').startswith(b'PK'))

    def test_reject_invalid_and_mislabeled_content(self):
        for name,data in [('x.csv',b'a,b'),('x.xls',b'<html>fake</html>'),('x.xlsx',b'PKbroken'),('x.xlsx',archive([('test.txt',b'not excel')]))]:
            with self.subTest(name=name),self.assertRaises(ToolError) as caught:convert(data,name)
            self.assertEqual(caught.exception.code,'format_not_supported')

    def test_uncached_formulas_are_not_guessed(self):
        with self.assertRaises(ToolError) as caught:convert(workbook(formula=True),'formula.xlsx')
        self.assertIn('重算',caught.exception.message)

    def test_encrypted_xls_has_a_specific_actionable_error(self):
        import msoffcrypto,xlrd
        from msoffcrypto.exceptions import FileFormatError
        with patch.object(xlrd,'open_workbook',side_effect=xlrd.XLRDError('Workbook is encrypted')),patch.object(msoffcrypto,'OfficeFile',side_effect=FileFormatError('Unsupported encryption')):
            with self.assertRaises(ToolError) as caught:convert(bytes.fromhex('d0cf11e0a1b11ae1'),'encrypted.xls')
        self.assertEqual(caught.exception.code,'encrypted_workbook');self.assertIn('另存',caught.exception.message)

    @unittest.skipUnless(USER_FIXTURE.exists(),'User encrypted fixture unavailable')
    def test_supplied_default_password_workbook_is_readable_without_value_changes(self):
        source=USER_FIXTURE
        from hashlib import sha256
        import msoffcrypto
        data=source.read_bytes()
        digest=sha256(data).hexdigest()
        if digest!='a27812fd42090ee7ed2820b759e33fdb0f9cfa3f383945112c19bde4f81fef13':
            self.skipTest('User fixture changed after diagnosis; do not impose assumptions on it')
        office=msoffcrypto.OfficeFile(BytesIO(data));office.load_key(password='VelvetSweatshop')
        output=BytesIO();office.decrypt(output)
        with patch.object(tempfile,'TemporaryFile',side_effect=AssertionError('Unexpected tempfile')):
            actual=read_memory(data,source.name)
        self.assertEqual(actual,read_memory(output.getvalue(),source.name))
        self.assertEqual([(g.name,g.nrows,g.ncols) for g in actual],[('1',42,12)])
        self.assertEqual(actual[0].value(7,2),'33570060')
        self.assertEqual(sha256(source.read_bytes()).hexdigest(),digest)

    def test_ambiguous_tables_do_not_export(self):
        with self.assertRaises(ToolError):convert(workbook([['指标',None],[],['甲',1]]),'review.xlsx')

    def test_worksheet_dimension_bomb_is_bounded(self):
        original=workbook();target=BytesIO()
        with zipfile.ZipFile(BytesIO(original)) as src,zipfile.ZipFile(target,'w') as dst:
            for member in src.infolist():
                data=src.read(member)
                if member.filename.endswith('sheet1.xml'):data=data.replace(b'<sheetData>',b'<dimension ref="A1:XFD1048576"/><sheetData>')
                dst.writestr(member.filename,data)
        with self.assertRaises(ToolError) as caught:convert(target.getvalue(),'bomb.xlsx')
        self.assertEqual(caught.exception.code,'limit_exceeded')

    @unittest.skipUnless((LEGACY_FIXTURES/'C01-01.xls').exists(),'User project fixtures unavailable')
    def test_original_xls_semantics_and_feature_based_units_unchanged(self):
        for name in ['C01-01.xls','C02-01.xls','E02-01.xls','E02-04.xls','E02-07.xls']:
            source=LEGACY_FIXTURES/name
            original=parse_workbook(source,number_duplicate_fields=True)
            result=load_workbook(BytesIO(convert(source.read_bytes(),name)))
            try:
                for table,sheet in zip(original,result.worksheets):
                    self.assertEqual(list(sheet.values),[tuple(f.name for f in table.fields)]+[tuple(r.values) for r in table.records],name)
            finally:result.close()


class XlsDefaultPasswordTests(unittest.TestCase):
    def test_default_password_retries_reader_once_and_only_uses_memory(self):
        import msoffcrypto,xlrd
        book=object()
        with patch.object(xlrd,'open_workbook',side_effect=[xlrd.XLRDError('Workbook is encrypted'),book]) as reader,patch.object(msoffcrypto,'OfficeFile') as factory,patch('memory_io._decrypt_xls_memory') as decrypt:
            office=factory.return_value
            decrypt.side_effect=lambda office,output:output.write(b'plain XLS')
            self.assertIs(_open_xls(b'encrypted XLS'),book)
        self.assertIsInstance(factory.call_args.args[0],BytesIO)
        self.assertEqual(factory.call_args.args[0].getvalue(),b'encrypted XLS')
        office.load_key.assert_called_once_with(password='VelvetSweatshop')
        self.assertIsInstance(decrypt.call_args.args[1],BytesIO)
        self.assertIs(decrypt.call_args.args[0],office)
        for call in reader.call_args_list:
            self.assertIsInstance(call.kwargs['logfile'],io.StringIO)
        self.assertEqual([{k:v for k,v in c.kwargs.items() if k!='logfile'} for c in reader.call_args_list],[
            dict(file_contents=b'encrypted XLS',formatting_info=True,on_demand=True),
            dict(file_contents=b'plain XLS',formatting_info=True,on_demand=True)])

    def test_plain_or_corrupt_workbooks_do_not_attempt_decryption(self):
        import msoffcrypto,xlrd
        book=object()
        for result in [book,xlrd.XLRDError('Unsupported format')]:
            with self.subTest(result=result),patch.object(xlrd,'open_workbook',side_effect=[result]),patch.object(msoffcrypto,'OfficeFile') as factory:
                if isinstance(result,Exception):
                    with self.assertRaises(xlrd.XLRDError):_open_xls(b'input')
                else:self.assertIs(_open_xls(b'input'),book)
                factory.assert_not_called()

    def test_nondefault_password_or_unsupported_encryption_remains_actionable(self):
        import msoffcrypto,xlrd
        from msoffcrypto.exceptions import InvalidKeyError,DecryptionError
        for error in [InvalidKeyError('wrong password'),DecryptionError('Unsupported encryption method')]:
            with self.subTest(error=error),patch.object(xlrd,'open_workbook',side_effect=xlrd.XLRDError('Workbook is encrypted')) as reader,patch.object(msoffcrypto,'OfficeFile') as factory:
                factory.return_value.load_key.side_effect=error
                with self.assertRaises(ToolError) as caught:_open_xls(b'encrypted')
                self.assertEqual(caught.exception.code,'encrypted_workbook')
                self.assertIn('默认密码',caught.exception.message);self.assertIn('另存',caught.exception.message)
                self.assertEqual(reader.call_count,1);factory.return_value.decrypt.assert_not_called()

    def test_still_encrypted_output_does_not_loop(self):
        import msoffcrypto,xlrd
        with patch.object(xlrd,'open_workbook',side_effect=xlrd.XLRDError('Workbook is encrypted')) as reader,patch.object(msoffcrypto,'OfficeFile') as factory,patch('memory_io._decrypt_xls_memory') as decrypt:
            decrypt.side_effect=lambda office,output:output.write(b'still encrypted')
            with self.assertRaises(ToolError) as caught:_open_xls(b'encrypted')
        self.assertEqual(caught.exception.code,'encrypted_workbook')
        self.assertEqual(reader.call_count,2);factory.assert_called_once()

    def test_decrypted_size_limit_is_enforced(self):
        import msoffcrypto,xlrd
        with patch('memory_io.MAX_FILE',4),patch.object(xlrd,'open_workbook',side_effect=xlrd.XLRDError('Workbook is encrypted')),patch('msoffcrypto.OfficeFile'),patch('memory_io._decrypt_xls_memory') as decrypt:
            decrypt.side_effect=lambda office,output:output.write(b'12345')
            with self.assertRaises(ToolError) as caught:_open_xls(b'encrypted')
        self.assertEqual(caught.exception.code,'limit_exceeded')

    def test_scratch_adapter_never_changes_global_tempfile_factory(self):
        class Office:
            def decrypt(self,output):
                with tempfile.TemporaryFile() as scratch:
                    scratch.write(b'plain XLS');scratch.seek(0);output.write(scratch.read())
        output=BytesIO()
        with patch.object(tempfile,'TemporaryFile',side_effect=AssertionError('Unexpected tempfile')) as factory:
            _decrypt_xls_memory(Office(),output)
            self.assertIs(tempfile.TemporaryFile,factory);factory.assert_not_called()
        self.assertEqual(output.getvalue(),b'plain XLS')

    def test_missing_decryption_dependency_is_not_reported_as_wrong_password(self):
        import xlrd
        original_import=builtins.__import__
        def checked(name,*args,**kwargs):
            if name=='msoffcrypto':raise ImportError('fixture: unavailable')
            return original_import(name,*args,**kwargs)
        with patch('builtins.__import__',checked),patch.object(xlrd,'open_workbook',side_effect=xlrd.XLRDError('Workbook is encrypted')):
            with self.assertRaises(ToolError) as caught:convert(bytes.fromhex('d0cf11e0a1b11ae1'),'encrypted.xls')
        self.assertEqual(caught.exception.code,'runtime_unavailable')


class BatchTests(unittest.TestCase):
    def test_nested_zip_preserves_paths_and_resolves_output_collisions(self):
        data=workbook();events=[]
        inner=archive([('2020/同名.xls',data),('2020/同名.xlsx',data)])
        out=process(iter([('年鉴.zip',archive([('nested.zip',inner),('说明.txt',b'note')]))]),True,events.append)
        with zipfile.ZipFile(BytesIO(out)) as z:
            self.assertEqual(z.testzip(),None)
            self.assertIn('解析结果/年鉴/nested/2020/同名.xlsx',z.namelist())
            self.assertIn('解析结果/年鉴/nested/2020/同名_2.xlsx',z.namelist())
        self.assertEqual(events[-1]['success'],2);self.assertEqual(events[-1]['ignored'],1)
        completed=[e['completed'] for e in events if e['phase']=='parsing']
        self.assertEqual(completed,sorted(completed));self.assertEqual(events[-1]['completed'],events[-1]['total'])

    def test_native_folder_files_and_partial_failure(self):
        events=[];out=process(iter([('目录/子目录/ok.xlsx',workbook()),('目录/broken.xls',b'bad')]),True,events.append)
        with zipfile.ZipFile(BytesIO(out)) as z:
            self.assertIn('解析结果/目录/子目录/ok.xlsx',z.namelist())
            self.assertEqual(z.read('解析结果/目录/失败/broken.xls'),b'bad')
            report=z.read('解析结果/处理清单.csv').decode('utf-8-sig');self.assertIn('broken.xls',report);self.assertIn('失败',report)
        self.assertEqual((events[-1]['success'],events[-1]['failed']),(1,1))

    def test_tar_gzip_and_common_dot_prefix(self):
        buf=BytesIO();data=workbook()
        with tarfile.open(fileobj=buf,mode='w:gz') as t:
            directory=tarfile.TarInfo('.');directory.type=tarfile.DIRTYPE;t.addfile(directory)
            member=tarfile.TarInfo('./2024/input.xlsx');member.size=len(data);t.addfile(member,BytesIO(data))
        events=[];out=process(iter([('years.tar.gz',buf.getvalue())]),True,events.append)
        with zipfile.ZipFile(BytesIO(out)) as z:self.assertIn('解析结果/years/2024/input.xlsx',z.namelist())
        self.assertEqual(events[-1]['success'],1)

    def test_path_traversal_links_and_corrupt_archives_do_not_escape(self):
        for name in ['../x.xlsx','/absolute.xlsx','C:/x.xlsx','a/../../b.xlsx','a\x00b.xlsx']:
            with self.subTest(path=name),self.assertRaises(ToolError):safe_path(name)
        link=zipfile.ZipInfo('link.xlsx');link.create_system=3;link.external_attr=(0o120777<<16)
        buf=BytesIO()
        with zipfile.ZipFile(buf,'w') as z:z.writestr(link,'../../secret')
        for data in [archive([('../unsafe.xlsx',workbook())]),buf.getvalue(),b'not zip']:
            events=[];out=process(iter([('bad.zip',data),('good.xlsx',workbook())]),True,events.append)
            with zipfile.ZipFile(BytesIO(out)) as z:
                self.assertTrue(all('..' not in n.split('/') for n in z.namelist()))
                self.assertIn('解析结果/成功/good.xlsx',z.namelist())
            self.assertEqual(events[-1]['success'],1);self.assertGreater(events[-1]['failed'],0)

    def test_no_matches_and_unsupported_archives_return_report(self):
        for name,data in [('notes.zip',archive([('readme.txt',b'note')])),('file.rar',b'RAR')]:
            events=[];out=process(iter([(name,data)]),True,events.append)
            self.assertEqual(events[-1]['success'],0);self.assertGreater(events[-1]['failed'],0)
            with zipfile.ZipFile(BytesIO(out)) as z:
                expected={'解析结果/处理清单.csv'}
                if name=='file.rar':expected|={'解析结果/成功/','解析结果/失败/'}
                self.assertEqual(set(z.namelist()),expected)

    def test_depth_size_and_entry_limits(self):
        data=workbook()
        for i in range(4):data=archive([(f'level{i}.zip' if i else 'input.xlsx',data)])
        events=[];process(iter([('outer.zip',data)]),True,events.append)
        self.assertEqual(events[-1]['success'],0)
        scan=Scan()
        with patch('batch.MAX_EXPANDED',4),self.assertRaises(ToolError):scan.walk('big.zip',archive([('a.txt',b'12345')]))
        with patch('batch.MAX_ENTRIES',1),self.assertRaises(ToolError):Scan().walk('many.zip',archive([('a.txt',b'x'),('b.txt',b'y')]))

    def test_batch_does_not_extract_or_write_to_disk(self):
        data=archive([('nested/a.xlsx',workbook())]);events=[]
        with patch.object(zipfile.ZipFile,'extractall',side_effect=AssertionError('extractall')),patch.object(tarfile.TarFile,'extractall',side_effect=AssertionError('extractall')),patch.object(tempfile,'NamedTemporaryFile',side_effect=AssertionError('temporary XML')):
            out=process(iter([('a.zip',data)]),True,events.append)
        self.assertTrue(out.startswith(b'PK'));self.assertEqual(events[-1]['success'],1)


class ProtocolTests(unittest.TestCase):
    def test_binary_stdin_stdout_and_separate_progress_channel(self):
        data=workbook();metadata=json.dumps({'mode':'single','numbered':True,'files':[{'name':'中文.xlsx','size':len(data)}]}).encode()
        proc=subprocess.run([sys.executable,'-I','-B','-X','utf8',str(ROOT/'tools/yearbook/worker.py')],input=struct.pack('>I',len(metadata))+metadata+data,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=15)
        self.assertEqual(proc.returncode,0,proc.stderr.decode());self.assertTrue(proc.stdout.startswith(b'PK'))
        events=[json.loads(row) for row in proc.stderr.decode().splitlines()];self.assertEqual(events[-1]['success'],1)
        self.assertNotIn('Traceback',proc.stderr.decode())


if __name__=='__main__':unittest.main(verbosity=2)
