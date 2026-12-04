<template>
  <section class="collection-view" :aria-label="text.view">
    <!-- Intentionally no page title row: all controls share this toolbar. -->
    <div class="collection-toolbar" role="group" :aria-label="text.view">
      <div class="collection-search"><UiIcon name="search" :size="16"/><el-select v-model="searchTarget" filterable clearable popper-class="collection-search-options" :filter-method="filterSearch" :placeholder="text.search" :aria-label="text.search" @change="findNode"><el-option v-for="option in searchOptions" :key="option.id" :label="option.label" :value="option.id"><span>{{ option.label }}</span><small>{{ option.type }}</small></el-option></el-select></div>
      <div class="project-locator"><button type="button" class="locate-again" :aria-label="text.locateAgain" :title="text.locateAgain" :disabled="!located" @click="locateProject"><span>{{ text.locate }}</span><UiIcon class="locator-icon" name="maximize" :size="16"/></button><select id="collection-project-locator" v-model="located" :aria-label="text.locate" :disabled="!state.loaded" @change="locateProject"><option value="" disabled>{{ text.chooseProject }}</option><option v-for="root in roots" :key="root.id" :value="root.id">{{ root.title }}</option></select></div>
      <div class="toolbar-actions"><button type="button" :disabled="!ready" @click="autoLayout"><UiIcon name="workflow" :size="16"/><span>{{ text.autoLayout }}</span></button><button type="button" :disabled="!ready" @click="canvas?.fitAll()"><UiIcon name="maximize" :size="16"/><span>{{ text.fit }}</span></button></div>
      <div class="toolbar-end"><button v-if="allowed('/projects','add')" type="button" class="primary" @click="createProject"><UiIcon name="plus" :size="16"/><span>{{ text.newProject }}</span></button><button type="button" :disabled="state.loading||refreshing" :aria-busy="state.loading||refreshing" @click="refresh()"><UiIcon name="refresh" :size="16" :class="{spinning:state.loading||refreshing}"/><span>{{ text.refresh }}</span></button></div>
    </div>
    <div v-if="state.error" class="collection-read-error" role="alert">{{ text.resourcesFailed }} <button type="button" :disabled="state.loading" @click="refresh()">{{ text.retry }}</button></div>
    <div v-if="partial" class="collection-partial"><span>{{ text.partial }} · {{ state.projects.length }}/{{ state.projectTotal }} {{ text.project }} · {{ state.spiders.length }}/{{ state.spiderTotal }} {{ text.spider }}</span><button v-if="state.resourceSize<1000" type="button" :disabled="state.loading" @click="refresh(true)">{{ text.moreResources }}</button><span v-else>{{ text.resourceLimit }}</span></div>
    <div v-if="storageBlocked" class="collection-storage-note" role="status">{{ text.storageBlocked }}</div>
    <TaskOperationNotice/>
    <CollectionCanvas ref="canvas" :nodes="graph.nodes" :edges="graph.edges" :selected="selected" :matches="matches" :partial="partial" :ready="ready" :empty="state.loaded&&!state.projects.length&&!state.spiders.length" :initial-camera="saved?.camera" @select="selected=$event" @toggle="toggle" @more="reader.readTasks($event,true)" @retry="reader.readTasks($event)" @move="moveNode" @camera="saveCamera" @visible="visibleBranches=$event">
      <template #actions="{node}">
        <router-link v-if="node.kind==='project'&&!node.project?.unresolved&&allowed('/projects','view')" class="graph-action-link" :to="`/projects/${node.project?._id}/spiders`"><UiIcon name="external-link" :size="13"/>{{ text.details }}</router-link>
        <router-link v-if="node.kind==='independent'&&allowed('/spiders','view')" class="graph-action-link" to="/spiders"><UiIcon name="bot" :size="13"/>{{ text.spider }}</router-link>
        <template v-if="node.spider&&node.kind==='spider'">
          <router-link v-if="allowed('/spiders','view')&&canManageResource(store,node.spider,'spider')" class="graph-action-link" :to="`/spiders/${node.spider._id}/overview`"><UiIcon name="external-link" :size="13"/>{{ text.details }}</router-link>
          <router-link v-if="allowed('/spiders','view')&&canManageResource(store,node.spider,'spider')" class="graph-action-link" :to="`/spiders/${node.spider._id}/files`"><UiIcon name="folder" :size="13"/>{{ text.files }}</router-link>
          <button v-if="allowed('/spiders','run')&&canManageResource(store,node.spider,'spider')" type="button" class="graph-action-button" :disabled="openingRun" @click="runSpider(node.spider)"><UiIcon name="play" :size="13"/>{{ openingRun?text.loading:text.run }}</button>
        </template>
        <template v-if="node.task">
          <router-link v-if="allowed('/tasks','view-logs')" class="graph-action-link" :to="`/tasks/${node.task._id}/logs`"><UiIcon name="file-text" :size="13"/>{{ text.logs }}</router-link>
          <router-link v-if="allowed('/tasks','view')" class="graph-action-link" :to="`/tasks/${node.task._id}/overview`"><UiIcon name="external-link" :size="13"/>{{ text.details }}</router-link>
          <TaskRowActions :task="node.task" detail permission-path="/tasks" :refresh-list="false" @changed="reader.readTasks(node.task.spider_id)"/>
        </template>
      </template>
    </CollectionCanvas>
    <CreateEditProjectDialog v-if="projectDialogMounted"/>
    <RunSpiderDialog v-if="runDialogMounted"/>
  </section>
</template>
<script setup lang="ts">
import {computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, watch} from 'vue';
import {useStore} from 'vuex';
import {ElMessage, ElMessageBox} from 'element-plus';
import UiIcon from '@/components/icon/UiIcon.vue';
import CollectionCanvas from '@/components/collection/CollectionCanvas.vue';
import CreateEditProjectDialog from '@/components/project/CreateEditProjectDialog.vue';
import RunSpiderDialog from '@/components/spider/RunSpiderDialog.vue';
import TaskRowActions from '@/components/task/TaskRowActions.vue';
import TaskOperationNotice from '@/components/task/TaskOperationNotice.vue';
import useRequest from '@/services/request';
import {CollectionReader, createCollectionState} from '@/services/collectionView';
import {buildCollectionGraph, Camera, GraphNode, INDEPENDENT, parseCollectionView, Point, projectKey, resourceId, spiderKey, taskKey} from '@/utils/collectionGraph';
import {useCollectionViewText} from '@/utils/collectionViewText';
import {canManageResource} from '@/utils/ownership';
import {provideTaskClock, useVisiblePoll} from '@/utils/visiblePoll';
const text=useCollectionViewText(), store=useStore<RootStoreState>(), {get}=useRequest();
provideTaskClock();
const state=reactive(createCollectionState()), reader=new CollectionReader(get,state);
const canvas=ref<InstanceType<typeof CollectionCanvas>>(), ready=ref(false), refreshing=ref(false), selected=ref(''), located=ref(''), visibleBranches=ref<string[]>([]);
const projectDialogMounted=ref(false), runDialogMounted=ref(false), storageBlocked=ref(false);
const openingRun=ref(false);
const identity=store.getters['user/me']?._id, storageKey=resourceId(identity)?`crawlablite.collection.v1:${identity}`:'';
let saved:ReturnType<typeof parseCollectionView>;
try {saved=storageKey?parseCollectionView(localStorage.getItem(storageKey)):undefined;} catch {storageBlocked.value=true;}
const positions=ref<Record<string,Point>>(saved?.positions||{}), collapsed=ref(new Set(saved?.collapsed||[]));
let lastCamera=saved?.camera, saveTimer:ReturnType<typeof setTimeout>|undefined, disposed=false, seeded=false, pollCursor=0;
const allowed=(path:string,action:string)=>!store.state.layout.actionVisibleFn||store.state.layout.actionVisibleFn(path,action as any);
const graph=computed(()=>buildCollectionGraph(state.projects,state.spiders,state.tasks,collapsed.value,positions.value,text.value.independent,text.value.unknownProject));
const roots=computed(()=>graph.value.nodes.filter(n=>!n.parent));
const partial=computed(()=>state.projects.length<state.projectTotal||state.spiders.length<state.spiderTotal);
const saveNow=()=>{if(!storageKey)return;try {localStorage.setItem(storageKey,JSON.stringify({version:1,positions:Object.fromEntries(Object.entries(positions.value).slice(-2000)),collapsed:[...collapsed.value].slice(-2000),camera:lastCamera}));}catch{storageBlocked.value=true;}};
const save=()=>{
  clearTimeout(saveTimer); if(disposed||!storageKey)return;
  saveTimer=setTimeout(saveNow,180);
};
const saveCamera=(value:Camera)=>{lastCamera=value;save();};
const moveNode=(id:string,point:Point|undefined,finished=true)=>{if(point&&Number.isFinite(point.x)&&Number.isFinite(point.y))positions.value[id]={x:Math.max(-1000000,Math.min(1000000,point.x)),y:Math.max(-1000000,Math.min(1000000,point.y))};if(finished)save();};
const openBranches=()=>graph.value.nodes.filter(n=>n.kind==='spider'&&n.expanded).map(n=>n.spider!._id!);
const refresh=async(more=false)=>{
  if(refreshing.value)return;refreshing.value=true;
  try {
    await reader.refresh(more); if(disposed)return;
    if(!seeded&&state.loaded){
      seeded=true;
      if(!saved){
        roots.value.filter(n=>n.id!==INDEPENDENT).slice(1).forEach(n=>collapsed.value.add(n.id));
        const firstRoot=roots.value.find(n=>n.kind==='project')?.id||INDEPENDENT;
        let opened=false;
        for(const spider of state.spiders){const root=spider.project_id&&!/^0{24}$/.test(spider.project_id)?projectKey(spider.project_id):INDEPENDENT;if(root===firstRoot&&!opened){opened=true;}else collapsed.value.add(spiderKey(spider._id!));}
      }
      await reader.refreshTasks(openBranches().slice(0,20));
      selected.value=graph.value.nodes.find(n=>n.task?.status==='running')?.id||graph.value.nodes.find(n=>n.kind==='spider')?.id||'';
    }else await reader.refreshTasks(visibleBranches.value.slice(0,20));
    if(!disposed)ready.value=true;
  }finally{if(!disposed)refreshing.value=false;}
};
const toggle=async(id:string)=>{
  const before=graph.value.nodes.find(n=>n.id===id);
  if(before?.spider?.can_manage===false)return;
  if(collapsed.value.has(id))collapsed.value.delete(id);else collapsed.value.add(id);
  selected.value=id;save();
  await nextTick();if(before)canvas.value?.keepNodePosition(before);
  if(!collapsed.value.has(id)){
    const node=graph.value.nodes.find(n=>n.id===id);
    if(node?.spider)await reader.readTasks(node.spider._id!);
    else await reader.refreshTasks(graph.value.nodes.filter(n=>n.parent===id&&n.kind==='spider'&&n.expanded).map(n=>n.spider!._id!).slice(0,20));
    if(!disposed&&!collapsed.value.has(id)&&node){await nextTick();canvas.value?.keepNodePosition(node);}
  }
};
const locateProject=()=>{const root=roots.value.find(n=>n.id===located.value);if(root)canvas.value?.focusNodes(graph.value.nodes.filter(n=>n.root===root.id).map(n=>n.id));};
const autoLayout=async()=>{
  if(Object.keys(positions.value).length){try{await ElMessageBox.confirm(text.value.autoConfirm,text.value.autoLayout,{type:'warning',confirmButtonText:text.value.confirm,cancelButtonText:text.value.cancel});}catch{return;}}
  positions.value={};await nextTick();canvas.value?.fitAll();save();
};
const searchTarget=ref<string>(), searchQuery=ref('');
const searchIndex=computed(()=>{
  const options=roots.value.map(n=>({id:n.id,label:n.title,type:n.kind==='independent'?text.value.group:text.value.project,spider:undefined as Spider|undefined,root:n.id}));
  for(const spider of state.spiders)options.push({id:spiderKey(spider._id!),label:spider.name||`#${spider._id!.slice(-6)}`,type:text.value.spider,spider,root:spider.project_id&&!/^0{24}$/.test(spider.project_id)?projectKey(spider.project_id):INDEPENDENT});
  for(const [spiderId,branch] of Object.entries(state.tasks)){const spider=state.spiders.find(s=>s._id===spiderId);if(!spider)continue;for(const task of branch.rows)options.push({id:taskKey(task._id!),label:`${text.value.task} #${task._id!.slice(-6)} · ${spider.name||''}`,type:text.value.task,spider,root:spider.project_id&&!/^0{24}$/.test(spider.project_id)?projectKey(spider.project_id):INDEPENDENT});}
  return options;
});
const matches=computed(()=>{const q=searchQuery.value.trim().toLocaleLowerCase();return q?searchIndex.value.filter(n=>(n.label+' '+n.id).toLocaleLowerCase().includes(q)).map(n=>n.id):[];});
const searchOptions=computed(()=>searchIndex.value.filter(n=>!searchQuery.value||matches.value.includes(n.id)).slice(0,30));
const filterSearch=(query:string)=>{searchQuery.value=query.slice(0,100);};
const findNode=async(id:string|undefined)=>{
  if(!id){searchQuery.value='';return;}
  const option=searchIndex.value.find(n=>n.id===id);if(!option)return;
  collapsed.value.delete(option.root);
  if(option.spider){collapsed.value.delete(spiderKey(option.spider._id!));if(id.startsWith('spider:'))await reader.readTasks(option.spider._id!);}
  selected.value=id;await nextTick();canvas.value?.focusNodes([id]);save();
};
const createProject=()=>{
  if(!allowed('/projects','add'))return;
  projectDialogMounted.value=true;
  store.commit('project/resetForm');store.commit('project/resetFormList');store.commit('project/resetReadonlyFormFields');store.commit('project/resetSelectedFormFields');store.commit('project/setCreateEditDialogTabName','single');store.commit('project/setIsSelectiveForm',false);store.commit('project/showDialog','create');
};
const runSpider=async(spider:Spider)=>{
  if(openingRun.value||!allowed('/spiders','run')||!canManageResource(store,spider,'spider'))return;
  openingRun.value=true;
  try {
  // Refresh the execution config immediately before opening the existing dialog.
  const res=await get(`/spiders/${spider._id}`,undefined,{timeout:10000}).catch(()=>undefined);
  if(disposed)return;
  if(!res?.data){ElMessage.error(text.value.runOpenFailed);return;}
  if(!canManageResource(store,res.data,'spider'))return;
  // Run settings only need node labels, not protected global result catalogs.
  await store.dispatch('node/getAllList');
  if(disposed)return;
  runDialogMounted.value=true;await nextTick();store.commit('spider/setForm',res.data);store.commit('spider/showDialog','run');
  }finally{openingRun.value=false;}
};
watch(()=>store.state.project.activeDialogKey,(current,previous)=>{if(!current&&previous==='create'&&projectDialogMounted.value)void refresh();});
watch(()=>store.state.spider.activeDialogKey,(current,previous)=>{if(!current&&previous==='run'&&runDialogMounted.value)void refresh();});
watch(()=>graph.value.nodes.map(n=>n.id),(ids)=>{if(selected.value&&!ids.includes(selected.value))selected.value='';});
const {refresh:pollRefresh}=useVisiblePoll(async()=>{
  if(!ready.value||refreshing.value)return;
  // Rotate through visible branches; even a fully zoomed-out view has bounded work.
  const ids=visibleBranches.value;if(!ids.length)return;
  const batch=Array.from({length:Math.min(12,ids.length)},(_,i)=>ids[(pollCursor+i)%ids.length]);pollCursor=(pollCursor+batch.length)%ids.length;
  await reader.refreshTasks(batch,true);
},()=>ready.value&&visibleBranches.value.length?5000:false,false);
watch([ready,visibleBranches],([isReady,ids],[wasReady,previous])=>{if(isReady&&ids.length&&(!wasReady||!previous.length))void pollRefresh();});
onMounted(()=>void refresh());
onBeforeUnmount(()=>{clearTimeout(saveTimer);saveNow();disposed=true;reader.dispose();});
</script>
<style lang="scss" scoped>
.collection-view{display:flex;flex-direction:column;box-sizing:border-box;height:100%;min-height:600px;min-width:0;padding:16px 20px 18px;gap:12px;color:var(--ui-text);--graph-bg:#f8fafb;--graph-grid:#e9edf0;--graph-node-border:#d9e1dd;--graph-edge:#a3b2a8;--graph-selected:#f2faf4;--graph-green-soft:#e4f5e9;--graph-mini-node:#adbdb2;--graph-mini-view:#22c55e08}
:global(:root[data-theme=dark] .collection-view){--graph-bg:#101411;--graph-grid:#1b231e;--graph-node-border:#3a473e;--graph-edge:#536158;--graph-selected:#15281b;--graph-green-soft:#173d25;--graph-mini-node:#64736a;--graph-mini-view:#22c55e08}
.collection-toolbar{display:flex;align-items:center;flex-wrap:wrap;gap:10px 14px;min-height:36px;flex-shrink:0}
.collection-toolbar button,.graph-action-button{display:inline-flex;align-items:center;justify-content:center;gap:7px;box-sizing:border-box;height:34px;padding:0 12px;border:1px solid var(--ui-border);border-radius:6px;font:500 12px var(--cl-ui-font);line-height:1;white-space:nowrap;cursor:pointer;--cl-action-bg:var(--ui-panel);--cl-action-ink:var(--ui-text)}
.collection-toolbar button:hover{--cl-action-bg:var(--ui-hover)}.collection-toolbar button:disabled{opacity:.45;cursor:not-allowed}
.collection-toolbar button.primary{--cl-action-bg:#18181b;--cl-action-ink:#fff;--cl-action-border:#18181b}
:global(:root[data-theme=dark] .collection-toolbar button.primary){--cl-action-bg:#22c55e;--cl-action-ink:#062510;--cl-action-border:#22c55e}
.collection-search{position:relative;width:210px;min-width:150px;display:flex;align-items:center;color:var(--ui-muted)}.collection-search>.ui-icon{position:absolute;left:10px;z-index:1;pointer-events:none}.collection-search :deep(.el-select){width:100%}.collection-search :deep(.el-input__inner){height:34px;line-height:34px;padding-left:34px;font-size:12px;color:var(--ui-text);background:var(--ui-panel);border-color:var(--ui-border)}
.project-locator{display:flex;align-items:center;gap:10px;border-left:1px solid var(--ui-border);padding-left:14px;font-size:12px;color:var(--ui-secondary)}
.locator-icon{display:none}
.project-locator .locate-again{white-space:nowrap;font-weight:500;border:0;padding:0;--cl-action-bg:transparent;--cl-action-ink:var(--ui-secondary)}.project-locator .locate-again:disabled{opacity:1;color:var(--ui-secondary)}.project-locator select{width:164px;min-width:0;box-sizing:border-box;height:34px;border:1px solid var(--ui-border);border-radius:6px;padding:0 9px;font:12px var(--cl-ui-font);color:var(--ui-text);background:var(--ui-panel);text-overflow:ellipsis;cursor:pointer}
.toolbar-actions,.toolbar-end{display:flex;align-items:center;gap:8px}.toolbar-actions{border-left:1px solid var(--ui-border);padding-left:14px}.toolbar-end{margin-left:auto}
.collection-read-error,.collection-partial,.collection-storage-note{display:flex;align-items:center;flex-wrap:wrap;gap:10px;font-size:11px;color:var(--ui-muted);line-height:1.6}.collection-read-error{color:#d17b54}.collection-read-error button,.collection-partial button{border:0;background:transparent;padding:2px;color:inherit;font:inherit;cursor:pointer;text-decoration:underline}
.collection-view>:deep(.task-operation-notice){margin:0}
.graph-action-link,.graph-action-button{display:inline-flex;align-items:center;justify-content:center;gap:5px;box-sizing:border-box;border:1px solid var(--ui-border);border-radius:5px;height:30px;padding:0 8px;color:var(--ui-secondary);font:500 13px var(--cl-ui-font);white-space:nowrap;text-decoration:none;background:var(--ui-panel)}
.graph-action-link:hover{color:var(--ui-text);background:var(--ui-hover)}
.collection-view :deep(.node-actions .el-button){font-size:13px;height:30px;min-height:0;padding:0 8px}
.collection-view :deep(.node-actions .el-button--danger){--cl-action-bg:transparent;--cl-action-ink:#e47e79;--cl-action-border:#ad555550}
.spinning{animation:graph-spin 1s linear infinite}
@keyframes graph-spin{to{transform:rotate(360deg)}}
@media(max-width:1200px){.collection-view{padding:14px}.collection-toolbar{gap:10px}.collection-search{width:185px}.project-locator{gap:7px;padding-left:10px}.project-locator select{width:140px}.toolbar-actions{padding-left:10px}}
@media(max-width:600px){.collection-view{padding:10px;min-height:600px}.collection-toolbar{gap:9px}.collection-search{width:calc(50% - 5px);min-width:0}.project-locator{width:calc(50% - 5px);border:0;padding:0;box-sizing:border-box}.project-locator .locate-again{width:24px;padding:0;flex-shrink:0}.project-locator .locate-again span{display:none}.project-locator .locator-icon{display:inline-block}.project-locator select{width:100%}.toolbar-actions{border:0;padding:0}.collection-toolbar button{padding:0 9px;gap:5px;font-size:11px}.toolbar-end{gap:6px}.collection-view :deep(.collection-canvas){min-height:450px}}
@media(prefers-reduced-motion:reduce){.spinning{animation:none}}
</style>
<style>
.collection-search-options .el-select-dropdown__item{display:flex;justify-content:space-between;gap:14px}.collection-search-options .el-select-dropdown__item small{color:var(--ui-muted);font-size:10px}.collection-search-options .el-select-dropdown__item>span{overflow:hidden;text-overflow:ellipsis;white-space:nowrap}
</style>
