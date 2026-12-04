import {useRouter} from 'vue-router';
import {useStore} from 'vuex';
import {computed, h} from 'vue';
import TaskStatus from '@/components/task/TaskStatus.vue';
import {TABLE_COLUMN_NAME_ACTIONS} from '@/constants/table';
import useList from '@/layouts/content/list/list';
import NavLink from '@/components/nav/NavLink.vue';
import Time from '@/components/time/Time.vue';
import SpiderStat from '@/components/spider/SpiderStat.vue';
import StorageScanButton from '@/components/spider/StorageScanButton.vue';
import SpiderCollaboratorsButton from '@/components/spider/SpiderCollaboratorsButton.vue';import {canManageSpider} from '@/utils/ownership';
import {onListFilterChangeByKey, setupListComponent} from '@/utils/list';
import useProject from '@/components/project/project';
import {translate} from '@/utils/i18n';
import {platformCount} from '@/utils/runResults';
import {sendEvent} from '@/admin/umeng';
import {
  ACTION_ADD,
  ACTION_DELETE,
  ACTION_FILTER,
  ACTION_FILTER_SEARCH, ACTION_FILTER_SELECT,
  ACTION_RUN,
  ACTION_UPLOAD,
  ACTION_VIEW, ACTION_VIEW_DATA, FILTER_OP_CONTAINS, FILTER_OP_EQUAL
} from '@/constants';

const useSpiderList = () => {
  // i18n
  const t = translate;

  // router
  const router = useRouter();

  // store
  const ns = 'spider';
  const store = useStore<RootStoreState>();
  const {commit} = store;  const canManage = (row: Spider) => canManageSpider(store, row);  const managementScope = computed(() => store.state.spider.managementScope || 'all');  const changeManagementScope = async (value: string) => {    commit('spider/setManagementScope', value === 'managed' || value === 'unmanaged' ? value : undefined);    if (store.state.spider.tablePagination.page !== 1) {      commit('spider/setTablePagination', {...store.state.spider.tablePagination, page: 1});    }    await store.dispatch('spider/getList');  };

  // use list
  const {
    actionFunctions,
  } = useList<Task>(ns, store);

  // action functions
  const {
    deleteByIdConfirm,
  } = actionFunctions;

  const {
    allListSelectOptions: allProjectListSelectOptions,
  } = useProject(store);
  // const allProjectList = computed<Project[]>(() => store.state.project.allList);

  // all project dict
  const allProjectDict = computed<Map<string, Project>>(() => store.getters['project/allDict']);

  // nav actions
  const navActions = computed<ListActionGroup[]>(() => [
    {
      action: ACTION_ADD,
      name: 'common',
      children: [
        {
          action: ACTION_ADD,
          id: 'add-btn',
          className: 'add-btn',
          buttonType: 'label',
          label: t('views.spiders.navActions.new.label'),
          tooltip: t('views.spiders.navActions.new.tooltip'),
          icon: ['fa', 'plus'],
          type: 'success',
          onClick: () => {
            commit(`${ns}/showDialog`, 'create');

            sendEvent('click_spider_list_new');
          },
        }
      ]
    },
    {
      action: ACTION_FILTER,
      name: 'filter',
      children: [
        {
          action: ACTION_FILTER_SEARCH,
          id: 'filter-search',
          className: 'search',
          placeholder: t('views.spiders.navActions.filter.search.placeholder'),
          onChange: onListFilterChangeByKey(store, ns, 'name', FILTER_OP_CONTAINS),
        },
        {
          action: ACTION_FILTER_SELECT,
          id: 'filter-select-project',
          className: 'filter-select-project',
          label: t('views.spiders.navActionsExtra.filter.select.project.label'),
          optionsRemote: {
            colName: 'projects',
          },
          onChange: onListFilterChangeByKey(store, ns, 'project_id', FILTER_OP_EQUAL),
        },
      ]
    }
  ]);

  // table columns
  const tableColumns = computed<TableColumns<Spider>>(() => [
    {
      key: 'name',
      className: 'name',
      label: t('modernUi.spiderName'),
      icon: ['fa', 'font'],
      // Let Element Plus distribute the remaining space to the name column.
      minWidth: '240',

      align: 'left',
      value: (row: Spider) => h('div', {class:'modern-spider-name'}, [
        h('div', {class:'modern-spider-title'}, [
          h('span', {            class:['spider-manage-dot', {'is-manageable':canManage(row)}],            role:'img',            'aria-label':t(canManage(row) ? 'modernUi.spiderManaged' : 'modernUi.spiderUnmanaged'),            title:t(canManage(row) ? 'modernUi.spiderManaged' : 'modernUi.spiderUnmanaged'),          }),          canManage(row) ? h(NavLink, {path:`/spiders/${row._id}`, label:row.name, title:row.name})            : h('span', {class:'spider-catalog-name', title:row.name}, row.name),
          canManage(row) ? h(StorageScanButton, {spider:row, onUpdated:(fields:any)=>Object.assign(row,fields)}) : null,
          h(SpiderCollaboratorsButton, {spider:row, onUpdated:(fields:any)=>Object.assign(row,fields)}),
        ]),
        row.description ? h('p', {class:'modern-spider-description', title:row.description}, row.description) : null,
      ]),
      hasSort: true,
      hasFilter: true,
      allowFilterSearch: true,
    },
    {
      key: 'cmd',
      className: 'cmd',
      label: t('modernUi.spiderEntry'),
      icon: ['fa', 'terminal'],
      minWidth: '180',
      align: 'left',
      value: (row: Spider) => h('code', {class:'spider-entry-command', title:row.cmd || ''}, row.cmd || '—'),
    },
    // {
    //   key: 'spider_type',
    //   label: 'Spider Type',
    //   icon: ['fa', 'list'],
    //   width: '120',
    //   filterItems: [
    //     {label: 'Customized', value: 'customized'},
    //     {label: 'Configurable', value: 'configurable'},
    //   ],
    //   value: (row: Spider) => {
    //     return h(SpiderType, {type: row.spider_type});
    //   },
    //   hasFilter: true,
    // },
    {
      key: 'project_id',
      className: 'project_id',
      label: t('views.spiders.table.columns.project'),
      icon: ['fa', 'project-diagram'],
      width: '96',
      value: (row: Spider) => {
        if (!row.project_id) return;
        const p = allProjectDict.value.get(row.project_id);
        return h(NavLink, {
          label: p?.name,
          path: `/projects/${row.project_id}`,
        });
      },
      hasFilter: true,
      allowFilterSearch: true,
      allowFilterItems: true,
      filterItems: allProjectListSelectOptions.value,
    },
    // {
    //   key: 'is_long_task',
    //   label: 'Is Long Task',
    //   width: '80',
    // },
    // {
    //   key: 'latest_tasks',
    //   label: 'Latest Tasks',
    //   icon: ['fa', 'project-diagram'],
    //   width: '180',
    //   defaultHidden: true,
    // },
    {
      key: 'last_status',
      className: 'last_status',
      label: t('views.spiders.table.columns.lastStatus'),
      icon: ['fa', 'heartbeat'],
      width: '104',
      value: (row: Spider) => {
        const status = row.stat?.last_task?.status;
        if (!status) return h('span', {class:'modern-muted'}, t('modernUi.notRun'));
        return h(TaskStatus, {status} as TaskStatusProps);
      }
    },
    {
      key: 'last_run_ts',
      className: 'last_run_ts',
      label: t('views.spiders.table.columns.lastRunAt'),
      icon: ['fa', 'clock'],
      width: '124',
      value: (row: Spider) => {
        const time = row.stat?.last_task?.stat?.start_ts;
        return h('div', {class:'modern-last-run'}, [
          time ? h(Time, {time} as TimeProps) : h('span', t('modernUi.notRun')),
          canManage(row) ? h(NavLink, {class:'modern-run-count', path:`/spiders/${row._id}/tasks`, label:t('modernUi.runCount', {count:row.stat?.tasks || 0})})            : h('span', {class:'modern-run-count'}, t('modernUi.runCount', {count:row.stat?.tasks || 0})),
        ]);
      },
    },
    {
      key: 'results',
      label: t('modernUi.resultCount'),
      width: '88',
      align: 'right',
      value: (row: Spider) => canManage(row)        ? h(NavLink, {class:'modern-result-count', path:`/spiders/${row._id}/data`, label:platformCount(row.stat?.results), title:t('modernUi.platformCountHint')})        : h('span', {class:'modern-result-count'}, platformCount(row.stat?.results)),
    },
    {
      key: 'stats',
      defaultHidden: true,
      className: 'status',
      label: t('views.spiders.table.columns.stats'),
      icon: ['fa', 'chart-pie'],
      width: '240',
      value: (row: Spider) => {
        const stat = row.stat;
        if (!stat || !stat.tasks) return;        if (!canManage(row)) return h('span', {class:'modern-muted'}, t('modernUi.runCount', {count:stat.tasks}));
        return h(SpiderStat, {
          stat,
          onTasksClick: () => router.push(`/spiders/${row._id}/tasks`),
          onResultsClick: () => router.push(`/spiders/${row._id}/data`),
          onDurationClick: () => router.push(`/spiders/${row._id}/tasks`),
        } as SpiderStatProps);
      }
    },
    {
      key: 'create_ts',
      className: 'create_ts',
      label: t('views.spiders.table.columns.createTs'),
      icon: ['far', 'calendar-plus'],
      width: '160',
      defaultHidden: true,
    },
    {
      key: 'update_ts',
      className: 'update_ts',
      label: t('views.spiders.table.columns.updateTs'),
      icon: ['far', 'calendar-check'],
      width: '160',
      defaultHidden: true,
    },
    // {
    //   key: 'create_username',
    //   label: 'Created By',
    //   icon: ['fa', 'user'],
    //   width: '88',
    //   hasFilter: true,
    //   defaultHidden: true,
    // },
    {
      key: 'description',
      defaultHidden: true,
      className: 'description',
      label: t('views.spiders.table.columns.description'),
      icon: ['fa', 'comment-alt'],
      width: '260',
    },
    {
      key: TABLE_COLUMN_NAME_ACTIONS,
      className: TABLE_COLUMN_NAME_ACTIONS,
      label: t('components.table.columns.actions'),
      icon: ['fa', 'tools'],
      width: '204',
      fixed: 'right',
      buttons: (row: Spider) => canManage(row) ? [
        {
          type: 'success',
          size: 'small',
          icon: ['fa', 'play'],
          tooltip: t('common.actions.run'),
          onClick: (row) => {
            store.commit(`${ns}/setForm`, row);
            store.commit(`${ns}/showDialog`, 'run');

            sendEvent('click_spider_list_actions_run');
          },
          className: 'run-btn',
          action: ACTION_RUN,
        },
        {
          type: 'primary',
          size: 'small',
          icon: ['fa', 'search'],
          tooltip: t('common.actions.view'),
          onClick: (row) => {
            router.push(`/spiders/${row._id}`);

            sendEvent('click_spider_list_actions_view');
          },
          className: 'view-btn',
          action: ACTION_VIEW,
        },
        {
          type: 'info',
          size: 'small',
          icon: ['fa', 'upload'],
          tooltip: t('common.actions.uploadFiles'),
          onClick: (row) => {
            store.commit(`${ns}/setForm`, row);
            store.commit(`${ns}/showDialog`, 'uploadFiles');

            sendEvent('click_spider_list_actions_upload_files');
          },
          className: 'upload-files-btn',
          action: ACTION_UPLOAD,
        },
        {
          type: 'success',
          size: 'small',
          icon: ['fa', 'database'],
          tooltip: t('common.actions.viewData'),
          onClick: (row) => {
            router.push(`/spiders/${row._id}/data`);

            sendEvent('click_spider_list_actions_view_data');
          },
          className: 'view-data-btn',
          action: ACTION_VIEW_DATA,
        },
        // {
        //   type: 'info',
        //   size: 'small',
        //   icon: ['fa', 'clone'],
        //   tooltip: t('common.actions.clone'),
        //   onClick: (row) => {
        //     console.log('clone', row);
        //   }
        // },
        {
          type: 'danger',
          size: 'small',
          icon: ['fa', 'trash-alt'],
          tooltip: t('common.actions.delete'),
          onClick: deleteByIdConfirm,
          className: 'delete-btn',
          action: ACTION_DELETE,
        },
      ] : [],
      disableTransfer: true,
    },
  ]);

  // table actions prefix
  const tableActionsPrefix = computed<ListActionButton[]>(() => {
    return [
      // {
      //   buttonType: 'fa-icon',
      //   tooltip: 'Run',
      //   size: 'small',
      //   icon: ['fa', 'play'],
      //   type: 'success',
      //   disabled: (table: typeof Table) => {
      //     return !table?.internalSelection?.length;
      //   },
      // }
    ];
  });

  // const onClickCreate = () => {
  //   commit(`${ns}/showDialog`, 'create');
  // };
  //
  // const onClickEdit = () => {
  //   commit(`${ns}/showDialog`, 'edit');
  // };
  //
  // const onClickClone = () => {
  //   commit(`${ns}/showDialog`, 'clone');
  // };

  // const onClickRun = () => {
  //   commit(`${ns}/showDialog`, 'run');
  // };

  // options
  const opts = {
    navActions,
    tableColumns,
  } as UseListOptions<Spider>;

  // init
  // The catalog does not need protected global result collections.  setupListComponent(ns, store, ['node', 'project']);

  return {
    ...useList<Spider>(ns, store, opts),    canManage, managementScope, changeManagementScope,
    tableActionsPrefix,
  };
};

export default useSpiderList;
