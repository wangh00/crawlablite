package controllers

import (
	"context"
	"crawlablite.local/core/constants"
	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"errors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongoDriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"net/http"
	"sort"
	"sync"
	"time"
)

// Separate from lifecycle.Gate: task dispatch acquires lifecycle reads internally.
// HTTP mutations take a read before checking ACL; changing ACL takes a write.
// This avoids nested lifecycle reads and ensures revocation waits for admitted mutations.
var spiderAccessGate sync.RWMutex

func canManageSpider(u *models.UserV2, s *models.SpiderV2) bool {
	if u == nil || u.Id.IsZero() || s == nil {
		return false
	}
	if owns(u, s.CreatedBy) {
		return true
	}
	for _, id := range s.CollaboratorIDs {
		if id == u.Id {
			return true
		}
	}
	return false
}
func spiderAccessQuery(u *models.UserV2) bson.M {
	if u == nil || u.Id.IsZero() {
		return bson.M{"_id": bson.M{"$in": []primitive.ObjectID{}}}
	}
	if u.Role == constants.RoleAdmin {
		return bson.M{}
	}
	return bson.M{"$or": bson.A{bson.M{"created_by": u.Id}, bson.M{"collaborator_ids": u.Id}}}
}
func normalizeCollaboratorIDs(ids []primitive.ObjectID, creator primitive.ObjectID) ([]primitive.ObjectID, error) {
	if len(ids) > 100 {
		return nil, errors.New("最多授权100名共同管理成员")
	}
	normalized := make([]primitive.ObjectID, 0, len(ids))
	seen := map[primitive.ObjectID]bool{}
	for _, id := range ids {
		if id.IsZero() || seen[id] || id == creator {
			return nil, errors.New("成员ID无效、重复，或包含创建者；创建者无需授权")
		}
		seen[id] = true
		normalized = append(normalized, id)
	}
	sort.Slice(normalized, func(i, j int) bool { return normalized[i].Hex() < normalized[j].Hex() })
	return normalized, nil
}
func collaborationRevisionQuery(id primitive.ObjectID, revision int64) bson.M {
	q := bson.M{"_id": id, "sharing_revision": revision}
	if revision == 0 {
		delete(q, "sharing_revision")
		q["$or"] = bson.A{bson.M{"sharing_revision": 0}, bson.M{"sharing_revision": bson.M{"$exists": false}}}
	}
	return q
}

type spiderSharingUser struct {
	ID       primitive.ObjectID `json:"_id" bson:"_id"`
	Username string             `json:"username" bson:"username"`
	Missing  bool               `json:"missing,omitempty" bson:"-"`
}
type spiderSharingState struct {
	CollaboratorIDs     []primitive.ObjectID `json:"collaborator_ids"`
	Members             []spiderSharingUser  `json:"members"`
	Candidates          []spiderSharingUser  `json:"candidates"`
	Creator             *spiderSharingUser   `json:"creator,omitempty"`
	Revision            int64                `json:"revision"`
	CanEdit             bool                 `json:"can_edit"`
	CandidatesTruncated bool                 `json:"candidates_truncated"`
}

func loadSpiderSharingState(ctx context.Context, u *models.UserV2, s *models.SpiderV2) (spiderSharingState, error) {
	state := spiderSharingState{CollaboratorIDs: append([]primitive.ObjectID{}, s.CollaboratorIDs...), Members: []spiderSharingUser{}, Candidates: []spiderSharingUser{}, Revision: s.SharingRevision, CanEdit: owns(u, s.CreatedBy)}
	col := service.NewModelServiceV2[models.UserV2]().GetCol().GetCollection()
	lookup := append([]primitive.ObjectID{}, s.CollaboratorIDs...)
	if !s.CreatedBy.IsZero() {
		lookup = append(lookup, s.CreatedBy)
	}
	byID := map[primitive.ObjectID]spiderSharingUser{}
	if len(lookup) > 0 {
		cursor, e := col.Find(ctx, bson.M{"_id": bson.M{"$in": lookup}}, options.Find().SetProjection(bson.M{"_id": 1, "username": 1}))
		if e != nil {
			return state, e
		}
		var rows []spiderSharingUser
		e = cursor.All(ctx, &rows)
		if e != nil {
			return state, e
		}
		for _, row := range rows {
			byID[row.ID] = row
		}
	}
	if !s.CreatedBy.IsZero() {
		owner, ok := byID[s.CreatedBy]
		if !ok {
			owner = spiderSharingUser{ID: s.CreatedBy, Missing: true}
		}
		state.Creator = &owner
	}
	for _, id := range s.CollaboratorIDs {
		row, ok := byID[id]
		if !ok {
			row = spiderSharingUser{ID: id, Missing: true}
		}
		state.Members = append(state.Members, row)
	}
	// Only the creator/admin may enumerate candidates, and only minimal public labels are returned.
	if state.CanEdit {
		cursor, e := col.Find(ctx, bson.M{"role": constants.RoleNormal, "_id": bson.M{"$ne": s.CreatedBy}}, options.Find().SetProjection(bson.M{"_id": 1, "username": 1}).SetSort(bson.D{{Key: "username", Value: 1}, {Key: "_id", Value: 1}}).SetLimit(1001))
		if e != nil {
			return state, e
		}
		e = cursor.All(ctx, &state.Candidates)
		if e != nil {
			return state, e
		}
		if len(state.Candidates) > 1000 {
			state.CandidatesTruncated = true
			state.Candidates = state.Candidates[:1000]
		}
	}
	return state, nil
}
func GetSpiderCollaborators(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil || id.IsZero() {
		HandleErrorBadRequest(c, errors.New("invalid spider id"))
		return
	}
	s, e := service.NewModelServiceV2[models.SpiderV2]().GetByIdContext(c.Request.Context(), id)
	if e != nil {
		accessError(c, e)
		return
	}
	u := GetUserFromContextV2(c)
	if u == nil || u.Id.IsZero() || (contextAccessToken(c) != nil && !canManageSpider(u, s)) {
		accessError(c, errOwnership)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	state, e := loadSpiderSharingState(ctx, GetUserFromContextV2(c), s)
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	HandleSuccessWithData(c, state)
}
func PutSpiderCollaborators(c *gin.Context) {
	// No platform lifecycle lock here; see PlatformMutationGuard lock ordering.
	spiderAccessGate.Lock()
	defer spiderAccessGate.Unlock()
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil || id.IsZero() {
		HandleErrorBadRequest(c, errors.New("invalid spider id"))
		return
	}
	s, e := requireSpiderManager(c, id)
	if e != nil {
		accessError(c, e)
		return
	}
	u := GetUserFromContextV2(c)
	if !owns(u, s.CreatedBy) {
		accessError(c, errSharingOwner)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024)
	var p struct {
		CollaboratorIDs *[]primitive.ObjectID `json:"collaborator_ids"`
		Revision        *int64                `json:"revision"`
	}
	if e = c.ShouldBindJSON(&p); e != nil {
		HandleErrorBadRequest(c, errors.New("invalid collaboration JSON"))
		return
	}
	if p.CollaboratorIDs == nil || p.Revision == nil || *p.Revision < 0 || *p.Revision >= 1000000000 {
		HandleErrorBadRequest(c, errors.New("成员名单及有效版本号必填；撤销全部授权请提交空数组"))
		return
	}
	ids, e := normalizeCollaboratorIDs(*p.CollaboratorIDs, s.CreatedBy)
	if e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 8*time.Second)
	defer cancel()
	if len(ids) > 0 {
		n, x := service.NewModelServiceV2[models.UserV2]().GetCol().GetCollection().CountDocuments(ctx, bson.M{"_id": bson.M{"$in": ids}, "role": constants.RoleNormal})
		if x != nil {
			HandleErrorInternalServerError(c, x)
			return
		}
		if int(n) != len(ids) {
			HandleErrorBadRequest(c, errors.New("名单包含不存在或不可授权的账号；管理员已拥有全部权限，无需授权"))
			return
		}
	}
	next := *s
	next.CollaboratorIDs = ids
	next.SharingRevision = *p.Revision + 1
	// Prepare response lookups before committing, so a failed directory read never
	// reports a failed save after ACL was already changed.
	state, e := loadSpiderSharingState(ctx, u, &next)
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	col := service.NewModelServiceV2[models.SpiderV2]().GetCol().GetCollection()
	res, e := col.UpdateOne(ctx, collaborationRevisionQuery(id, *p.Revision), bson.M{"$set": bson.M{"collaborator_ids": ids, "updated_by": u.Id, "updated_ts": time.Now().UTC()}, "$inc": bson.M{"sharing_revision": 1}})
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	if res.MatchedCount == 0 {
		x := col.FindOne(ctx, bson.M{"_id": id}, options.FindOne().SetProjection(bson.M{"_id": 1})).Err()
		if errors.Is(x, mongoDriver.ErrNoDocuments) {
			HandleErrorNotFound(c, errors.New("spider not found"))
			return
		}
		if x != nil {
			HandleErrorInternalServerError(c, x)
			return
		}
		c.JSON(http.StatusConflict, gin.H{"status": "error", "error": "共同管理名单已被其他人修改，请重新加载后再保存", "error_code": "collaboration_revision_conflict"})
		return
	}
	HandleSuccessWithData(c, state)
}

var errSharingOwner = errors.New("权限不足：只有爬虫创建者或管理员能修改共同管理名单")
