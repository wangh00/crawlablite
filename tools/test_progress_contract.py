"""Offline shape/reference checks; not proof of a running progress API. Dev deps: jsonschema, PyYAML."""
from pathlib import Path
import json,re,unittest
import jsonschema
import yaml

ROOT=Path(__file__).resolve().parents[1]
SKILL=ROOT/'skills/crawlablite-adapt'
SCHEMA=json.loads((SKILL/'references/task-progress-v1.schema.json').read_text(encoding='utf-8'))
VALIDATOR=jsonschema.Draft202012Validator(SCHEMA)

def snapshot(**changes):
 value={'schema_version':1,'sequence':12,'phase':'detail','completed':450,'total':1000,'unit':'url'}
 value.update(changes)
 return value

class ProgressContractTests(unittest.TestCase):
 def test_schema_and_all_portable_examples(self):
  jsonschema.Draft202012Validator.check_schema(SCHEMA)
  self.assertGreaterEqual(len(SCHEMA['examples']),5)
  for value in SCHEMA['examples']:
   with self.subTest(value=value):
    encoded=json.dumps(value,ensure_ascii=False,allow_nan=False).encode('utf-8')
    self.assertLessEqual(len(encoded),4096)
    VALIDATOR.validate(json.loads(encoded))
 def test_absolute_snapshots_unknown_totals_and_zero(self):
  for value in [snapshot(completed=0,total=None),snapshot(completed=0,total=0),snapshot(unit='页'),snapshot(failed=2,skipped=3)]:
   with self.subTest(value=value):VALIDATOR.validate(value)
 def test_no_implicit_merge_or_missing_core_fields(self):
  for field in ['schema_version','sequence','phase','completed','total','unit']:
   value=snapshot();del value[field]
   with self.subTest(field=field):self.assertFalse(VALIDATOR.is_valid(value))
 def test_numbers_are_bounded_nonnegative_integers(self):
  for field in ['completed','sequence','total','failed','skipped']:
   for invalid in [True,-1,1.5,9007199254740992,'450']:
    with self.subTest(field=field,invalid=invalid):self.assertFalse(VALIDATOR.is_valid(snapshot(**{field:invalid})))
  self.assertFalse(VALIDATOR.is_valid(snapshot(sequence=0)))
 def test_not_a_raw_counter_delta_or_task_control_channel(self):
  for extra in [{'delta':1},{'task_id':'another-task'},{'node_id':'another-node'},{'status':'finished'},{'auth_key':'do-not-send'},{'eta_seconds':60}]:
   with self.subTest(extra=list(extra)):self.assertFalse(VALIDATOR.is_valid(snapshot(**extra)))
 def test_explicit_schema_version_and_bounded_text(self):
  for changes in [{'schema_version':2},{'schema_version':True},{'phase':'../path'},{'phase':'阶段'},{'phase':''},{'phase':'a'*65},{'unit':''},{'unit':' '},{'unit':'x'*33},{'message':'x'*161},{'phase_label':'x'*65}]:
   with self.subTest(changes=changes):self.assertFalse(VALIDATOR.is_valid(snapshot(**changes)))
 def test_phase_reset_is_representable_without_fake_totals(self):
  # Phase/sequence ordering and total >= completed remain server checks, not JSON shape checks.
  previous=snapshot(sequence=20,completed=1000,total=1000)
  following=snapshot(sequence=21,phase='write',completed=0,total=None,unit='条')
  VALIDATOR.validate(previous);VALIDATOR.validate(following)
 def test_frontmatter_and_ui_metadata_remain_discoverable(self):
  source=(SKILL/'SKILL.md').read_text(encoding='utf-8')
  front=re.match(r'^---\n(.*?)\n---',source,re.S);self.assertIsNotNone(front)
  data=yaml.safe_load(front.group(1));self.assertEqual(data['name'],'crawlablite-adapt')
  ui=yaml.safe_load((SKILL/'agents/openai.yaml').read_text(encoding='utf-8'))
  self.assertIn('$crawlablite-adapt',ui['interface']['default_prompt'])
  self.assertTrue(25<=len(ui['interface']['short_description'])<=64)
  self.assertNotEqual(ui.get('policy',{}).get('allow_implicit_invocation'),False)
 def test_skill_package_references_resolve_without_platform_checkout(self):
  files=[SKILL/'SKILL.md',*list((SKILL/'references').glob('*.md'))]
  for file in files:
   source=file.read_text(encoding='utf-8')
   for link in re.findall(r'\[[^\]]+\]\(([^)]+)\)',source):
    target=link.split('#')[0]
    if not target or '://' in target:continue
    resolved=(file.parent/target).resolve()
    with self.subTest(file=file.name,link=link):
     self.assertTrue(resolved.is_relative_to(SKILL.resolve()))
     self.assertTrue(resolved.is_file())
 def test_repository_links_to_the_same_canonical_contract(self):
  for file in [ROOT/'README.md',ROOT/'docs/API-EXTENSIONS.md']:
   links=re.findall(r'\[[^\]]+\]\(([^)]+progress-adaptation\.md)\)',file.read_text(encoding='utf-8'))
   self.assertTrue(links)
   for link in links:self.assertEqual((file.parent/link).resolve(),(SKILL/'references/progress-adaptation.md').resolve())

if __name__=='__main__':unittest.main(verbosity=2)
