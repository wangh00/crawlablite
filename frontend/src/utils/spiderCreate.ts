import {computed, ref, watch, Ref} from 'vue';
import pinyin, {STYLE_NORMAL} from 'pinyin';
import {isZeroObjectId} from '@/utils/mongo';

export function suggestedResultName(name: string = ''): string {
  const slug=pinyin(name,{style:STYLE_NORMAL}).map(part=>part.join('_')).join('_')
    .toLowerCase().replace(/[^a-z0-9_]+/g,'_').replace(/_+/g,'_').replace(/^_+|_+$/g,'');
  return 'results_'+(slug.slice(0,55).replace(/_+$/,'') || 'crawler');
}

// The drawer computes this default when it mounts. A derived name alone is not
// a draft edit, but an explicitly selected result or custom name still is.
export function editableSpiderCreateDraft(form: Spider = {}) {
  const {col_name, col_id, ...fields} = form;
  const collection = col_id && !isZeroObjectId(col_id) ? col_id : undefined;
  return {
    ...fields,
    col_id: collection,
    col_name: col_name && (collection || col_name !== suggestedResultName(form.name)) ? col_name : undefined,
  };
}

// Draft-only naming. This is NOT a storage mode, SDK switch or create request.
export function useSpiderCreateDraft(form: Ref<any>, enabled: Ref<boolean>) {
  const collectionInput=ref('');
  const generatedName=computed(()=>suggestedResultName(form.value?.name));
  watch(form,current=>{
    if(!current){collectionInput.value='';return;}
    const existing=String(current.col_name || '');
    collectionInput.value=existing && (existing!==generatedName.value || !isZeroObjectId(current.col_id))?existing:'';
  },{immediate:true,flush:'sync'});
  watch([form,generatedName,collectionInput,enabled],()=>{
    if(!enabled.value || !form.value)return;
    form.value.col_name=collectionInput.value.trim() || generatedName.value;
    if(!collectionInput.value.trim())form.value.col_id=undefined;
  },{immediate:true,flush:'sync'});
  function onCollectionInput(value:string){if(!enabled.value || !form.value)return;collectionInput.value=value;form.value.col_id=undefined;}
  function onCollectionSelect(item:{_id:string;value:string}){if(!enabled.value || !form.value)return;collectionInput.value=item.value;form.value.col_id=item._id;}
  function useGeneratedName(){if(!enabled.value || !form.value)return;collectionInput.value='';form.value.col_id=undefined;}
  return {collectionInput,generatedName,onCollectionInput,onCollectionSelect,useGeneratedName};
}
