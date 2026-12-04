interface ResultListProps {
  id: string;
  scope?: 'collection' | 'spider' | 'task';
  dataSourceId?: string;
  noActions?: boolean;
  embedded?: boolean;
  visibleButtons?: BuiltInTableActionButtonName[];
  filter?: FilterConditionData[] | (() => FilterConditionData[]);
  displayAllFields: boolean;
}
