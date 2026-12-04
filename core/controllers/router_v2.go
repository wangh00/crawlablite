package controllers

import (
	"crawlablite.local/core/middlewares"
	models2 "crawlablite.local/core/models/models/v2"
	"github.com/gin-gonic/gin"
	"net/http"
)

type RouterGroups struct {
	AuthGroup      *gin.RouterGroup
	AnonymousGroup *gin.RouterGroup
}

func NewRouterGroups(app *gin.Engine) (groups *RouterGroups) {
	return &RouterGroups{
		AuthGroup:      app.Group("/", middlewares.AuthorizationMiddlewareV2(), PlatformMutationGuard()),
		AnonymousGroup: app.Group("/"),
	}
}

func RegisterController[T any](group *gin.RouterGroup, basePath string, ctr *BaseControllerV2[T]) {
	actionPaths := make(map[string]bool)
	for _, action := range ctr.actions {
		group.Handle(action.Method, basePath+action.Path, action.HandlerFunc)
		path := basePath + action.Path
		key := action.Method + " - " + path
		actionPaths[key] = true
	}
	registerBuiltinHandler(group, http.MethodGet, basePath+"", ctr.GetList, actionPaths)
	registerBuiltinHandler(group, http.MethodGet, basePath+"/:id", ctr.GetById, actionPaths)
	registerBuiltinHandler(group, http.MethodPost, basePath+"", ctr.Post, actionPaths)
	registerBuiltinHandler(group, http.MethodPut, basePath+"/:id", ctr.PutById, actionPaths)
	registerBuiltinHandler(group, http.MethodPatch, basePath+"", ctr.PatchList, actionPaths)
	registerBuiltinHandler(group, http.MethodDelete, basePath+"/:id", ctr.DeleteById, actionPaths)
	registerBuiltinHandler(group, http.MethodDelete, basePath+"", ctr.DeleteList, actionPaths)
}

func RegisterActions(group *gin.RouterGroup, basePath string, actions []Action) {
	for _, action := range actions {
		group.Handle(action.Method, basePath+action.Path, action.HandlerFunc)
	}
}

func registerBuiltinHandler(group *gin.RouterGroup, method, path string, handlerFunc gin.HandlerFunc, existingActionPaths map[string]bool) {
	key := method + " - " + path
	_, ok := existingActionPaths[key]
	if ok {
		return
	}
	group.Handle(method, path, handlerFunc)
}

func InitRoutes(app *gin.Engine) (err error) {
	// routes groups
	groups := NewRouterGroups(app)
	registerMountRoutes(groups.AuthGroup)
	RegisterYearbookRoutes(groups.AuthGroup)
	registerProjectSyncRoutes(groups.AuthGroup)
	groups.AnonymousGroup.GET("/health", GetHealth)
	groups.AnonymousGroup.GET("/task-progress/:id", GetTaskProgressCapabilities)
	groups.AnonymousGroup.POST("/task-progress/:id", PostTaskProgress)
	groups.AuthGroup.GET("/tasks/:id/progress", GetTaskProgress)
	groups.AuthGroup.GET("/integrations/context", GetIntegrationContext)
	groups.AuthGroup.GET("/integrations/skill", GetSkillDownload)
	groups.AuthGroup.GET("/python-environments", GetPythonEnvironments)
	groups.AuthGroup.POST("/python-environments", PostPythonEnvironment)
	groups.AuthGroup.GET("/python-environments/:id", GetPythonEnvironment)
	groups.AuthGroup.PUT("/python-environments/:id", PutPythonEnvironment)
	groups.AuthGroup.POST("/python-environments/:id/install", PostPythonEnvironmentOperation("install"))
	groups.AuthGroup.POST("/python-environments/:id/upgrade-sdk", PostPythonEnvironmentOperation("upgrade-sdk"))
	groups.AuthGroup.POST("/python-environments/:id/inspect", PostPythonEnvironmentOperation("inspect"))
	groups.AuthGroup.POST("/python-environments/:id/delete", PostPythonEnvironmentOperation("delete"))
	groups.AuthGroup.GET("/python-environment-jobs/:job_id", GetPythonEnvironmentJob)
	groups.AuthGroup.GET("/spiders/:id/python-requirements", GetSpiderRequirements)
	groups.AuthGroup.POST("/spiders/:id/python-requirements/install", PostSpiderRequirementsInstall)
	groups.AuthGroup.GET("/spiders/:id/node-manifests", GetSpiderNodeManifests)
	groups.AuthGroup.GET("/spiders/:id/node-dependencies", GetSpiderNodeDependencies)
	groups.AuthGroup.POST("/spiders/:id/node-dependencies/install", PostSpiderNodeInstall)
	groups.AuthGroup.GET("/node-dependency-jobs/:job_id", GetNodeDependencyJob)
	for _, scope := range []struct {
		path string
		task bool
	}{{"tasks", true}, {"spiders", false}} {
		groups.AuthGroup.GET("/"+scope.path+"/:id/data-delete-policy", GetResultDeletePolicy(scope.task))
		groups.AuthGroup.DELETE("/"+scope.path+"/:id/data-items/:item_id", mutateResults(scope.task, "rows"))
		groups.AuthGroup.DELETE("/"+scope.path+"/:id/data-items", mutateResults(scope.task, "rows"))
		groups.AuthGroup.POST("/"+scope.path+"/:id/data-clear", mutateResults(scope.task, "clear"))
	}
	groups.AuthGroup.DELETE("/spiders/:id/result-table", mutateResults(false, "drop"))
	groups.AuthGroup.GET("/spiders/:id/delete-policy", GetSpiderDeletePolicy)
	groups.AuthGroup.GET("/tasks/:id/result-policy", GetTaskResultPolicy)
	groups.AuthGroup.POST("/tasks/:id/result-sync", PostTaskResultSync)
	groups.AuthGroup.GET("/tasks/:id/data-cursor", GetTaskDataCursor)
	groups.AuthGroup.GET("/tasks/:id/data-items/:item_id", GetTaskDataItem)
	groups.AuthGroup.GET("/spiders/:id/data-items/:item_id", GetSpiderDataItem)
	groups.AuthGroup.GET("/spiders/:id/collaborators", GetSpiderCollaborators)
	groups.AuthGroup.PUT("/spiders/:id/collaborators", PutSpiderCollaborators)
	groups.AuthGroup.GET("/spiders/:id/run-presets", GetSpiderRunPresets)
	groups.AuthGroup.GET("/spiders/:id/argument-hints", GetSpiderArgumentHints)
	groups.AuthGroup.PUT("/spiders/:id/run-presets", PutSpiderRunPresets)
	groups.AuthGroup.GET("/spiders/:id/data-cursor", GetSpiderDataCursor)
	groups.AuthGroup.GET("/data-sources", GetResultDataSources)
	groups.AuthGroup.POST("/data-sources", PostResultDataSource)
	groups.AuthGroup.POST("/data-sources/test", PostResultDataSourceTest)
	groups.AuthGroup.GET("/data-sources/:id", GetResultDataSource)
	groups.AuthGroup.PUT("/data-sources/:id", PutResultDataSource)
	groups.AuthGroup.DELETE("/data-sources/:id", DeleteResultDataSource)
	groups.AuthGroup.POST("/data-sources/:id/test", PostResultDataSourceTest)
	groups.AuthGroup.POST("/data-sources/:id/change-password", PostResultDataSourcePassword)
	groups.AuthGroup.GET("/spiders/:id/storage/scan", GetSpiderStorageScan)
	groups.AuthGroup.POST("/spiders/:id/storage/scan", PostSpiderStorageScan)
	groups.AuthGroup.PUT("/spiders/:id/storage/annotation", PutSpiderStorageAnnotation)

	RegisterController(groups.AuthGroup, "/data/collections", NewControllerV2[models2.DataCollectionV2]())
	RegisterController(groups.AuthGroup, "/environments", NewControllerV2[models2.EnvironmentV2]())
	RegisterController(groups.AuthGroup, "/nodes", NewControllerV2[models2.NodeV2]())
	RegisterController(groups.AuthGroup, "/projects", NewControllerV2[models2.ProjectV2]([]Action{
		{
			Method:      http.MethodGet,
			Path:        "",
			HandlerFunc: GetProjectList,
		},
	}...))
	RegisterController(groups.AuthGroup, "/schedules", NewControllerV2[models2.ScheduleV2]([]Action{
		{Method: http.MethodDelete, Path: "/:id", HandlerFunc: DeleteSchedules}, {Method: http.MethodDelete, Path: "", HandlerFunc: DeleteSchedules},
		{Method: http.MethodGet, Path: "/cron-preview", HandlerFunc: GetScheduleCronPreview},
		{Method: http.MethodGet, Path: "/:id/triggers", HandlerFunc: GetScheduleTriggers},
		{Method: http.MethodPatch, Path: "", HandlerFunc: PatchSchedules},
		{
			Method:      http.MethodPost,
			Path:        "",
			HandlerFunc: PostSchedule,
		},
		{
			Method:      http.MethodPut,
			Path:        "/:id",
			HandlerFunc: PutScheduleById,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/enable",
			HandlerFunc: PostScheduleEnable,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/disable",
			HandlerFunc: PostScheduleDisable,
		},
	}...))
	RegisterController(groups.AuthGroup, "/spiders", NewControllerV2[models2.SpiderV2]([]Action{
		{Method: http.MethodPatch, Path: "", HandlerFunc: PatchSpidersWithSinkGuard},
		{
			Method:      http.MethodGet,
			Path:        "/:id",
			HandlerFunc: GetSpiderById,
		},
		{
			Method:      http.MethodGet,
			Path:        "",
			HandlerFunc: GetSpiderList,
		},
		{
			Method:      http.MethodPost,
			Path:        "",
			HandlerFunc: PostSpider,
		},
		{
			Method:      http.MethodPut,
			Path:        "/:id",
			HandlerFunc: PutSpiderById,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/:id",
			HandlerFunc: DeleteSpiderById,
		},
		{
			Method:      http.MethodDelete,
			Path:        "",
			HandlerFunc: DeleteSpiderList,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:id/files/list",
			HandlerFunc: GetSpiderListDir,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:id/files/clear-policy",
			HandlerFunc: GetSpiderFilesClearPolicy,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/files/clear",
			HandlerFunc: PostSpiderFilesClear,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:id/files/get",
			HandlerFunc: GetSpiderFile,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:id/files/info",
			HandlerFunc: GetSpiderFileInfo,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/files/save",
			HandlerFunc: PostSpiderSaveFile,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/files/save/batch",
			HandlerFunc: PostSpiderSaveFiles,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/files/save/dir",
			HandlerFunc: PostSpiderSaveDir,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/files/rename",
			HandlerFunc: PostSpiderRenameFile,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/:id/files",
			HandlerFunc: DeleteSpiderFile,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/files/copy",
			HandlerFunc: PostSpiderCopyFile,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/files/export",
			HandlerFunc: PostSpiderExport,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/run",
			HandlerFunc: PostSpiderRun,
		},

		{
			Method:      http.MethodGet,
			Path:        "/:id/data-source",
			HandlerFunc: GetSpiderDataSource,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/data-source/:ds_id",
			HandlerFunc: PostSpiderDataSource,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:id/data",
			HandlerFunc: GetSpiderData,
		},
	}...))
	RegisterController(groups.AuthGroup, "/tasks", NewControllerV2[models2.TaskV2]([]Action{
		{Method: http.MethodPut, Path: "/:id", HandlerFunc: PutTaskEditable},
		{
			Method:      http.MethodGet,
			Path:        "/:id",
			HandlerFunc: GetTaskById,
		},
		{
			Method:      http.MethodGet,
			Path:        "",
			HandlerFunc: GetTaskList,
		},
		{
			Method:      http.MethodDelete,
			Path:        "/:id",
			HandlerFunc: DeleteTaskById,
		},
		{
			Method:      http.MethodDelete,
			Path:        "",
			HandlerFunc: DeleteList,
		},
		{
			Method:      http.MethodPost,
			Path:        "/run",
			HandlerFunc: PostTaskRun,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/restart",
			HandlerFunc: PostTaskRestart,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/cancel",
			HandlerFunc: PostTaskCancel,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:id/logs",
			HandlerFunc: GetTaskLogs,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:id/data",
			HandlerFunc: GetTaskData,
		},
	}...))
	RegisterController(groups.AuthGroup, "/tokens", NewControllerV2[models2.TokenV2]([]Action{
		{Method: http.MethodGet, Path: "", HandlerFunc: GetTokenList},
		{Method: http.MethodGet, Path: "/:id", HandlerFunc: GetTokenByID},
		{Method: http.MethodDelete, Path: "/:id", HandlerFunc: DeleteTokens},
		{Method: http.MethodDelete, Path: "", HandlerFunc: DeleteTokens},
		{Method: http.MethodPost, Path: "/:id/revoke", HandlerFunc: RevokeTokens},
		{Method: http.MethodPut, Path: "/:id", HandlerFunc: RejectTokenUpdate},
		{Method: http.MethodPatch, Path: "", HandlerFunc: RejectTokenUpdate},

		{
			Method:      http.MethodPost,
			Path:        "",
			HandlerFunc: PostToken,
		},
	}...))
	RegisterController(groups.AuthGroup, "/users", NewControllerV2[models2.UserV2]([]Action{
		{Method: http.MethodPut, Path: "/:id", HandlerFunc: PutManagedUser},
		{
			Method:      http.MethodPost,
			Path:        "",
			HandlerFunc: PostUser,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id/change-password",
			HandlerFunc: PostUserChangePassword,
		},
		{
			Method:      http.MethodGet,
			Path:        "/me",
			HandlerFunc: GetUserMe,
		},
		{
			Method:      http.MethodPut,
			Path:        "/me",
			HandlerFunc: PutUserById,
		},
	}...))

	RegisterActions(groups.AuthGroup, "/results", []Action{
		{
			Method:      http.MethodGet,
			Path:        "/:id",
			HandlerFunc: GetResultList,
		},
	})
	RegisterActions(groups.AuthGroup, "/export", []Action{
		{
			Method:      http.MethodPost,
			Path:        "/:type",
			HandlerFunc: PostExport,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:type/:id",
			HandlerFunc: GetExport,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:type/:id/download",
			HandlerFunc: GetExportDownload,
		},
	})
	RegisterActions(groups.AuthGroup, "/filters", []Action{
		{
			Method:      http.MethodGet,
			Path:        "/:col",
			HandlerFunc: GetFilterColFieldOptions,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:col/:value",
			HandlerFunc: GetFilterColFieldOptions,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:col/:value/:label",
			HandlerFunc: GetFilterColFieldOptions,
		},
	})
	RegisterActions(groups.AuthGroup, "/settings", []Action{
		{
			Method:      http.MethodGet,
			Path:        "/:id",
			HandlerFunc: GetSetting,
		},
		{
			Method:      http.MethodPost,
			Path:        "/:id",
			HandlerFunc: PostSetting,
		},
		{
			Method:      http.MethodPut,
			Path:        "/:id",
			HandlerFunc: PutSetting,
		},
	})
	RegisterActions(groups.AuthGroup, "/stats", []Action{
		{
			Method:      http.MethodGet,
			Path:        "/overview",
			HandlerFunc: GetStatsOverview,
		},
		{
			Method:      http.MethodGet,
			Path:        "/daily",
			HandlerFunc: GetStatsDaily,
		},
		{
			Method:      http.MethodGet,
			Path:        "/tasks",
			HandlerFunc: GetStatsTasks,
		},
	})

	RegisterActions(groups.AnonymousGroup, "/system-info", []Action{
		{
			Path:        "",
			Method:      http.MethodGet,
			HandlerFunc: GetSystemInfo,
		},
	})
	RegisterActions(groups.AnonymousGroup, "/", []Action{
		{
			Method:      http.MethodPost,
			Path:        "/login",
			HandlerFunc: PostLogin,
		},
		{
			Method:      http.MethodPost,
			Path:        "/logout",
			HandlerFunc: PostLogout,
		},
	})
	syncGroup := groups.AnonymousGroup.Group("/sync", SyncAuthorizationMiddleware())
	syncGroup.POST("/task-progress/start", StartTaskProgress)
	syncGroup.POST("/python-environments/poll", PollPythonEnvironmentJob)
	syncGroup.POST("/python-environments/result", ReportPythonEnvironmentJob)
	syncGroup.POST("/python-environments/progress", ReportPythonEnvironmentProgress)
	syncGroup.POST("/node-dependencies/poll", PollNodeDependencyJob)
	syncGroup.POST("/node-dependencies/progress", ReportNodeDependencyProgress)
	syncGroup.POST("/node-dependencies/result", ReportNodeDependencyResult)
	RegisterActions(syncGroup, "", []Action{
		{
			Method:      http.MethodGet,
			Path:        "/:id/scan",
			HandlerFunc: GetSyncScan,
		},
		{
			Method:      http.MethodGet,
			Path:        "/:id/download",
			HandlerFunc: GetSyncDownload,
		},
	})

	return nil
}
