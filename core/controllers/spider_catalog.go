package controllers

import (
	"errors"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/db/mongo"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Catalog includes the public startup command, not permission to read other settings, source,
// task payloads or results. Integration tokens retain their account ACL too.
func applySpiderManagementFilter(c *gin.Context) error {
	u := GetUserFromContextV2(c)
	var query bson.M
	switch c.Query("management") {
	case "", "all":
		return nil
	case "managed":
		query = spiderAccessQuery(u)
	case "unmanaged":
		query = bson.M{"$nor": bson.A{spiderAccessQuery(u)}}
	default:
		return errors.New("invalid management filter; expected all, managed or unmanaged")
	}
	if previous, ok := c.Get("resource_query"); ok {
		query = bson.M{"$and": bson.A{previous, query}}
	}
	c.Set("resource_query", query)
	return nil
}

type managedSpiderCatalogRow struct {
	models.SpiderV2
	CanManage bool `json:"can_manage"`
}

type publicSpiderCatalogRow struct {
	ID              primitive.ObjectID   `json:"_id"`
	Name            string               `json:"name"`
	Cmd             string               `json:"cmd"`
	Description     string               `json:"description"`
	ProjectID       primitive.ObjectID   `json:"project_id"`
	CreatedBy       primitive.ObjectID   `json:"created_by"`
	CollaboratorIDs []primitive.ObjectID `json:"collaborator_ids"`
	CanManage       bool                 `json:"can_manage"`
	Stat            interface{}          `json:"stat,omitempty"`
}

func spiderCatalogRow(c *gin.Context, spider models.SpiderV2) interface{} {
	if canManageSpider(GetUserFromContextV2(c), &spider) {
		return managedSpiderCatalogRow{SpiderV2: spider, CanManage: true}
	}
	row := publicSpiderCatalogRow{
		ID: spider.Id, Name: spider.Name, Cmd: spider.Cmd, Description: spider.Description,
		ProjectID: spider.ProjectId, CreatedBy: spider.CreatedBy,
		CollaboratorIDs: append([]primitive.ObjectID{}, spider.CollaboratorIDs...),
	}
	if st := spider.Stat; st != nil {
		// Never serialize the embedded last TaskV2: it contains private launch
		// parameters, result sink configuration and possibly inline credentials.
		stat := gin.H{"tasks": st.Tasks, "results": st.Results}
		if task := st.LastTask; task != nil {
			last := gin.H{"status": task.Status}
			if task.Stat != nil {
				last["stat"] = gin.H{"start_ts": task.Stat.StartTs}
			}
			stat["last_task"] = last
		}
		row.Stat = stat
	}
	return row
}

func respondSpiderCatalog(c *gin.Context, spiders []models.SpiderV2, total int) {
	rows := make([]interface{}, 0, len(spiders))
	for _, spider := range spiders {
		rows = append(rows, spiderCatalogRow(c, spider))
	}
	HandleSuccessWithListData(c, rows, total)
}

func getSpiderCatalogList(c *gin.Context, all bool) {
	query := MustGetFilterQuery(c)
	opts := &mongo.FindOptions{Sort: MustGetSortOption(c)}
	if !all {
		page := MustGetPagination(c)
		opts.Skip, opts.Limit = page.Size*(page.Page-1), page.Size
	}
	svc := service.NewModelServiceV2[models.SpiderV2]()
	rows, err := svc.GetManyContext(c.Request.Context(), query, opts)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	total, err := svc.Count(query)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	respondSpiderCatalog(c, rows, total)
}
