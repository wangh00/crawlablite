export function canChangeSpiderMembers(store:any,row:any):boolean {
 const me=store.getters['user/me'];
 return !!me?._id && (me.role==='admin' || (!!row?.created_by && row.created_by===me._id));
}
export function canManageSpider(store:any,row:any):boolean {
 const me=store.getters['user/me'];
 if(me?.role==='admin')return true;
 if(!me?._id||!row)return false;
 if(typeof row.can_manage==='boolean')return row.can_manage;
 return (!!row.created_by && row.created_by===me._id) || (Array.isArray(row.collaborator_ids) && row.collaborator_ids.includes(me._id));
}
export function canManageResource(store:any,row:any,kind:string):boolean{
 const me=store.getters['user/me'];
 if(me?.role==='admin')return true;
 if(!me?._id||!row)return false;
 if(typeof row.can_manage==='boolean')return row.can_manage;
 if(row.spider_id || kind==='task'||kind==='tasks'||kind==='schedule'||kind==='schedules'){
  const spider=row.spider || store.state.spider?.allList?.find((s:any)=>s._id===row.spider_id);
  return canManageSpider(store,spider);
 }
 if(kind==='spider'||kind==='spiders')return canManageSpider(store,row);
 return !!row.created_by && row.created_by===me._id;
}
export const isMutatingAction=(action:string)=>['edit','delete','run','restart','cancel','upload','uploadFiles','enable','disable'].includes(action);
