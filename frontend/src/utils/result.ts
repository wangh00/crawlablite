export const getFieldsFromData = (data: TableData<Result>) => {
  if (data.length === 0) {
    return [];
  }
  const keys = new Set<string>();
  data.forEach(item => {
    if (typeof item !== 'object') return;
    Object.keys(item).forEach(key => {
      keys.add(key);
    });
  });
  return Array.from(keys).map(key => {
    return {key};
  });
};

// Metadata-only actions must not update an undefined or stale collection form.
// The lightweight name-based result sink does not require a metadata document.
export const hasBoundResultMetadata = (metadata: DataCollection | undefined, spider: Spider | undefined): boolean => {
  const id = metadata?._id;
  if (spider?.data_source_id && spider.data_source_id !== '000000000000000000000000') return false;
  return typeof id === 'string' && /^[0-9a-fA-F]{24}$/.test(id) && !/^0{24}$/.test(id)
    && id === spider?.col_id && metadata?.name === spider?.col_name;
};
