import {h, reactive} from 'vue';
import {ElMessage, ElMessageBox} from 'element-plus';
import useRequest from '@/services/request';
import SpiderDeleteConfirmation from '@/components/spider/SpiderDeleteConfirmation.vue';

export async function deleteSpiderWithConfirmation(row: BaseModel): Promise<boolean> {
 const id=String(row._id||''); if(!id)return false;
 const {get,del}=useRequest(); let policy:any;
 try{policy=(await get('/spiders/'+id+'/delete-policy')).data;}catch{return false;}
 if(!policy?.can_delete){ElMessage.warning(policy?.reason||'请先停止正在运行的任务');return false;}
 const draft=reactive({deleteResultTable:false,confirmTable:''});
 try{
  await ElMessageBox({title:'删除爬虫',message:h(SpiderDeleteConfirmation,{name:String(row.name||id),policy,draft}),showCancelButton:true,closeOnClickModal:false,confirmButtonText:'确认删除',cancelButtonText:'取消',confirmButtonClass:'el-button--danger delete-confirm-btn',beforeClose:(action,instance,done)=>{
   if(action==='confirm'&&draft.deleteResultTable&&(!policy.result_table?.can_drop||draft.confirmTable!==policy.result_table.name)){ElMessage.warning('请输入准确的结果表名，或取消勾选删除数据表');return;}
   done();
  }});
 }catch{return false;}
 // One server operation: validate both decisions before any deletion; do not DROP with a separate request.
 const payload=draft.deleteResultTable?{delete_result_table:true,confirm_table:draft.confirmTable,result_data_source_id:policy.result_table.data_source_id}:{delete_result_table:false};
 try{
  const r=await del('/spiders/'+id,payload);
  ElMessage.success(r.data?.result_table_deleted?'爬虫及当前结果表已删除':'爬虫已删除，采集结果已保留');
  if(r.data?.warnings?.length)ElMessage.warning(r.data.warnings.join('；'));
  return true;
 }catch(e:any){ElMessage.warning(e?.response?.data?.error||'删除失败，请刷新并检查运行状态、权限或数据源后重试');return false;}
}
