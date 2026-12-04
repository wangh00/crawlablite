<template>
  <div ref="surface" class="collection-canvas" :class="{panning:gesture?.kind==='pan',moving:gesture?.kind==='node'}" tabindex="0" role="region" :aria-label="text.view" :aria-description="text.keyboard" :style="gridStyle" @pointerdown="pointerDown" @pointermove="pointerMove" @pointerup="pointerEnd" @pointercancel="pointerEnd" @lostpointercapture="lostCapture" @wheel.prevent="wheel" @keydown="keyDown" @click.capture="suppressClick">
    <div class="graph-world" :class="{animating}" :style="worldStyle">
      <svg class="graph-edges" aria-hidden="true"><path v-for="edge in edges" :key="edge.id" :d="edge.path" :class="{highlighted:ancestry.has(edge.to)}"/><g v-for="node in renderedNodes" :key="node.id"><circle v-if="node.parent" :cx="node.x+node.width/2" :cy="node.y" r="3.5" :class="{highlighted:ancestry.has(node.id)}"/><circle v-if="childIds.has(node.id)" :cx="node.x+node.width/2" :cy="node.y+node.height" r="3.5" :class="{highlighted:ancestry.has(node.id)}"/></g></svg>
      <CollectionNode v-for="node in renderedNodes" :key="node.id" :node="node" :selected="selected===node.id" :ancestor="ancestry.has(node.id)" :matched="matches.includes(node.id)" :partial="partial" @select="$emit('select',$event)" @toggle="$emit('toggle',$event)" @more="$emit('more',$event)" @retry="$emit('retry',$event)" @move="keyboardMove"><template #actions="scope"><slot name="actions" v-bind="scope"/></template></CollectionNode>
    </div>
    <div v-if="!ready||empty" class="graph-empty" role="status"><UiIcon :name="ready?'workflow':'refresh'" :size="32"/><strong>{{ ready?text.empty:text.loading }}</strong><router-link v-if="ready" to="/spiders">{{ text.emptyAction }} <UiIcon name="external-link" :size="13"/></router-link></div>
    <div class="canvas-controls" @pointerdown.stop @wheel.stop>
      <div class="zoom-controls"><button type="button" :disabled="camera.zoom<=MIN_ZOOM" :aria-label="text.zoomOut" :title="text.zoomOut" @click="zoomBy(1/1.2)"><UiIcon name="minus" :size="16"/></button><button type="button" class="zoom-value" :aria-label="text.resetZoom" @click="zoomTo(1)">{{ Math.round(camera.zoom*100) }}%</button><button type="button" :disabled="camera.zoom>=MAX_ZOOM" :aria-label="text.zoomIn" :title="text.zoomIn" @click="zoomBy(1.2)"><UiIcon name="plus" :size="16"/></button></div>
      <button type="button" :title="text.fit" :aria-label="text.fit" @click="fitAll"><UiIcon name="maximize" :size="17"/></button>
      <el-popover placement="top-start" :width="300" trigger="click"><template #reference><button type="button" :aria-label="text.help" :title="text.help"><UiIcon name="help" :size="17"/></button></template><p class="collection-help">{{ text.helpBody }}</p><p class="collection-help">{{ text.keyboard }}</p></el-popover>
    </div>
    <svg v-if="nodes.length&&ready" ref="mini" class="graph-minimap" role="img" :aria-label="text.minimap" :viewBox="`${miniBounds.x} ${miniBounds.y} ${miniBounds.width} ${miniBounds.height}`" preserveAspectRatio="none" @pointerdown.stop.prevent="miniDown" @pointermove.stop.prevent="miniMove" @pointerup.stop="miniEnd" @pointercancel.stop="miniEnd" @wheel.stop>
      <path v-for="edge in edges" :key="edge.id" :d="edge.path" class="mini-edge"/>
      <rect v-for="node in nodes" :key="node.id" :x="node.x" :y="node.y" :width="node.width" :height="node.height" rx="12" :class="{selected:ancestry.has(node.id)}"/>
      <rect class="mini-viewport" :x="-camera.x/camera.zoom" :y="-camera.y/camera.zoom" :width="viewport.width/camera.zoom" :height="viewport.height/camera.zoom"/>
    </svg>
    <span class="graph-sr-status" role="status" aria-live="polite">{{ announcement }}</span>
  </div>
</template>
<script setup lang="ts">
import {computed, nextTick, onBeforeUnmount, onMounted, reactive, ref, shallowRef, watch} from 'vue';
import UiIcon from '@/components/icon/UiIcon.vue';
import CollectionNode from './CollectionNode.vue';
import {boundsOf, Camera, clampZoom, collectionGridPeriod, fitCamera, GraphEdge, GraphNode, initialCollectionCamera, inViewport, MAX_ZOOM, MIN_ZOOM, Point, worldPoint, zoomAt} from '@/utils/collectionGraph';
import {useCollectionViewText} from '@/utils/collectionViewText';
const props = defineProps<{nodes: GraphNode[]; edges: GraphEdge[]; selected: string; matches: string[]; partial: boolean; ready: boolean; empty: boolean; initialCamera?: Camera}>();
const emit = defineEmits(['select','toggle','more','retry','move','camera','visible']);
const text = useCollectionViewText(), surface = ref<HTMLDivElement>(), mini = ref<SVGSVGElement>();
const camera = reactive<Camera>(props.initialCamera || {x:0,y:0,zoom:1}), viewport = reactive({width:0,height:0});
const animating = ref(false), announcement = ref('');
let observer: ResizeObserver | undefined, fitted = false, animationTimer: ReturnType<typeof setTimeout> | undefined, visibleTimer: ReturnType<typeof setTimeout> | undefined, disposed = false;
const worldStyle = computed(() => ({transform:`translate(${camera.x}px,${camera.y}px) scale(${camera.zoom})`}));
const gridStyle = computed(() => ({backgroundSize:`${collectionGridPeriod(camera.zoom)}px ${collectionGridPeriod(camera.zoom)}px`, backgroundPosition:`${camera.x}px ${camera.y}px`}));
const nodeMap = computed(() => new Map(props.nodes.map(n => [n.id,n])));
const ancestry = computed(() => {const ids = new Set<string>(); let node = nodeMap.value.get(props.selected); while (node && !ids.has(node.id)) {ids.add(node.id); node = nodeMap.value.get(node.parent || '');} return ids;});
const renderedNodes = computed(() => props.nodes.filter(node => inViewport(node,camera,viewport,300) || node.id===props.selected));
const childIds = computed(() => new Set(props.nodes.map(n=>n.parent)));
const miniBounds = computed(() => {const b = boundsOf(props.nodes); return {x:b.x-140,y:b.y-140,width:b.width+280,height:b.height+280};});
const localPoint = (e: {clientX:number;clientY:number}) => {const box = surface.value!.getBoundingClientRect(); return {x:e.clientX-box.left,y:e.clientY-box.top};};
const persistCamera = () => emit('camera',{...camera});
const applyCamera = (value: Camera, smooth = false) => {
  clearTimeout(animationTimer); animating.value = smooth && !window.matchMedia('(prefers-reduced-motion: reduce)').matches;
  Object.assign(camera,value); persistCamera();
  if (animating.value) animationTimer = setTimeout(()=>{animating.value=false;},240);
};
const fitAll = () => {if (!viewport.width || !props.ready) return; applyCamera(fitCamera(boundsOf(props.nodes),viewport),true);};
const focusNodes = (ids: string[]) => {const nodes = props.nodes.filter(n=>ids.includes(n.id)); if (!nodes.length) return; applyCamera(fitCamera(boundsOf(nodes),viewport,1),true); announcement.value=text.value.locateDone+' · '+nodes[0].title;};
const keepNodePosition = (before: {id:string;x:number;y:number}) => {
  const after=nodeMap.value.get(before.id);if(!after)return;
  applyCamera({...camera,x:camera.x+(before.x-after.x)*camera.zoom,y:camera.y+(before.y-after.y)*camera.zoom});
};
const zoomTo = (zoom: number) => applyCamera(zoomAt(camera,{x:viewport.width/2,y:viewport.height/2},zoom));
const zoomBy = (factor: number) => zoomTo(camera.zoom*factor);
const wheel = (e: WheelEvent) => {if ((e.target as HTMLElement).closest('button,a,input,.node-actions')) return; applyCamera(zoomAt(camera,localPoint(e),camera.zoom*Math.exp(-Math.max(-80,Math.min(80,e.deltaY))*.004)));};
interface Gesture {kind:'pan'|'node'|'pinch'; pointer:number; start:Point; origin:Point; camera:Camera; node?:string; moved:boolean; distance?:number; anchor?:Point}
const gesture = shallowRef<Gesture>(), pointers = new Map<number,Point>();
let suppress = false;
const pointerDown = (e: PointerEvent) => {
  if (e.button!==0 && e.button!==1) return;
  const target=e.target as HTMLElement;
  if (target.closest('.canvas-controls,.graph-minimap,.node-actions') || target.closest('button,a,input,select')&&!target.closest('[data-node-drag]')) return;
  const point=localPoint(e); pointers.set(e.pointerId,point);
  surface.value!.setPointerCapture(e.pointerId);
  animating.value=false;
  if (pointers.size===2) {
    const [a,b]=[...pointers.values()], center={x:(a.x+b.x)/2,y:(a.y+b.y)/2};
    gesture.value={kind:'pinch',pointer:e.pointerId,start:center,origin:{x:camera.x,y:camera.y},camera:{...camera},moved:true,distance:Math.hypot(a.x-b.x,a.y-b.y),anchor:worldPoint(center,camera)}; return;
  }
  const id=target.closest('[data-node-id]')?.getAttribute('data-node-id'), node=id?nodeMap.value.get(id):undefined;
  gesture.value={kind:node&&e.button!==1?'node':'pan',pointer:e.pointerId,start:point,origin:node?{x:node.x,y:node.y}:{x:camera.x,y:camera.y},camera:{...camera},node:node?.id,moved:false};
  if (!node) surface.value?.focus({preventScroll:true});
  e.preventDefault();
};
const pointerMove = (e: PointerEvent) => {
  if (!pointers.has(e.pointerId)) return;
  const point=localPoint(e); pointers.set(e.pointerId,point); const g=gesture.value; if (!g) return;
  if (g.kind==='pinch'&&pointers.size>=2) {
    const [a,b]=[...pointers.values()], center={x:(a.x+b.x)/2,y:(a.y+b.y)/2}; const zoom=clampZoom(g.camera.zoom*Math.hypot(a.x-b.x,a.y-b.y)/Math.max(1,g.distance!));
    Object.assign(camera,{x:center.x-g.anchor!.x*zoom,y:center.y-g.anchor!.y*zoom,zoom}); return;
  }
  if (g.pointer!==e.pointerId) return;
  const dx=point.x-g.start.x,dy=point.y-g.start.y;
  if (!g.moved&&Math.hypot(dx,dy)<4) return;
  if (!g.moved) {gesture.value={...g,moved:true}; if(g.node) emit('select',g.node);}
  if (g.kind==='node') emit('move',g.node,{x:g.origin.x+dx/g.camera.zoom,y:g.origin.y+dy/g.camera.zoom},false);
  else {camera.x=g.origin.x+dx;camera.y=g.origin.y+dy;}
};
const pointerEnd = (e: PointerEvent) => {
  const g=gesture.value;
  if (!pointers.has(e.pointerId)) return;
  pointers.delete(e.pointerId);
  if (g?.moved) {suppress=true; persistCamera(); if(g.node) emit('move',g.node,undefined,true);}
  else if(g?.node) emit('select',g.node);
  else emit('select','');
  gesture.value=undefined;
  if (surface.value?.hasPointerCapture(e.pointerId)) surface.value.releasePointerCapture(e.pointerId);
  // End the entire pinch to avoid jumps when one finger remains on screen.
  for (const id of pointers.keys()) if(surface.value?.hasPointerCapture(id)) surface.value.releasePointerCapture(id);
  pointers.clear();
};
const lostCapture = (e: PointerEvent) => {if(pointers.has(e.pointerId)) pointerEnd(e);};
const suppressClick = (e: MouseEvent) => {if(suppress){e.preventDefault();e.stopPropagation();suppress=false;}};
const keyboardMove = (id:string,p:Point) => emit('move',id,p,true);
const keyDown = (e: KeyboardEvent) => {
  if (e.target!==surface.value) return;
  const delta=({ArrowLeft:[80,0],ArrowRight:[-80,0],ArrowUp:[0,80],ArrowDown:[0,-80]} as Record<string,number[]>)[e.key];
  if(delta){e.preventDefault();applyCamera({...camera,x:camera.x+delta[0],y:camera.y+delta[1]});}
  else if(['+','=','-','f','F','Escape'].includes(e.key)){e.preventDefault();if(e.key==='Escape') emit('select','');else if(e.key.toLowerCase()==='f')fitAll();else zoomBy(e.key==='-'?1/1.2:1.2);}
};
let minimapPointer:number|undefined;
const centerMini = (e: PointerEvent) => {const box=mini.value!.getBoundingClientRect(),b=miniBounds.value;const x=b.x+(e.clientX-box.left)/box.width*b.width,y=b.y+(e.clientY-box.top)/box.height*b.height;applyCamera({x:viewport.width/2-x*camera.zoom,y:viewport.height/2-y*camera.zoom,zoom:camera.zoom});};
const miniDown = (e: PointerEvent) => {minimapPointer=e.pointerId;mini.value!.setPointerCapture(e.pointerId);centerMini(e);};
const miniMove = (e: PointerEvent) => {if(minimapPointer===e.pointerId)centerMini(e);};
const miniEnd = (e: PointerEvent) => {if(minimapPointer===e.pointerId){minimapPointer=undefined;if(mini.value?.hasPointerCapture(e.pointerId))mini.value.releasePointerCapture(e.pointerId);}};
const visibleBranches = computed(() => {
  const visibleParents=new Set(props.nodes.filter(n=>n.parent&&inViewport(n,camera,viewport,150)).map(n=>n.parent));
  return props.nodes.filter(n=>n.kind==='spider'&&n.expanded&&(inViewport(n,camera,viewport,150)||visibleParents.has(n.id))).map(n=>n.spider!._id!);
});
watch(visibleBranches,ids=>{clearTimeout(visibleTimer);visibleTimer=setTimeout(()=>{if(!disposed)emit('visible',ids);},120);},{immediate:true});
watch(()=>[props.ready,viewport.width,viewport.height],async()=>{
  if(!fitted&&props.ready&&viewport.width){
    fitted=true;await nextTick();
    applyCamera(initialCollectionCamera(props.nodes,viewport,props.initialCamera));
  }
});
onMounted(()=>{observer=new ResizeObserver(entries=>{const box=entries[0].contentRect;Object.assign(viewport,{width:box.width,height:box.height});});if(surface.value)observer.observe(surface.value);});
onBeforeUnmount(()=>{disposed=true;observer?.disconnect();clearTimeout(animationTimer);clearTimeout(visibleTimer);pointers.clear();});
defineExpose({fitAll,focusNodes,keepNodePosition});
</script>
<style scoped lang="scss">
.collection-canvas{position:relative;isolation:isolate;flex:1;min-height:440px;min-width:0;overflow:hidden;border:1px solid var(--ui-border);border-radius:10px;background-color:var(--graph-bg);background-image:linear-gradient(var(--graph-grid) 1px,transparent 1px),linear-gradient(90deg,var(--graph-grid) 1px,transparent 1px);outline-offset:-3px;touch-action:none;cursor:grab}
.collection-canvas.panning{cursor:grabbing}.collection-canvas.moving{cursor:grabbing}
.graph-world{position:absolute;top:0;left:0;width:1px;height:1px;transform-origin:0 0;will-change:transform}
.graph-world.animating{transition:transform .24s cubic-bezier(.22,.8,.25,1)}
.graph-edges{position:absolute;top:0;left:0;width:1px;height:1px;overflow:visible;pointer-events:none}
.graph-edges path{fill:none;stroke:var(--graph-edge);stroke-width:2;vector-effect:non-scaling-stroke}
.graph-edges circle{fill:var(--graph-bg);stroke:var(--graph-edge);stroke-width:1.5}
.graph-edges .highlighted{stroke:var(--ui-accent)}
.canvas-controls{position:absolute;bottom:16px;left:16px;display:flex;align-items:center;gap:8px;cursor:default}
.canvas-controls button{width:31px;height:31px;padding:0;display:inline-flex;align-items:center;justify-content:center;border:1px solid var(--ui-border);border-radius:6px;font:500 12px var(--cl-ui-font);cursor:pointer;--cl-action-bg:var(--ui-panel);--cl-action-ink:var(--ui-secondary)}
.canvas-controls button:hover{--cl-action-bg:var(--ui-hover);--cl-action-ink:var(--ui-text)}
.canvas-controls button:disabled{opacity:.4;cursor:not-allowed}.canvas-controls .zoom-value{width:50px;white-space:nowrap;font-variant-numeric:tabular-nums}
.zoom-controls{display:flex;background:var(--ui-panel);border:1px solid var(--ui-border);border-radius:6px}.zoom-controls button{border:0;background:transparent;--cl-action-bg:transparent}
.graph-minimap{position:absolute;right:14px;bottom:14px;width:180px;height:90px;padding:8px;box-sizing:content-box;overflow:hidden;background:var(--graph-bg);border:1px solid var(--ui-border);border-radius:8px;cursor:crosshair;touch-action:none}
.graph-minimap rect{fill:var(--graph-mini-node);stroke:none}.graph-minimap rect.selected{fill:var(--ui-accent)}.graph-minimap .mini-edge{fill:none;stroke:var(--graph-edge);stroke-width:8}.graph-minimap .mini-viewport{fill:var(--graph-mini-view);stroke:var(--ui-accent);stroke-width:1.2;vector-effect:non-scaling-stroke;pointer-events:none}
.graph-empty{position:absolute;inset:0;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:16px;background:var(--graph-bg);color:var(--ui-muted);font-size:13px;cursor:default}.graph-empty strong{font-weight:500}.graph-empty a{display:flex;align-items:center;gap:5px;color:var(--ui-accent);font-size:12px}
.graph-sr-status{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}
@media(max-width:600px){.graph-minimap{width:96px;height:64px;bottom:12px;right:12px;padding:4px}.canvas-controls{bottom:12px;left:10px;gap:5px}.collection-canvas{min-height:440px}}
@media(prefers-reduced-motion:reduce){.graph-world.animating{transition:none}}
</style>
<style>
.collection-help{font-size:12px;line-height:1.8;margin:4px 0 10px;color:var(--ui-secondary)}
</style>
