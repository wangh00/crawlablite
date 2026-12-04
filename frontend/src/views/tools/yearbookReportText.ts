import type {YearbookFileStatus} from './yearbookText';

export interface YearbookReportText {
  title:string;
  filters:string;
  partial:string;
  noOutput:string;
  status:Record<'all'|YearbookFileStatus,string>;
  noExport:string;
  exported:string;
  unnamed:string;
  location:string;
  nextStep:string;
  truncated:string;
  empty:string;
  previous:string;
  next:string;
  hints:Record<string,string>;
  fallback:string;
}

export const yearbookReportZh:YearbookReportText={
  title:'文件处理明细',filters:'按处理状态筛选',
  partial:'处理结束，部分文件未导出',noOutput:'未生成可导出的文件',
  status:{all:'全部',success:'成功',review:'待复核',failed:'失败'},
  noExport:'待复核和失败的文件不会生成 XLSX。',exported:'已导出，可在下方预览。',
  unnamed:'本次输入',location:'原表位置',nextStep:'下一步',
  truncated:'网页仅展示部分明细，完整记录请下载处理清单。',
  empty:'此状态下没有可显示的文件。',previous:'上一页',next:'下一页',
  hints:{
    unspecified_unit:'核实实际计量单位，在原表补充明确单位后重新导入，不要直接把 (unit) 改成“个”。',
    unit_review:'对照原表核对全表单位、列单位和数量级；确认后修正原表再导入。',
    layout_review:'核对最后一行表头和首条数据。必要时补齐行标签，保留真实的空值。',
    hierarchy_review:'核对父级汇总行和下级记录的标签、缩进是否一致，再导入。',
    continuation_review:'核对续表的表头、单位和用于对齐的行标签，再导入。',
    structure_review:'核对数据区域、行标签和表头；不要靠删行绕过校验。',
    source_excel_error:'在 Excel 中修正原表错误值，重算保存后重新导入。',
    formula_cache:'在 Excel 中打开文件，重算公式并保存后重新导入。',
    encrypted_workbook:'用正确的密码在 Excel 打开，另存为未加密的 XLSX 后导入。',
    archive_format:'在本地解压后，直接导入其中的 Excel 或重新打包为 ZIP。',
    unsafe_path:'移除特殊路径或链接，仅用正常的相对路径和普通文件重新打包。',
    limit_exceeded:'按提示拆分大文件或缩小本批文件数量，再重新导入。',
    no_workbooks:'选择真实的 XLS/XLSX，或包含这些文件的受支持压缩包。',
  },
  fallback:'确认原文件可以在 Excel 正常打开；按上方原因修正后，重新选择该文件导入。',
};

export const yearbookReportEn:YearbookReportText={
  title:'File results',filters:'Filter files by status',
  partial:'Processing ended with some files not exported',noOutput:'No files exported',
  status:{all:'All',success:'Succeeded',review:'Needs review',failed:'Failed'},
  noExport:'Files that need review or failed are not exported to XLSX.',exported:'Exported. See the preview below.',
  unnamed:'This upload',location:'Source location',nextStep:'Next step',
  truncated:'Only part of the list is shown. Download the processing report for all entries.',
  empty:'No files to show for this status.',previous:'Previous page',next:'Next page',
  hints:{
    unspecified_unit:'Verify the measurement unit and add it to the source sheet before reimporting. Do not assume what (unit) means.',
    unit_review:'Check the workbook and column units and their scales. Correct the source sheet before reimporting.',
    layout_review:'Check the last header row and the first data row. Fill in missing row labels without changing real blank values.',
    hierarchy_review:'Check the labels and indentation of summary and child rows before reimporting.',
    continuation_review:'Check headers, units, and the row labels used to match continuation tables before reimporting.',
    structure_review:'Check the data range, row labels, and headers. Do not delete rows to bypass validation.',
    source_excel_error:'Correct the source errors in Excel, recalculate, and save before reimporting.',
    formula_cache:'Open the file in Excel, recalculate formulas, and save before reimporting.',
    encrypted_workbook:'Open in Excel with the correct password and save an unencrypted XLSX copy.',
    archive_format:'Extract it locally and import the Excel files directly, or repackage them as a ZIP.',
    unsafe_path:'Repackage with regular files and safe relative paths only, without links.',
    limit_exceeded:'Split a large workbook or reduce the number of files in the batch as indicated above.',
    no_workbooks:'Select genuine XLS/XLSX files or a supported archive that contains them.',
  },
  fallback:'Confirm that the source opens in Excel. Address the issue above, then reimport the affected file.',
};
