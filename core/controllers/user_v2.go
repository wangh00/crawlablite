package controllers

import (
	"crawlablite.local/core/models/models/v2"
	"crawlablite.local/core/models/service"
	userauth "crawlablite.local/core/user"
	"crawlablite.local/core/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"time"
)

func PostUser(c *gin.Context) {
	var payload struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
		Email    string `json:"email"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}
	if payload.Role == "" {
		payload.Role = "normal"
	}
	if payload.Role != "admin" && payload.Role != "normal" {
		HandleErrorBadRequest(c, fmt.Errorf("invalid role"))
		return
	}
	u := GetUserFromContextV2(c)
	model := models.UserV2{
		Username: payload.Username,
		Password: utils.EncryptMd5(payload.Password),
		Role:     payload.Role,
		Email:    payload.Email,
	}
	model.SetCreated(u.Id)
	model.SetUpdated(u.Id)
	id, err := service.NewModelServiceV2[models.UserV2]().InsertOne(model)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	result, err := service.NewModelServiceV2[models.UserV2]().GetById(id)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	HandleSuccessWithData(c, result)

}

func PostUserChangePassword(c *gin.Context) {
	// get id
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// get payload
	var payload struct {
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		HandleErrorBadRequest(c, err)
		return
	}

	// get user
	u := GetUserFromContextV2(c)
	modelSvc := service.NewModelServiceV2[models.UserV2]()

	// update password
	user, err := modelSvc.GetById(id)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	user.SetUpdated(u.Id)
	user.Password = utils.EncryptMd5(payload.Password)
	if err := modelSvc.ReplaceById(user.Id, *user); err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}

	// The password fingerprint already rejects old API credentials even if this metadata update fails.
	if e := userauth.RevokeUserAccessTokens(id); e != nil {
		HandleSuccessWithData(c, gin.H{"warning": "密码已修改，令牌已失效，但撤销状态暂未全部更新"})
		return
	}
	HandleSuccess(c)
}

func GetUserMe(c *gin.Context) {
	u := GetUserFromContextV2(c)
	_u, err := service.NewModelServiceV2[models.UserV2]().GetById(u.Id)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	HandleSuccessWithData(c, _u)
}

func PutUserById(c *gin.Context) {
	var profile struct {
		Username string `json:"username"`
		Email    string `json:"email"`
	}
	if e := c.ShouldBindJSON(&profile); e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	u := GetUserFromContextV2(c)
	if profile.Username == "" {
		HandleErrorBadRequest(c, fmt.Errorf("username is required"))
		return
	}
	e := service.NewModelServiceV2[models.UserV2]().UpdateByIdContext(c.Request.Context(), u.Id, bson.M{"$set": bson.M{"username": profile.Username, "email": profile.Email, "updated_by": u.Id, "updated_ts": time.Now()}})
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	HandleSuccess(c)
}
func PutManagedUser(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	var p models.UserV2
	if e = c.ShouldBindJSON(&p); e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	if p.Role != "admin" && p.Role != "normal" {
		HandleErrorBadRequest(c, fmt.Errorf("role must be admin or normal"))
		return
	}
	if p.Username == "" {
		HandleErrorBadRequest(c, fmt.Errorf("username is required"))
		return
	}
	u := GetUserFromContextV2(c)
	if id == u.Id && p.Role != "admin" {
		HandleErrorBadRequest(c, fmt.Errorf("不能移除当前管理员自己的管理权限"))
		return
	}
	e = service.NewModelServiceV2[models.UserV2]().UpdateByIdContext(c.Request.Context(), id, bson.M{"$set": bson.M{"username": p.Username, "email": p.Email, "role": p.Role, "updated_by": u.Id, "updated_ts": time.Now()}})
	if e != nil {
		HandleErrorInternalServerError(c, e)
		return
	}
	HandleSuccess(c)
}
