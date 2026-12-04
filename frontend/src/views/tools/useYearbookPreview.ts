import {computed,onBeforeUnmount,ref,watch,type Ref} from 'vue';
import {useStore} from 'vuex';
import {useI18n} from 'vue-i18n';
import axios from 'axios';
import useRequest from '@/services/request';
import {yearbookZh,yearbookEn} from './yearbookText';

export interface PreviewFile {id:number;name:string;size:number}
export interface PreviewSheet {id:number;name:string;rows:number;columns:number}
export interface PreviewData {
  file:PreviewFile;sheets:PreviewSheet[];sheet:number;page:number;page_size:number;
  column_page:number;column_page_size:number;total_rows:number;total_columns:number;truncated:boolean;
  columns:Array<{number:number;letter:string;header:string}>;rows:Array<{number:number;cells:string[]}>;
}

export default function useYearbookPreview(jobID:Ref<string>){
  const {get}=useRequest(),store=useStore(),{locale}=useI18n();
  const text=computed(()=>(String(locale.value).startsWith('zh')?yearbookZh:yearbookEn).preview);
  const owner=computed(()=>store.getters['user/me']?._id||'');
  const files=ref<PreviewFile[]>([]),sheets=ref<PreviewSheet[]>([]),data=ref<PreviewData>();
  const selectedFile=ref<number>(),selectedSheet=ref(0),page=ref(1),columnPage=ref(1),search=ref('');
  const listing=ref(false),loading=ref(false),error=ref('');
  const filteredFiles=computed(()=>files.value.filter(f=>f.name.toLocaleLowerCase().includes(search.value.trim().toLocaleLowerCase())));
  const currentFile=computed(()=>files.value.find(f=>f.id===selectedFile.value));
  const currentSheet=computed(()=>sheets.value.find(s=>s.id===selectedSheet.value));
  let alive=true,epoch=0,sequence=0,cancelList:(()=>void)|undefined,cancelData:(()=>void)|undefined;
  const cancel=()=>{cancelList?.();cancelData?.();cancelList=cancelData=undefined;};
  const failure=(e:any)=>e?.response?.status===404?text.value.expired:typeof e?.response?.data?.error==='string'?e.response.data.error.slice(0,600):text.value.error;
  async function initialize(){
    const e=++epoch;sequence++;cancel();files.value=[];sheets.value=[];data.value=undefined;selectedFile.value=undefined;
    selectedSheet.value=0;page.value=1;columnPage.value=1;search.value='';error.value='';loading.value=false;listing.value=false;
    if(!owner.value||!jobID.value)return;
    const source=axios.CancelToken.source();cancelList=()=>source.cancel();listing.value=true;
    try{
      const result=await get<{files?:PreviewFile[]}>('/tools/yearbook/jobs/'+jobID.value+'/preview',undefined,{timeout:15000,cancelToken:source.token});
      if(!alive||e!==epoch)return;files.value=result.data.files||[];
      if(files.value.length)await selectFile(files.value[0].id,true);
    }catch(err){if(alive&&e===epoch&&!axios.isCancel(err))error.value=failure(err);}
    finally{if(alive&&e===epoch)listing.value=false;}
  }
  async function load(){
    if(selectedFile.value===undefined||!owner.value)return;
    const e=epoch,n=++sequence;cancelData?.();const source=axios.CancelToken.source();cancelData=()=>source.cancel();
    loading.value=true;error.value='';data.value=undefined;
    try{
      const result=await get<PreviewData>('/tools/yearbook/jobs/'+jobID.value+'/preview',
        {file:selectedFile.value,sheet:selectedSheet.value,page:page.value,page_size:50,column_page:columnPage.value},
        {timeout:20000,cancelToken:source.token});
      if(!alive||e!==epoch||n!==sequence)return;
      data.value=result.data;sheets.value=result.data.sheets;
    }catch(err){if(alive&&e===epoch&&n===sequence&&!axios.isCancel(err))error.value=failure(err);}
    finally{if(alive&&e===epoch&&n===sequence)loading.value=false;}
  }
  async function selectFile(id:number,force=false){
    if(!force&&id===selectedFile.value)return;
    if(!files.value.some(f=>f.id===id))return;
    selectedFile.value=id;selectedSheet.value=0;page.value=1;columnPage.value=1;sheets.value=[];await load();
  }
  async function selectSheet(id:number){
    if(id===selectedSheet.value||!sheets.value.some(s=>s.id===id))return;
    selectedSheet.value=id;page.value=1;columnPage.value=1;await load();
  }
  async function selectPage(value:number){
    const max=Math.max(1,Math.ceil((currentSheet.value?.rows||0)/50));
    if(!Number.isInteger(value)||value<1||value>max||value===page.value)return;
    page.value=value;await load();
  }
  async function selectColumns(value:number){
    const max=Math.max(1,Math.ceil((currentSheet.value?.columns||0)/50));
    if(!Number.isInteger(value)||value<1||value>max||value===columnPage.value)return;
    columnPage.value=value;await load();
  }
  const retry=()=>files.value.length?load():initialize();
  watch([jobID,owner],initialize,{immediate:true,flush:'sync'});
  onBeforeUnmount(()=>{alive=false;epoch++;sequence++;cancel();});
  const basename=(name:string)=>name.split('/').pop()||name;
  const directory=(name:string)=>name.includes('/')?name.slice(0,name.lastIndexOf('/')):'';
  return {text,files,sheets,data,selectedFile,selectedSheet,page,columnPage,search,listing,loading,error,filteredFiles,currentFile,currentSheet,
    selectFile,selectSheet,selectPage,selectColumns,retry,basename,directory};
}
