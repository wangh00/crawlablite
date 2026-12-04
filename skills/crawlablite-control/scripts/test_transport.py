"""Bounded loopback-only transport tests against the unmodified project client."""
import contextlib,http.client,io,json,os,sys,threading,unittest
from http.server import BaseHTTPRequestHandler,ThreadingHTTPServer
from pathlib import Path
from unittest.mock import patch
sys.path.insert(0,str(Path(__file__).parent))
import client
class Handler(BaseHTTPRequestHandler):
    hits=[]
    def log_message(self,*args):pass
    def handle_request(self):
        raw=self.rfile.read(int(self.headers.get('Content-Length','0')))
        self.hits.append({'path':self.path,'method':self.command,'auth':self.headers.get('Authorization'),'data':raw})
        if self.path.startswith('/redirect'):
            self.send_response(302);self.send_header('Location','/unexpected');self.end_headers();return
        if self.path.startswith('/drop'):
            self.close_connection=True;return
        status=403 if self.path.startswith('/forbidden') else 200
        body=b'x'*(2*1024*1024+1) if self.path.startswith('/large') else json.dumps({'status':'ok','data':{'received':True}}).encode()
        self.send_response(status);self.send_header('Content-Type','application/json');self.send_header('Content-Length',str(len(body)));self.end_headers()
        with contextlib.suppress(BrokenPipeError,ConnectionResetError):self.wfile.write(body)
    do_GET=handle_request
    do_POST=handle_request
class TransportTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.server=ThreadingHTTPServer(('127.0.0.1',0),Handler)
        cls.thread=threading.Thread(target=cls.server.serve_forever,daemon=True);cls.thread.start()
        cls.environment=patch.dict(os.environ,{'CRAWLABLITE_BASE_URL':'http://127.0.0.1:'+str(cls.server.server_port),'CRAWLABLITE_TOKEN':'fixture-credential-not-a-real-token'})
        cls.environment.start()
    @classmethod
    def tearDownClass(cls):
        cls.server.shutdown();cls.server.server_close();cls.thread.join();cls.environment.stop()
    def setUp(self):Handler.hits.clear()
    def test_real_json_utf8_auth_and_query(self):
        self.assertTrue(client.request('POST','/echo',{'args':['中文 空格','']},query={'page':2})['data']['received'])
        hit=Handler.hits[0]
        self.assertEqual(hit['path'],'/echo?page=2')
        self.assertEqual(hit['auth'],'fixture-credential-not-a-real-token')
        self.assertEqual(json.loads(hit['data']),{'args':['中文 空格','']})
    def test_redirect_not_followed(self):
        with self.assertRaisesRegex(RuntimeError,'redirects are disabled'):client.request('GET','/redirect')
        self.assertEqual([h['path'] for h in Handler.hits],['/redirect'])
    def test_response_size_cap(self):
        with self.assertRaisesRegex(RuntimeError,'exceeds 2 MiB'):client.request('GET','/large')
    def test_http_auth_error_visible(self):
        with self.assertRaisesRegex(RuntimeError,'HTTP 403'):client.request('GET','/forbidden')
    def test_ambiguous_write_never_retried(self):
        with self.assertRaisesRegex(RuntimeError,'may have succeeded'):client.request('POST','/drop',{'operation':'fixture'})
        self.assertEqual(len(Handler.hits),1)
    def test_all_mutations_need_yes_before_any_http(self):
        for command in ['run','cancel','sync-results']:
            opts=client.parser().parse_args([command,'0123456789abcdef01234567'])
            with self.assertRaisesRegex(RuntimeError,'requires --yes'):client.execute(opts)
        self.assertEqual(Handler.hits,[])
    def test_invalid_base_rejected_before_network(self):
        for base in ['file:///tmp/api','http://name:password@127.0.0.1/api']:
            with patch.dict(os.environ,{'CRAWLABLITE_BASE_URL':base}):
                with self.assertRaisesRegex(RuntimeError,'Invalid'):client.request('GET','/nodes')
        self.assertEqual(Handler.hits,[])
if __name__=='__main__':
    unittest.main(verbosity=2)
