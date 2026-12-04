package middlewares

import (
	"crawlablite.local/core/constants"
	"crawlablite.local/core/errors"
	"crawlablite.local/core/models/service"
	"crawlablite.local/core/user"
	"crawlablite.local/core/utils"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func AuthorizationMiddlewareV2() gin.HandlerFunc {
	userSvc, initErr := user.GetUserServiceV2()
	return func(c *gin.Context) {
		// disable auth for test
		if viper.GetBool("auth.disabled") {
			modelSvc, err := service.GetService()
			if err != nil {
				utils.HandleErrorInternalServerError(c, err)
				return
			}
			u, err := modelSvc.GetUserByUsername(constants.DefaultAdminUsername, nil)
			if err != nil {
				utils.HandleErrorInternalServerError(c, err)
				return
			}
			c.Set(constants.UserContextKey, u)
			c.Next()
			return
		}

		if initErr != nil || userSvc == nil {
			utils.HandleErrorInternalServerError(c, fmt.Errorf("authentication key unavailable; restore metadata"))
			return
		}
		// token string
		tokenStr := c.GetHeader("Authorization")

		// validate token
		u, accessToken, err := userSvc.CheckAccessToken(tokenStr)
		if err != nil {
			// validation failed, return error response
			utils.HandleErrorUnauthorized(c, errors.ErrorHttpUnauthorized)
			return
		}

		// set user in context
		c.Set(constants.UserContextKey, u)
		if accessToken != nil {
			c.Set(user.AccessTokenContextKey, accessToken)
		}

		// validation success
		c.Next()
	}
}
