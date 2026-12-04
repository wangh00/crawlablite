package controllers

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	models "crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/user"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	mongoDriver "go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type tokenView struct {
	models.TokenV2
	Status string `json:"status"`
}

func viewToken(t models.TokenV2) tokenView {
	status := "active"
	if t.Kind == "legacy" {
		status = "legacy"
	}
	if t.ExpiresAt == nil || !time.Now().Before(*t.ExpiresAt) {
		status = "expired"
	}
	if t.RevokedAt != nil {
		status = "revoked"
	}
	t.Token = ""
	t.TokenHash = ""
	t.PasswordDigest = ""
	if t.SpiderIDs == nil {
		t.SpiderIDs = []primitive.ObjectID{}
	}
	return tokenView{TokenV2: t, Status: status}
}
func PostToken(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024)
	var input struct {
		Name      string               `json:"name"`
		Scope     string               `json:"scope"`
		TTLDays   *int                 `json:"ttl_days"`
		SpiderIDs []primitive.ObjectID `json:"spider_ids"`
	}
	if e := c.ShouldBindJSON(&input); e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" || utf8.RuneCountInString(input.Name) > 60 || strings.ContainsAny(input.Name, "\x00\r\n") {
		HandleErrorBadRequest(c, errors.New("令牌名称须为1..60个字符，不能包含换行"))
		return
	}
	days := 30
	if input.TTLDays != nil {
		days = *input.TTLDays
	}
	if days < 1 || days > 365 {
		HandleErrorBadRequest(c, errors.New("有效期须为1..365天"))
		return
	}
	if input.Scope == "" {
		input.Scope = "run"
	}
	if input.Scope != "read" && input.Scope != "run" && input.Scope != "manage" && input.Scope != "full" {
		HandleErrorBadRequest(c, errors.New("invalid token scope"))
		return
	}
	u := GetUserFromContextV2(c)
	if input.Scope == "full" && (u.Role != "admin" || len(input.SpiderIDs) != 0) {
		HandleErrorBadRequest(c, errors.New("平台管理权限仅限管理员，且不支持爬虫限定"))
		return
	}
	if len(input.SpiderIDs) > 100 {
		HandleErrorBadRequest(c, errors.New("最多限定100个爬虫"))
		return
	}
	seen := map[primitive.ObjectID]bool{}
	for _, id := range input.SpiderIDs {
		if id.IsZero() || seen[id] {
			HandleErrorBadRequest(c, errors.New("爬虫ID无效或重复"))
			return
		}
		seen[id] = true
		if _, e := requireSpiderManager(c, id); e != nil {
			accessError(c, e)
			return
		}
	}
	svc := service.NewModelServiceV2[models.TokenV2]()
	n, e := svc.Count(bson.M{"created_by": u.Id, "revoked_at": bson.M{"$exists": false}, "expires_at": bson.M{"$gt": time.Now()}})
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	if n >= 200 {
		HandleErrorBadRequest(c, errors.New("有效令牌已达200个，请先撤销不用的令牌"))
		return
	}
	id := primitive.NewObjectID()
	raw, e := user.GenerateAccessCredential(id)
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	expires := time.Now().UTC().Add(time.Duration(days) * 24 * time.Hour)
	t := models.TokenV2{Name: input.Name, Kind: "api", Scope: input.Scope, SpiderIDs: input.SpiderIDs, TokenHash: user.CredentialDigest(raw), PasswordDigest: user.CredentialDigest(u.Password), Prefix: raw[:12] + "…" + raw[len(raw)-4:], ExpiresAt: &expires}
	t.SetId(id)
	t.SetCreated(u.Id)
	t.SetUpdated(u.Id)
	if _, e = svc.InsertOne(t); e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	c.Header("Cache-Control", "no-store")
	HandleSuccessWithData(c, gin.H{"token": raw, "record": viewToken(t), "shown_once": true})
}
func GetTokenList(c *gin.Context) {
	query := MustGetFilterQuery(c)
	if query == nil {
		query = bson.M{}
	}
	query = bson.M{"$and": bson.A{query, bson.M{"revocation_only": bson.M{"$ne": true}}}}
	if owner, ok := c.Get("token_owner"); ok {
		query = bson.M{"$and": bson.A{query, bson.M{"created_by": owner}}}
	}
	svc := service.NewModelServiceV2[models.TokenV2]()
	sort := MustGetSortOption(c)
	if sort == nil {
		sort = bson.D{{Key: "_id", Value: -1}}
	}
	p, e := GetPagination(c)
	if e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	if p.Page < 1 {
		p.Page = 1
	}
	if p.Size < 1 {
		p.Size = 10
	}
	if p.Size > 1000 {
		HandleErrorBadRequest(c, errors.New("size must be 1..1000"))
		return
	}
	opts := options.Find().SetSort(sort).SetSkip(int64((p.Page - 1) * p.Size)).SetLimit(int64(p.Size))
	// "all" remains compatible, but bounded to avoid exporting unbounded metadata.
	if MustGetFilterAll(c) {
		opts.SetSkip(0).SetLimit(1000)
	}
	cursor, e := svc.GetCol().GetCollection().Find(c.Request.Context(), query, opts)
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	defer cursor.Close(c.Request.Context())
	rows := []models.TokenV2{}
	if e = cursor.All(c.Request.Context(), &rows); e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	out := make([]tokenView, 0, len(rows))
	for _, row := range rows {
		out = append(out, viewToken(row))
	}
	n, e := svc.Count(query)
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	c.Header("Cache-Control", "no-store")
	HandleSuccessWithListData(c, out, n)
}
func GetTokenByID(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	t, e := service.NewModelServiceV2[models.TokenV2]().GetById(id)
	if e == nil && t.RevocationOnly {
		e = mongoDriver.ErrNoDocuments
	}
	if errors.Is(e, mongoDriver.ErrNoDocuments) {
		HandleErrorNotFound(c, e)
		return
	}
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	c.Header("Cache-Control", "no-store")
	HandleSuccessWithData(c, viewToken(*t))
}

// Delete removes only selected full records, not audit-hiding flags. Opaque
// credentials then have no valid lookup target. Legacy JWTs get minimal denial
// fingerprints first, including old-version rollback protection.
func DeleteTokens(c *gin.Context) {
	ids, e := mutationIDs(c)
	if e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 15*time.Second)
	defer cancel()
	col := service.NewModelServiceV2[models.TokenV2]().GetCol().GetCollection()
	query := bson.M{"_id": bson.M{"$in": ids}, "revocation_only": bson.M{"$ne": true}}
	cur, e := col.Find(ctx, query)
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	defer cur.Close(ctx)
	var rows []models.TokenV2
	if e = cur.All(ctx, &rows); e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	if len(rows) != len(ids) {
		HandleErrorNotFound(c, errors.New("令牌不存在或已删除，请刷新列表"))
		return
	}
	u := GetUserFromContextV2(c)
	legacy := []string{}
	for _, row := range rows {
		if !owns(u, row.CreatedBy) {
			accessError(c, errOwnership)
			return
		}
		switch row.Kind {
		case "legacy":
			legacy = append(legacy, row.TokenHash)
		case "api":
		default:
			HandleErrorNoPrint(http.StatusConflict, c, errors.New("令牌类型异常，未执行删除"))
			return
		}
	}
	if e = user.RecordLegacyRevocations(ctx, col, legacy); e != nil {
		HandleErrorInternalServerError(c, errors.New("删除未完成，部分历史凭证可能已失效；请刷新列表确认后重试"))
		return
	}
	if len(legacy) > 0 {
		// Same-valued legacy twins remain visible unless explicitly selected, but
		// their status must reflect that the shared credential is now unusable.
		now := time.Now().UTC()
		_, e = col.UpdateMany(ctx, bson.M{"kind": "legacy", "token_hash": bson.M{"$in": legacy}, "revocation_only": bson.M{"$ne": true}, "revoked_at": bson.M{"$exists": false}},
			bson.M{"$set": bson.M{"revoked_at": now, "revoke_reason": "legacy_credential_deleted", "updated_by": u.Id, "updated_ts": now}})
		if e != nil {
			HandleErrorInternalServerError(c, errors.New("旧凭证已失效，但记录删除未完成；请刷新后重试"))
			return
		}
	}
	result, e := col.DeleteMany(ctx, query)
	if e != nil {
		HandleErrorInternalServerError(c, errors.New("删除结果未确认，请刷新列表核对，不要盲目重复操作"))
		return
	}
	c.Header("Cache-Control", "no-store")
	HandleSuccessWithData(c, gin.H{"deleted": result.DeletedCount})
}

func RevokeTokens(c *gin.Context) {
	ids, e := mutationIDs(c)
	if e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	svc := service.NewModelServiceV2[models.TokenV2]()
	rows, e := svc.GetMany(bson.M{"_id": bson.M{"$in": ids}}, nil)
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	hashes := []string{}
	for _, row := range rows {
		if row.RevocationOnly {
			HandleErrorNotFound(c, errors.New("令牌不存在或已删除"))
			return
		}
		if row.Kind == "legacy" {
			hashes = append(hashes, row.TokenHash)
		}
	}
	query := bson.M{"_id": bson.M{"$in": ids}}
	if len(hashes) > 0 {
		query = bson.M{"$or": bson.A{query, bson.M{"kind": "legacy", "token_hash": bson.M{"$in": hashes}}}}
	}
	query = bson.M{"$and": bson.A{query, bson.M{"revoked_at": bson.M{"$exists": false}}}}
	u := GetUserFromContextV2(c)
	now := time.Now().UTC()
	_, e = svc.GetCol().GetCollection().UpdateMany(c.Request.Context(), query, bson.M{"$set": bson.M{"revoked_at": now, "revoke_reason": "manual", "updated_by": u.Id, "updated_ts": now}})
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	HandleSuccess(c)
}
func RejectTokenUpdate(c *gin.Context) {
	HandleErrorBadRequest(c, errors.New("令牌权限和期限不可修改，请新建令牌并撤销旧令牌"))
}
