import json
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch
import inspect_storage as scanner

class StorageInspectionTests(unittest.TestCase):
    def scan(self, files):
        with tempfile.TemporaryDirectory() as directory:
            for name, source in files.items():
                path = Path(directory, name)
                path.parent.mkdir(parents=True, exist_ok=True)
                path.write_text(source, encoding='utf-8')
            return scanner.scan_project(directory)

    def test_python_mysql_alias_write(self):
        r = self.scan({'main.py': 'import pymysql as db\nconn=db.connect(password="DO_NOT_EXPOSE")\nc=conn.cursor()\nc.execute("INSERT INTO t VALUES (%s)", (1,))'})
        self.assertEqual(r['status'], 'write_detected')
        self.assertNotIn('DO_NOT_EXPOSE', json.dumps(r))
        self.assertTrue(any(f['line'] == 4 and f['kind'] == 'write_call' for f in r['findings']))

    def test_read_only_is_not_write(self):
        r = self.scan({'read.py': 'import sqlite3\nc=sqlite3.connect(":memory:")\nc.execute("SELECT * FROM t")'})
        self.assertEqual(r['status'], 'dependency_only')

    def test_manifest_is_not_proof(self):
        r = self.scan({'requirements.txt': '# redis\npymysql==1.1.0\nrequests>=2', 'package.json': '{"dependencies":{"mysql2":"*"}}'})
        self.assertEqual(r['status'], 'dependency_only')
        self.assertEqual(len(r['findings']), 2)

    def test_unknown_wrapper_is_suspected(self):
        r = self.scan({'main.py': 'storage.execute("UPDATE users SET x=1")'})
        self.assertEqual(r['status'], 'suspected')

    def test_dynamic_sql_is_suspected(self):
        r = self.scan({'main.py': 'import pymysql\nc=pymysql.connect()\nc.cursor().execute(get_sql())'})
        self.assertEqual(r['status'], 'suspected')

    def test_mongodb_and_orm(self):
        r = self.scan({'main.py': 'from pymongo import MongoClient as MC\nc=MC()\nc["db"]["rows"].insert_one({"x":1})'})
        self.assertEqual(r['status'], 'write_detected')
        r = self.scan({'orm.py': 'from sqlalchemy.orm import Session\ns=Session(engine)\ns.add(row)'})
        self.assertEqual(r['status'], 'write_detected')

    def test_sql_variable_and_f_string(self):
        r = self.scan({'main.py': 'import sqlite3\nc=sqlite3.connect("x")\nsql="INSERT INTO t VALUES (?)"\nc.execute(sql, (1,))'})
        self.assertEqual(r['status'], 'write_detected')
        r = self.scan({'main.py': 'db.execute(f"DELETE FROM {table}")'})
        self.assertEqual(r['status'], 'suspected')

    def test_python_comments_and_strings_ignored(self):
        r = self.scan({'main.py': '# import pymysql\nx="cursor.execute(INSERT...)"\nraise RuntimeError("NEVER EXECUTE")'})
        self.assertEqual(r['status'], 'not_detected')

    def test_js_mysql_require(self):
        r = self.scan({'main.js': 'const mysql = require("mysql2/promise");\nconst pool=mysql.createPool({password:"HIDDEN"});\nawait pool.execute("INSERT INTO t VALUES (?)", [1]);'})
        self.assertEqual(r['status'], 'write_detected')
        self.assertNotIn('HIDDEN', json.dumps(r))

    def test_js_esm_and_mongo(self):
        r = self.scan({'main.ts': 'import {MongoClient as MC} from "mongodb";\nconst c = new MC(url);\nc.db("a").collection("b").insertOne({x:1});'})
        self.assertEqual(r['status'], 'write_detected')

    def test_js_read_only(self):
        r = self.scan({'main.js': 'import pg from "pg"; const db=new pg.Client(); db.query("SELECT * FROM t");'})
        self.assertEqual(r['status'], 'dependency_only')

    def test_js_comments_and_ordinary_strings_ignored(self):
        r = self.scan({'main.js': '// require("mysql2")\n/* db.query("INSERT INTO t VALUES(1)") */\nconst s="import pg from pg"; fetch(url);'})
        self.assertEqual(r['status'], 'not_detected')

    def test_js_sql_template(self):
        r = self.scan({'main.js': 'const db=require("mysql2");db.query(`UPDATE t SET x=${value}`);'})
        self.assertEqual(r['status'], 'write_detected')

    def test_ignored_third_party_and_no_execution(self):
        r = self.scan({'node_modules/x/a.py': 'import pymysql\nc.execute("INSERT INTO t VALUES(1)")', '.venv/a.py': 'import redis', 'main.py': 'raise RuntimeError("NEVER RUN")'})
        self.assertEqual(r['scanned_files'], 1)
        self.assertEqual(r['status'], 'not_detected')

    def test_bad_syntax_and_limits_are_partial(self):
        r = self.scan({'bad.py': 'def broken('})
        self.assertTrue(r['partial'])
        with patch.object(scanner, 'MAX_FILE_BYTES', 5):
            r = self.scan({'main.py': 'import pymysql'})
        self.assertTrue(r['partial'])
        self.assertEqual(r['skipped_files'], 1)

    def test_symlink_is_not_followed(self):
        with tempfile.TemporaryDirectory() as outside, tempfile.TemporaryDirectory() as root:
            target = Path(outside, 'secret.py'); target.write_text('import pymysql', encoding='utf-8')
            try: Path(root, 'link.py').symlink_to(target)
            except OSError: self.skipTest('symlink creation unavailable on this host')
            r=scanner.scan_project(root)
            self.assertEqual(r['scanned_files'], 0)
            self.assertTrue(r['partial'])

    def test_pandas_to_sql_is_advisory(self):
        r=self.scan({'main.py':'frame.to_sql("rows", custom_connection)'})
        self.assertEqual(r['status'],'suspected')

    def test_pyproject_dependency(self):
        r=self.scan({'pyproject.toml':'[project]\ndependencies = ["pymysql>=1", "requests"]'})
        self.assertEqual(r['status'],'dependency_only')

    def test_from_mysql_import_connector(self):
        r=self.scan({'main.py':'from mysql import connector as db\nc=db.connect()\nc.cursor().execute("INSERT INTO t VALUES(1)")'})
        self.assertEqual(r['status'],'write_detected')

    def test_js_regex_literal_is_not_dependency(self):
        r=self.scan({'main.js':'const r=/require("mysql2")/; const s="db.query INSERT";'})
        self.assertEqual(r['status'],'not_detected')

if __name__ == '__main__': unittest.main()
