<template>
  <section class="argparse-hints" :aria-label="text.title" :aria-busy="loading">
    <div class="hints-summary-row">
      <button v-if="hasHints && !embedded" type="button" class="hints-toggle" :aria-expanded="expanded" :aria-controls="bodyId" @click="expanded=!expanded"><el-icon class="hints-chevron" :class="{expanded}"><ArrowDown/></el-icon><strong>{{ expanded?text.hide:text.view }}</strong><span>{{ summary }}</span></button>
      <span v-else class="hints-state hints-compact-state" :class="{'hints-error':!!error}" :role="error?'alert':'status'" :title="error || (hasHints?text.readOnly:emptyMessage)"><strong>{{ text.title }}</strong><span>{{ hasHints?summary:compactMessage }}</span></span>
      <button type="button" class="hints-refresh" :disabled="loading || !command.trim()" @click="load">{{ text.refresh }}</button>
    </div>
    <div v-if="hasHints && expanded" :id="bodyId" class="hints-content">
      <p class="hints-notice">{{ text.notice }}</p>
      <template v-if="report">
        <p v-if="report.entry" class="hints-entry">{{ text.entry }} <code>{{ report.entry }}</code></p>
        <p v-if="warningMessage" class="hints-warning" role="status">{{ warningMessage }}</p>
        <p v-if="!report.arguments.length" class="hints-state">{{ emptyMessage }}</p>
        <ul v-else class="argument-list">
          <li v-for="(arg, index) in report.arguments" :key="`${arg.path}:${arg.line}:${index}`" class="argument-card">
            <div class="argument-header"><div class="argument-names"><code v-for="name in arg.names" :key="name">{{ name }}</code></div><span class="argument-badge" :class="{required:arg.required===true}">{{ arg.required===true?text.required:arg.required===false?text.optional:text.unknownRequired }}</span></div>
            <p class="argument-help">{{ arg.help_state==='known'?arg.help:arg.help_state==='dynamic'?text.dynamicHelp:arg.help_state==='suppressed'?text.hiddenHelp:text.noHelp }}</p>
            <dl class="argument-facts">
              <div><dt>{{ text.defaultValue }}</dt><dd><code>{{ defaultValue(arg) }}</code><span class="default-origin">{{ defaultOrigin(arg) }}</span></dd></div>
              <div><dt>{{ text.type }}</dt><dd><code>{{ arg.type_name==='not_specified'?text.noType:arg.type_name==='dynamic'?text.dynamic:arg.type_name }}</code><span v-if="arg.action!=='store'" class="argument-action">action={{ arg.action }}</span><span v-if="arg.positional" class="argument-action">{{ text.positional }}</span></dd></div>
              <div v-if="arg.choices_state!=='none'"><dt>{{ text.choices }}</dt><dd><code>{{ arg.choices_state==='known'?arg.choices_text:text.dynamic }}</code></dd></div>
              <div v-if="arg.nargs_text"><dt>nargs</dt><dd><code>{{ arg.nargs_text==='dynamic'?text.dynamic:arg.nargs_text }}</code></dd></div>
            </dl>
            <p v-if="arg.group || arg.group_required" class="argument-context">{{ arg.group }} <span v-if="arg.group_required">{{ text.requiredGroup }}</span></p>
            <p v-if="arg.notes.includes('scoped_declaration') || arg.notes.includes('conditional_declaration')" class="argument-context">{{ text.conditional }}</p>
            <p class="argument-source"><code>{{ arg.path }}:{{ arg.line }}</code><span v-if="multipleParsers">{{ arg.parser }}</span></p>
          </li>
        </ul>
      </template>
    </div>
  </section>
</template>

<script lang="ts" setup>
import {computed, onBeforeUnmount, onMounted, ref, watch} from 'vue';
import {useI18n} from 'vue-i18n';
import useRequest from '@/services/request';
import {ArrowDown} from '@element-plus/icons';

const props = defineProps({spiderId:{type:String,required:true},command:{type:String,default:''},embedded:Boolean});
const {get} = useRequest();
const {locale} = useI18n();
const zh = {
  title:'参数说明', view:'查看参数说明', hide:'收起参数说明', readOnly:'只读提示 · argparse.add_argument', refresh:'重新识别', loading:'读取中…',
  notice:'仅分析当前入口，不运行脚本、不自动填参；声明默认值可能与运行时不同。',
  entry:'入口', found:'个参数', noResult:'未识别到参数，不代表程序无参数', enterCommand:'先填写 Python 运行命令', noReadableEntry:'当前入口无法识别，可手动填写',
  loadError:'说明读取失败，仍可手动填写并运行。',
  empty:'入口中未识别到可确认的 argparse 参数声明；不代表程序没有参数。',
  unsupported:'当前命令不是可静态定位的 Python 文件/本地模块入口，请手动填写参数。',
  unavailable:'入口不可读取、语法不支持或超过识别限制，请检查运行命令和文件。',
  required:'必填', optional:'非必填', unknownRequired:'必填状态不确定', positional:'位置参数', defaultValue:'声明默认值',
  type:'类型', choices:'可选值', noType:'未指定', dynamic:'无法静态确定', noHelp:'未填写说明', dynamicHelp:'说明在运行时生成，无法静态确定', hiddenHelp:'help=SUPPRESS（不显示帮助）',
  explicit:'add_argument 显式设置', implicit:'未显式设置 · argparse 隐含', parserDefault:'ArgumentParser 默认', setDefault:'set_defaults 设置',
  suppressed:'SUPPRESS（不生成默认属性）', redacted:'已隐藏非空敏感默认值', requiredGroup:'互斥组至少选择一项，不是每项都必填',
  conditional:'函数/条件内声明：不保证启动时启用', partial:'部分内容无法静态确认；下列提示不是运行时完整参数表。',
  shadow:'发现项目内 argparse 同名模块，运行时可能不是标准库行为。',
};
const en:typeof zh = {
  title:'Parameter help', view:'View parameter help', hide:'Hide parameter help', readOnly:'Read only · argparse.add_argument', refresh:'Rescan', loading:'Reading…',
  notice:'Reads this entry only. No script execution or autofill; declared defaults may differ at runtime.',
  entry:'Entry', found:'parameters', noResult:'No parameters detected; this is not proof of none', enterCommand:'Enter a Python command first', noReadableEntry:'Entry cannot be inspected; enter parameters manually',
  loadError:'Could not read help; manual parameters and running remain available.',
  empty:'No confirmed argparse declarations in this entry. This does not mean the program has no arguments.',
  unsupported:'This command is not a statically resolvable Python file/local module entry. Enter parameters manually.',
  unavailable:'Entry is unreadable, has unsupported syntax or exceeds inspection limits. Check the command and file.',
  required:'Required', optional:'Optional', unknownRequired:'Required status unknown', positional:'Positional', defaultValue:'Declared default',
  type:'Type', choices:'Choices', noType:'Not specified', dynamic:'Cannot determine statically', noHelp:'No help provided', dynamicHelp:'Help is generated at runtime; cannot determine statically', hiddenHelp:'help=SUPPRESS (hidden help)',
  explicit:'Explicit add_argument default', implicit:'Not explicit · argparse implicit', parserDefault:'ArgumentParser default', setDefault:'Set by set_defaults',
  suppressed:'SUPPRESS (no default attribute)', redacted:'Non-empty sensitive default hidden', requiredGroup:'At least one in mutually exclusive group; not every item is required',
  conditional:'Function/conditional declaration: not necessarily enabled at launch', partial:'Some content cannot be confirmed statically; this is not a complete runtime argument list.',
  shadow:'A project-local argparse module may shadow the standard library at runtime.',
};
const text = computed(()=>locale.value==='en'?en:zh);
const report = ref<ArgumentHintsReport|null>(null);
const expanded=ref(!!props.embedded);
const hasHints=computed(()=>!!report.value?.arguments.length);
const bodyId=computed(()=>`run-parameter-help-${props.spiderId}`);
const loading = ref(false);
const error = ref('');
let sequence = 0;
let alive = true;
let timer:ReturnType<typeof setTimeout>|undefined;
const summary = computed(()=>loading.value?text.value.loading:report.value?.arguments.length?`${report.value.arguments.length} ${text.value.found}`:text.value.noResult);
const multipleParsers = computed(()=>new Set(report.value?.arguments.map(a=>a.parser) || []).size>1);
const warningMessage = computed(()=>report.value?.warnings.some(w=>w.code==='local_argparse_shadow')?text.value.shadow:report.value?.partial&&report.value.arguments.length?text.value.partial:'');
const emptyMessage = computed(()=>report.value?.status==='unsupported'?text.value.unsupported:report.value?.status==='unavailable'?text.value.unavailable:text.value.empty);
const compactMessage=computed(()=>loading.value?text.value.loading:error.value?text.value.loadError:!props.command.trim()?text.value.enterCommand:report.value?.status==='unsupported'||report.value?.status==='unavailable'?text.value.noReadableEntry:text.value.noResult);
function defaultValue(arg:ArgumentHint){
  if(arg.default_kind==='dynamic'||arg.default_kind==='unknown')return text.value.dynamic;
  if(arg.default_kind==='suppressed')return text.value.suppressed;
  if(arg.default_kind==='redacted')return text.value.redacted;
  return arg.default_text;
}
function defaultOrigin(arg:ArgumentHint){
  const origins:{[key:string]:string}={explicit:text.value.explicit,implicit:text.value.implicit,parser:text.value.parserDefault,set_defaults:text.value.setDefault};
  return origins[arg.default_kind] || '';
}
async function load(){
  if(timer!==undefined){clearTimeout(timer);timer=undefined;}
  const seq=++sequence, id=props.spiderId, command=props.command;
  report.value=null;error.value='';loading.value=!!command.trim();
  if(!id||!command.trim()){loading.value=false;return;}
  try{
    const res=await get<ArgumentHintsReport>(`/spiders/${id}/argument-hints`,{cmd:command});
    if(!alive||seq!==sequence||id!==props.spiderId||command!==props.command)return;
    if(res?.data?.version!==1||!Array.isArray(res.data.arguments)||!Array.isArray(res.data.warnings))throw new Error('Invalid hint report');
    report.value=res.data;
  }catch{
    if(alive&&seq===sequence)error.value=text.value.loadError;
  }finally{
    if(alive&&seq===sequence)loading.value=false;
  }
}
watch(()=>[props.spiderId,props.command],()=>{
  sequence++;report.value=null;error.value='';loading.value=!!props.command.trim();
  if(timer!==undefined)clearTimeout(timer);
  if(props.command.trim())timer=setTimeout(load,350);
});
onMounted(load);
onBeforeUnmount(()=>{alive=false;sequence++;if(timer!==undefined)clearTimeout(timer);});
</script>

<style lang="scss" scoped>
.argparse-hints{margin-top:10px;color:#627467;min-width:0;font-size:11px}
.hints-summary-row{display:flex;align-items:center;justify-content:space-between;gap:12px;min-height:30px}.hints-toggle{display:flex;align-items:center;gap:7px;min-width:0;flex-wrap:wrap;color:#436c52}.hints-toggle strong{font-weight:500}.hints-toggle>span{color:#899588}.hints-chevron{font-size:12px;transform:rotate(-90deg);transition:transform .15s}.hints-chevron.expanded{transform:rotate(0)}
.hints-summary-row button{border:0;background:transparent;font:inherit;padding:4px 0;cursor:pointer}.hints-refresh{flex-shrink:0;color:#7b877e}.hints-summary-row button:disabled{opacity:.5;cursor:not-allowed}.hints-summary-row button:focus-visible{outline:2px solid #2f6f53;outline-offset:3px;border-radius:3px}
.hints-summary-row .hints-compact-state{display:flex;align-items:center;flex-wrap:wrap;gap:8px;margin:0;font-size:11px;line-height:1.65;strong{font-weight:500}span{color:#899588}}.hints-summary-row .hints-error span{color:#b24747}
.hints-content{margin-top:8px;padding:10px 12px 12px;border:1px solid #e3e8df;border-radius:7px;background:#fafbf8;min-width:0}
.hints-notice,.hints-entry,.hints-state,.hints-warning,.hints-error{font-size:12px;line-height:1.7;margin:8px 0;overflow-wrap:anywhere}.hints-notice{color:#778379}.hints-warning{color:#8b6a26}.hints-error{color:#b24747}.hints-entry{color:#627369}
.argument-list{list-style:none;padding:0;margin:10px 0 0;display:grid;gap:9px;min-width:0}.argument-card{padding:12px;border:1px solid #e0e8e1;background:white;border-radius:8px;min-width:0}.argument-header{display:flex;align-items:flex-start;justify-content:space-between;gap:10px}.argument-names{display:flex;gap:6px;flex-wrap:wrap;min-width:0;code{font-size:12px;background:#edf4ee;color:#285940;border-radius:4px;padding:2px 5px;overflow-wrap:anywhere}}.argument-badge{flex-shrink:0;font-size:11px;color:#728078;background:#f3f5f3;border-radius:4px;padding:2px 5px;&.required{color:#965f26;background:#fcf3e6}}.argument-help{font-size:12px;line-height:1.65;margin:8px 0;color:#465b4e;overflow-wrap:anywhere;white-space:pre-wrap}
.argument-facts{margin:0;display:grid;gap:5px;font-size:12px;div{display:grid;grid-template-columns:84px minmax(0,1fr);gap:8px}dt{color:#89938c}dd{margin:0;min-width:0;overflow-wrap:anywhere;code{white-space:pre-wrap}}.default-origin,.argument-action{margin-left:8px;font-size:11px;color:#8a958d}}.argument-context{margin:7px 0 0;font-size:11px;line-height:1.6;color:#987438;overflow-wrap:anywhere}.argument-source{display:flex;gap:8px;flex-wrap:wrap;margin:7px 0 0;font-size:10px;color:#a2aaa5;overflow-wrap:anywhere}
@media(max-width:640px){.hints-content{padding:10px}.argument-card{padding:10px}.argument-facts div{grid-template-columns:75px minmax(0,1fr)}}
@media(prefers-reduced-motion:reduce){.hints-chevron{transition:none}}
</style>
