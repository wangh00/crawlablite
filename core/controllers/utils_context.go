package controllers

import (
	"crawlablite.local/core/constants"
	"crawlablite.local/core/interfaces"
	"crawlablite.local/core/models/models/v2"
	"github.com/gin-gonic/gin"
)

func GetUserFromContext(c *gin.Context) (u interfaces.User) {
	value, ok := c.Get(constants.UserContextKey)
	if !ok {
		return nil
	}
	u, ok = value.(interfaces.User)
	if !ok {
		return nil
	}
	return u
}

func GetUserFromContextV2(c *gin.Context) (u *models.UserV2) {
	value, ok := c.Get(constants.UserContextKey)
	if !ok {
		return nil
	}
	u, ok = value.(*models.UserV2)
	if !ok {
		return nil
	}
	return u
}
