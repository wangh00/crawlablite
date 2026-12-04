import useList from '@/layouts/content/list/list';
import {useStore} from 'vuex';
import {computed, ref} from 'vue';
import {useI18n} from 'vue-i18n';
import {TABLE_COLUMN_NAME_ACTIONS} from '@/constants/table';
import {ElMessage, ElMessageBox} from 'element-plus';
import {ACTION_ADD, ACTION_DELETE, ACTION_FILTER, ACTION_FILTER_SEARCH, FILTER_OP_CONTAINS} from '@/constants';
import {onListFilterChangeByKey} from '@/utils/list';
import useRequest from '@/services/request';
import {tokenZh,tokenEn,accessStatus} from '@/utils/tokenText';

const useTokenList = () => {
  const ns='token';const store=useStore<RootStoreState>();const {locale}=useI18n();
  const text=computed(()=>locale.value==='en'?tokenEn:tokenZh);
  const createOpen=ref(false);const helpOpen=ref(false);const revoking=ref(''),deleting=ref('');
  const busy=computed(()=>!!revoking.value||!!deleting.value);
  const isAdmin=computed(()=>store.getters['user/me']?.role==='admin');const {post,del}=useRequest();
  const navActions=computed<ListActionGroup[]>(()=>[
    {name:'common',children:[{action:ACTION_ADD,id:'add-btn',className:'add-btn',buttonType:'label',label:text.value.create,tooltip:text.value.create,icon:['fa','plus'],type:'success',onClick:()=>{createOpen.value=true}}]},
    {action:ACTION_FILTER,name:'filter',children:[{action:ACTION_FILTER_SEARCH,id:'filter-search',placeholder:text.value.search,onChange:onListFilterChangeByKey(store,ns,'name',FILTER_OP_CONTAINS)}]}
  ]);
  const stamp=(value?:string)=>value?new Date(value).toLocaleString(locale.value==='en'?'en-GB':'zh-CN',{hour12:false}):text.value.neverUsed;
  const refresh=()=>store.dispatch('token/getList');
  const revoke=async(row:Token)=>{
    if(busy.value)return;
    revoking.value=row._id||'pending';
    try{
      const message=text.value.revokeMessage+(row.kind==='legacy'?' '+text.value.legacyRevoke:'');
      try{await ElMessageBox.confirm(message,text.value.revokeTitle,{type:'warning',confirmButtonText:text.value.revoke,cancelButtonText:text.value.cancel});}catch{return}
      await post(`/tokens/${row._id}/revoke`,{});ElMessage.success(text.value.revokedOK);await refresh();
    }catch{ElMessage.warning(text.value.revokeError)}finally{revoking.value=''}
  };
  const deleteToken=async(row:Token)=>{
    if(busy.value||!row._id)return;
    deleting.value=row._id;
    try{
      const message=text.value.deleteMessage+(row.kind==='legacy'?' '+text.value.legacyDelete:'');
      try{await ElMessageBox.confirm(message,text.value.deleteTitle,{type:'warning',confirmButtonText:text.value.deleteToken,cancelButtonText:text.value.cancel});}catch{return}
      await del(`/tokens/${row._id}`);ElMessage.success(text.value.deletedOK);
      try{await refresh()}catch{ElMessage.warning(text.value.deleteRefreshError)}
    }catch{ElMessage.warning(text.value.deleteError)}finally{deleting.value=''}
  };
  const tableColumns=computed<TableColumns<Token>>(()=>[
    {key:'name',label:text.value.name,minWidth:160,hasFilter:true,allowFilterSearch:true},
    {key:'prefix',label:text.value.prefix,minWidth:190,value:(row:Token)=>row.prefix||'—'},
    {key:'scope',label:text.value.scope,minWidth:135,value:(row:Token)=>row.kind==='legacy'?text.value.legacyScope:((text.value as any)[row.scope||'full']||row.scope)},
    {key:'spider_ids',label:text.value.range,minWidth:160,value:(row:Token)=>row.spider_ids?.length?row.spider_ids.length+' '+text.value.selectedShort:text.value.all},
    {key:'status',label:text.value.status,width:105,value:(row:Token)=>(text.value as any)[accessStatus(row)]},
    {key:'expires_at',label:text.value.expires,minWidth:175,value:(row:Token)=>stamp(row.expires_at)},
    {key:'last_used_at',label:text.value.used,minWidth:175,value:(row:Token)=>stamp(row.last_used_at)},
    {key:TABLE_COLUMN_NAME_ACTIONS,label:text.value.actions,width:118,fixed:'right',disableTransfer:true,
      buttons:(row:Token)=>[
        ...(accessStatus(row)==='revoked'||accessStatus(row)==='expired'?[]:[{type:'warning',size:'small',icon:['fa','ban'],tooltip:text.value.revoke,disabled:()=>busy.value,onClick:()=>revoke(row),action:ACTION_DELETE}]),
        {type:'danger',size:'small',icon:['fa','trash'],tooltip:text.value.deleteToken,disabled:()=>busy.value,onClick:()=>deleteToken(row),action:ACTION_DELETE}
      ]}
  ]);
  return {...useList<Token>(ns,store,{navActions,tableColumns} as UseListOptions<Token>),text,createOpen,helpOpen,isAdmin,refresh,revoke,revoking,deleteToken,deleting};
};
export default useTokenList;
