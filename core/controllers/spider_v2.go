package controllers

import (
	"crawlablite.local/core/fs"
	"crawlablite.local/core/interfaces"
	models2 "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/pythonenv"
	"crawlablite.local/core/resultsink"
	"crawlablite.local/core/spider/admin"
	"crawlablite.local/core/sys_exec"
	"crawlablite.local/core/utils"
	"crawlablite.local/db/mongo"
	"crawlablite.local/trace"
	"errors"
	"github.com/apex/log"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongo2 "go.mongodb.org/mongo-driver/mongo"
	"math"
	"path/filepath"
	"strings"
	"time"
)

func GetSpiderById(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	s, err := service.NewModelServiceV2[models2.SpiderV2]().GetById(id)
	if errors.Is(err, mongo2.ErrNoDocuments) {
		HandleErrorNotFound(c, err)
		return
	}
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// stat
	s.Stat, err = service.NewModelServiceV2[models2.SpiderStatV2]().GetById(s.Id)
	if err != nil {
		if !errors.Is(err, mongo2.ErrNoDocuments) {
			HandleErrorInternalServerError(c, err)
			return
		}
	}

	// data collection (compatible to old version) # TODO: remove in the future
	if s.ColName == "" && !s.ColId.IsZero() {
		col, err := service.NewModelServiceV2[models2.DataCollectionV2]().GetById(s.ColId)
		if err != nil {
			if !errors.Is(err, mongo2.ErrNoDocuments) {
				HandleErrorInternalServerError(c, err)
				return
			}
		} else {
			s.ColName = col.Name
		}
	}

	// git
	if utils.IsPro() && !s.GitId.IsZero() {
		s.Git, err = service.NewModelServiceV2[models2.GitV2]().GetById(s.GitId)
		if err != nil {
			if !errors.Is(err, mongo2.ErrNoDocuments) {
				HandleErrorInternalServerError(c, err)
				return
			}
		}
	}

	HandleSuccessWithData(c, s)
}

func GetSpiderList(c *gin.Context) {
	if err := applySpiderManagementFilter(c); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	// get all list
	all := MustGetFilterAll(c)
	if all {
		getSpiderCatalogList(c, true)
		return
	}

	// get list
	withStats := c.Query("stats")
	if withStats == "" {
		getSpiderCatalogList(c, false)
		return
	}

	// get list with stats
	getSpiderListWithStats(c)
}

func getSpiderListWithStats(c *gin.Context) {
	// params
	pagination := MustGetPagination(c)
	query := MustGetFilterQuery(c)
	sort := MustGetSortOption(c)

	// get list
	spiders, err := service.NewModelServiceV2[models2.SpiderV2]().GetMany(query, &mongo.FindOptions{
		Sort:  sort,
		Skip:  pagination.Size * (pagination.Page - 1),
		Limit: pagination.Size,
	})
	if err != nil {
		if err.Error() != mongo2.ErrNoDocuments.Error() {
			HandleErrorInternalServerError(c, err)
		}
		return
	}
	if len(spiders) == 0 {
		HandleSuccessWithListData(c, []models2.SpiderV2{}, 0)
		return
	}

	// ids
	var ids []primitive.ObjectID
	var gitIds []primitive.ObjectID
	for _, s := range spiders {
		ids = append(ids, s.Id)
		if !s.GitId.IsZero() {
			gitIds = append(gitIds, s.GitId)
		}
	}

	// total count
	total, err := service.NewModelServiceV2[models2.SpiderV2]().Count(query)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// stat list
	spiderStats, err := service.NewModelServiceV2[models2.SpiderStatV2]().GetMany(bson.M{"_id": bson.M{"$in": ids}}, nil)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// cache stat list to dict
	dict := map[primitive.ObjectID]models2.SpiderStatV2{}
	var taskIds []primitive.ObjectID
	for _, st := range spiderStats {
		if st.Tasks > 0 {
			taskCount := int64(st.Tasks)
			st.AverageWaitDuration = int64(math.Round(float64(st.WaitDuration) / float64(taskCount)))
			st.AverageRuntimeDuration = int64(math.Round(float64(st.RuntimeDuration) / float64(taskCount)))
			st.AverageTotalDuration = int64(math.Round(float64(st.TotalDuration) / float64(taskCount)))
		}
		dict[st.Id] = st

		if !st.LastTaskId.IsZero() {
			taskIds = append(taskIds, st.LastTaskId)
		}
	}

	// task list and stats
	var tasks []models2.TaskV2
	dictTask := map[primitive.ObjectID]models2.TaskV2{}
	dictTaskStat := map[primitive.ObjectID]models2.TaskStatV2{}
	if len(taskIds) > 0 {
		// task list
		queryTask := bson.M{
			"_id": bson.M{
				"$in": taskIds,
			},
		}
		tasks, err = service.NewModelServiceV2[models2.TaskV2]().GetMany(queryTask, nil)
		if err != nil {
			HandleErrorInternalServerError(c, err)
			return
		}

		// task stats list
		taskStats, err := service.NewModelServiceV2[models2.TaskStatV2]().GetMany(queryTask, nil)
		if err != nil {
			HandleErrorInternalServerError(c, err)
			return
		}

		// cache task stats to dict
		for _, st := range taskStats {
			dictTaskStat[st.Id] = st
		}

		// cache task list to dict
		for _, t := range tasks {
			st, ok := dictTaskStat[t.Id]
			if ok {
				t.Stat = &st
			}
			dictTask[t.SpiderId] = t
		}
	}

	// git list
	var gits []models2.GitV2
	if len(gitIds) > 0 && utils.IsPro() {
		gits, err = service.NewModelServiceV2[models2.GitV2]().GetMany(bson.M{"_id": bson.M{"$in": gitIds}}, nil)
		if err != nil {
			HandleErrorInternalServerError(c, err)
			return
		}
	}

	// cache git list to dict
	dictGit := map[primitive.ObjectID]models2.GitV2{}
	for _, g := range gits {
		dictGit[g.Id] = g
	}

	// iterate list again
	var data []models2.SpiderV2
	for _, s := range spiders {
		// spider stat
		st, ok := dict[s.Id]
		if ok {
			s.Stat = &st

			// last task
			t, ok := dictTask[s.Id]
			if ok {
				s.Stat.LastTask = &t
			}
		}

		// git
		if !s.GitId.IsZero() && utils.IsPro() {
			g, ok := dictGit[s.GitId]
			if ok {
				s.Git = &g
			}
		}

		// add to list
		data = append(data, s)
	}

	// response
	respondSpiderCatalog(c, data, total)
}

func PostSpider(c *gin.Context) {
	// bind
	var s models2.SpiderV2
	if err := c.ShouldBindJSON(&s); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if err := pythonenv.ValidateBinding(c.Request.Context(), &s); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	if !s.DataSourceId.IsZero() {
		if err := resultsink.ValidateSnapshot(c.Request.Context(), resultsink.SpiderSnapshot(&s)); err != nil {
			HandleErrorBadRequest(c, err)
			return
		}
	}
	preserveStorageMetadata(&s, &models2.SpiderV2{})

	// user
	u := GetUserFromContextV2(c)

	// add
	s.SetId(primitive.NewObjectID())
	s.SetCreated(u.Id)
	s.SetUpdated(u.Id)
	id, err := service.NewModelServiceV2[models2.SpiderV2]().InsertOne(s)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	s.SetId(id)

	// add stat
	st := models2.SpiderStatV2{}
	st.SetId(id)
	st.SetCreated(u.Id)
	st.SetUpdated(u.Id)
	_, err = service.NewModelServiceV2[models2.SpiderStatV2]().InsertOne(st)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// create folder
	fsSvc, err := getSpiderFsSvcById(id)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	err = fsSvc.CreateDir(".")
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	HandleSuccessWithData(c, s)
}

func PutSpiderById(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// bind
	var s models2.SpiderV2
	if err := c.ShouldBindJSON(&s); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	if !s.DataSourceId.IsZero() {
		if err := resultsink.ValidateSnapshot(c.Request.Context(), resultsink.SpiderSnapshot(&s)); err != nil {
			HandleErrorBadRequest(c, err)
			return
		}
	}
	u := GetUserFromContextV2(c)

	modelSvc := service.NewModelServiceV2[models2.SpiderV2]()

	old, err := modelSvc.GetByIdContext(c.Request.Context(), id)
	if err != nil {
		HandleErrorNotFound(c, err)
		return
	}
	body, err := mutationBody(c)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	hasEnvironment := false
	for key := range body {
		if strings.EqualFold(key, "python_environment_id") {
			hasEnvironment = true
		}
	}
	if !hasEnvironment {
		s.PythonEnvironmentId = old.PythonEnvironmentId
	}
	if s.PythonEnvironmentId != old.PythonEnvironmentId {
		if err = pythonenv.ValidateBinding(c.Request.Context(), &s); err != nil {
			HandleErrorBadRequest(c, err)
			return
		}
	} else if !s.PythonEnvironmentId.IsZero() {
		if _, err = pythonenv.CommandArgs(s.Cmd, &models2.PythonEnvironmentSnapshot{Id: s.PythonEnvironmentId}); err != nil {
			HandleErrorBadRequest(c, err)
			return
		}
	}
	if old.DataSourceId != s.DataSourceId || old.ColName != s.ColName {
		if err = freezeLegacyTaskSinks(c, old); err != nil {
			HandleErrorInternalServerError(c, err)
			return
		}
	}
	// Update only ordinary editable fields, keeping scanner-owned metadata atomic.
	s.SetUpdated(u.Id)
	encoded, err := bson.Marshal(s)
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	var fields bson.M
	if err := bson.Unmarshal(encoded, &fields); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	for _, key := range []string{"_id", "created_ts", "created_by", "storage_scan", "storage_annotation", "storage_annotation_ts", "storage_revision", "storage_annotation_stale", "collaborator_ids", "sharing_revision"} {
		delete(fields, key)
	}
	unset := bson.M{}
	if s.PythonEnvironmentId.IsZero() {
		unset["python_environment_id"] = ""
	}
	if _, ok := fields["col_name"]; !ok {
		unset["col_name"] = ""
	}
	update := bson.M{"$set": fields}
	if len(unset) > 0 {
		update["$unset"] = unset
	}
	if err := modelSvc.UpdateById(id, update); err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	_s, err := modelSvc.GetById(id)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	s = *_s

	HandleSuccessWithData(c, s)
}

func GetSpiderListDir(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	GetBaseFileListDir(rootPath, c)
}

func GetSpiderFile(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	GetBaseFileFile(rootPath, c)
}

func GetSpiderFileInfo(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	GetBaseFileFileInfo(rootPath, c)
}

func PostSpiderSaveFile(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	PostBaseFileSaveFile(rootPath, c)
	invalidateSpiderStorageScan(c)
}

func PostSpiderSaveFiles(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	targetDirectory := c.PostForm("targetDirectory")
	if filepath.IsAbs(targetDirectory) || strings.Contains(targetDirectory, ":") || strings.HasPrefix(filepath.Clean(strings.ReplaceAll(targetDirectory, "\\", "/")), "..") {
		HandleErrorBadRequest(c, errors.New("上传目录不能越出当前爬虫"))
		return
	}
	PostBaseFileSaveFiles(filepath.Join(rootPath, targetDirectory), c)
	invalidateSpiderStorageScan(c)
}

func PostSpiderSaveDir(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	PostBaseFileSaveDir(rootPath, c)
	invalidateSpiderStorageScan(c)
}

func PostSpiderRenameFile(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	PostBaseFileRenameFile(rootPath, c)
	invalidateSpiderStorageScan(c)
}

func DeleteSpiderFile(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	DeleteBaseFileFile(rootPath, c)
	invalidateSpiderStorageScan(c)
}

func PostSpiderCopyFile(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	PostBaseFileCopyFile(rootPath, c)
	invalidateSpiderStorageScan(c)
}

func PostSpiderExport(c *gin.Context) {
	rootPath, err := getSpiderRootPath(c)
	if err != nil {
		HandleErrorForbidden(c, err)
		return
	}
	PostBaseFileExport(rootPath, c)
}

func PostSpiderRun(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// options
	var opts interfaces.SpiderRunOptions
	if err := c.ShouldBindJSON(&opts); err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	if err := sys_exec.ValidateArguments(opts.Args); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// user
	if u := GetUserFromContext(c); u != nil {
		opts.UserId = u.GetId()
	}

	adminSvc, err := admin.GetSpiderAdminServiceV2()
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// schedule
	taskIds, err := adminSvc.Schedule(id, &opts)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	HandleSuccessWithData(c, taskIds)
}

func GetSpiderDataSource(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	s, err := service.NewModelServiceV2[models2.SpiderV2]().GetByIdContext(c.Request.Context(), id)
	if err != nil {
		HandleErrorNotFound(c, err)
		return
	}
	if s.DataSourceId.IsZero() {
		HandleSuccessWithData(c, gin.H{"name": "默认 MongoDB", "type": "mongo"})
		return
	}
	ds, err := service.NewModelServiceV2[models2.ResultDataSourceV2]().GetByIdContext(c.Request.Context(), s.DataSourceId)
	if err != nil {
		HandleErrorNotFound(c, err)
		return
	}
	HandleSuccessWithData(c, ds)
}
func PostSpiderDataSource(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	dsID, err := primitive.ObjectIDFromHex(c.Param("ds_id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	svc := service.NewModelServiceV2[models2.SpiderV2]()
	s, err := svc.GetByIdContext(c.Request.Context(), id)
	if err != nil {
		HandleErrorNotFound(c, err)
		return
	}
	var in struct {
		ColName string `json:"col_name"`
	}
	if err = c.ShouldBindJSON(&in); err != nil {
		HandleErrorBadRequest(c, errors.New("result collection/table name is required"))
		return
	}
	candidate := *s
	candidate.DataSourceId = dsID
	candidate.ColName = in.ColName
	if err = resultsink.ValidateSnapshot(c.Request.Context(), resultsink.SpiderSnapshot(&candidate)); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if s.DataSourceId != dsID || s.ColName != in.ColName {
		if err = freezeLegacyTaskSinks(c, s); err != nil {
			HandleErrorInternalServerError(c, err)
			return
		}
	}
	if e := validateMemberTarget(c, &models2.ResultSinkSnapshot{DataSourceId: dsID, ColName: in.ColName}); e != nil {
		accessError(c, e)
		return
	}
	err = svc.UpdateByIdContext(c.Request.Context(), id, bson.M{"$set": bson.M{"data_source_id": dsID, "col_name": in.ColName, "col_id": primitive.NilObjectID, "updated_ts": time.Now(), "updated_by": GetUserFromContextV2(c).Id}})
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccess(c)
}

func getSpiderFsSvc(s *models2.SpiderV2) (svc interfaces.FsServiceV2, err error) {
	workspacePath := viper.GetString("workspace")
	fsSvc := fs.NewFsServiceV2(filepath.Join(workspacePath, s.Id.Hex()))

	return fsSvc, nil
}

func getSpiderFsSvcById(id primitive.ObjectID) (svc interfaces.FsServiceV2, err error) {
	s, err := service.NewModelServiceV2[models2.SpiderV2]().GetById(id)
	if err != nil {
		log.Errorf("failed to get spider: %s", err.Error())
		trace.PrintError(err)
		return nil, err
	}
	return getSpiderFsSvc(s)
}

func getSpiderRootPath(c *gin.Context) (rootPath string, err error) {
	// spider id
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		return "", err
	}

	// spider
	s, err := service.NewModelServiceV2[models2.SpiderV2]().GetById(id)
	if err != nil {
		return "", err
	}

	// check git permission
	if !utils.IsPro() && !s.GitId.IsZero() {
		return "", errors.New("git is not allowed in the community version")
	}

	// if git id is zero, return spider id as root path
	if s.GitId.IsZero() {
		return id.Hex(), nil
	}

	return filepath.Join(s.GitId.Hex(), s.GitRootPath), nil
}
