import unittest
from unittest.mock import patch
import client
ID='0123456789abcdef01234567'
NODE='abcdef0123456789abcdef01'
class ClientTests(unittest.TestCase):
    def opts(self,*args):return client.parser().parse_args(args)
    def test_mutations_need_authorization(self):
        for action in ['run','cancel','sync-results']:
            with patch.object(client,'request') as req:
                with self.assertRaises(RuntimeError):client.execute(self.opts(action,ID))
                req.assert_not_called()
    def test_args_are_preserved(self):
        with patch.object(client,'request',return_value={'data':[ID]}) as req:
            client.execute(self.opts('run',ID,'--args','["--name","中文 空格","","😀"]','--yes'))
            self.assertEqual(req.call_args.args[2]['args'],['--name','中文 空格','','😀'])
            self.assertTrue(req.call_args.args[2]['use_args'])
    def test_default_run_preserves_configuration(self):
        with patch.object(client,'request',return_value={}) as req:
            client.execute(self.opts('run',ID,'--yes'))
            self.assertEqual(req.call_args.args,('POST','/spiders/'+ID+'/run',{}))
    def test_explicit_empty_args_clear_saved_parameters(self):
        with patch.object(client,'request',return_value={}) as req:
            client.execute(self.opts('run',ID,'--args','[]','--yes'))
            self.assertEqual(req.call_args.args[2],{'args':[],'use_args':True})
    def test_explicit_text_and_empty_text(self):
        with patch.object(client,'request',return_value={}) as req:
            client.execute(self.opts('run',ID,'--param','--limit 5','--yes'))
            self.assertEqual(req.call_args.args[2],{'param':'--limit 5','use_args':False})
            client.execute(self.opts('run',ID,'--param','','--yes'))
            self.assertEqual(req.call_args.args[2],{'args':[],'use_args':True})
    def test_selected_nodes_required_and_conflicting_modes(self):
        for flags in [['--mode','selected-nodes'],['--mode','all-nodes','--node',NODE],['--mode','random','--node',NODE]]:
            with patch.object(client,'request') as req:
                with self.assertRaises(RuntimeError):client.execute(self.opts('run',ID,*flags,'--yes'))
                req.assert_not_called()
        with patch.object(client,'request',return_value={}) as req:
            client.execute(self.opts('run',ID,'--node',NODE,'--yes'))
            self.assertEqual(req.call_args.args[2],{'mode':'selected-nodes','node_ids':[NODE]})
    def test_invalid_args_and_byte_cap(self):
        for value in ['{}','[1]','bad','["\\u0000"]','["'+('中'*22000)+'"]']:
            with self.assertRaises(Exception):client.argument_array(value)
    def test_task_logs_and_cursor_endpoints(self):
        with patch.object(client,'request',return_value={}) as req:
            client.execute(self.opts('task',ID));self.assertEqual(req.call_args.args,('GET','/tasks/'+ID))
            client.execute(self.opts('logs',ID));self.assertEqual(req.call_args.args,('GET','/tasks/'+ID+'/logs'))
            client.execute(self.opts('results',ID,'--before',NODE,'--preview'))
            self.assertEqual(req.call_args.kwargs['query'],{'size':100,'before_id':NODE,'preview':'1'})
    def test_check_hints_and_presets_are_readonly(self):
        with patch.object(client,'request',return_value={}) as req:
            client.execute(self.opts('check'));self.assertEqual(req.call_args.args,('GET','/integrations/context'))
            client.execute(self.opts('hints',ID,'--cmd','python other.py'))
            self.assertEqual(req.call_args.args,('GET','/spiders/'+ID+'/argument-hints'));self.assertEqual(req.call_args.kwargs['query'],{'cmd':'python other.py'})
            client.execute(self.opts('presets',ID));self.assertEqual(req.call_args.args,('GET','/spiders/'+ID+'/run-presets'))
    def test_preset_only_applies_parameters_and_timeout(self):
        p={'id':NODE,'name':'中文预设','param':'--limit 5','use_args':False,'timeout_seconds':30,'cmd':'must-not-apply','node_ids':['must-not-apply']}
        with patch.object(client,'request',side_effect=[{'data':{'presets':[p],'revision':3}},{}]) as req:
            client.execute(self.opts('run',ID,'--preset','中文预设','--yes'))
            self.assertEqual(req.call_args.args[2],{'param':'--limit 5','use_args':False,'timeout_seconds':30})
            self.assertEqual(req.call_count,2)
    def test_overrides_preset_and_keeps_unicode(self):
        p={'id':NODE,'name':'p','param':'--saved 3','use_args':False,'timeout_seconds':30}
        with patch.object(client,'request',side_effect=[{'data':{'presets':[p]}},{}]) as req:
            client.execute(self.opts('run',ID,'--preset',NODE,'--args','["--title","中文 空格"]','--timeout','0','--yes'))
            self.assertEqual(req.call_args.args[2],{'args':['--title','中文 空格'],'use_args':True,'timeout_seconds':0})
    def test_missing_and_invalid_preset_never_write(self):
        variants=[[],[{'name':'p','use_args':'false'}],[{'name':'p','timeout_seconds':-1}],[{'name':'p'},{'name':'p'}]]
        for presets in variants:
            with patch.object(client,'request',return_value={'data':{'presets':presets}}) as req:
                with self.assertRaises((RuntimeError,Exception)):client.execute(self.opts('run',ID,'--preset','p','--yes'))
                self.assertTrue(all(call.args[0]=='GET' for call in req.call_args_list))
    def test_empty_text_preset_clears_saved_args(self):
        with patch.object(client,'request',return_value={'data':{'presets':[{'name':'empty','param':'','use_args':False}]}}):
            self.assertEqual(client.preset_payload(ID,'empty'),{'args':[],'use_args':True,'timeout_seconds':0})
    def test_bounds_checked_before_http(self):
        for args in [['run',ID,'--timeout','604801','--yes'],['list','spiders','--page','0'],['results',ID,'--size','1001']]:
            with patch.object(client,'request') as req:
                with self.assertRaises(RuntimeError):client.execute(self.opts(*args))
                req.assert_not_called()
    def test_removed_actions_are_unavailable(self):
        choices=next(a for a in client.parser()._actions if isinstance(getattr(a,'choices',None),dict)).choices
        for action in ['entries','inspect','progress']:self.assertNotIn(action,choices)
    def test_missing_token_and_invalid_base(self):
        with patch.dict('os.environ',{'CRAWLABLITE_TOKEN':''}):
            with self.assertRaises(RuntimeError):client.request('GET','/nodes')
        for url in ['file:///tmp/api','http://name:password@127.0.0.1/api','http://127.0.0.1/api?x=1','http://127.0.0.1/api#x']:
            with patch.dict('os.environ',{'CRAWLABLITE_BASE_URL':url}):
                with self.assertRaises(RuntimeError):client.request('GET','/nodes')
if __name__=='__main__':unittest.main()
