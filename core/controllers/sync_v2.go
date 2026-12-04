package controllers

import (
	"crawlablite.local/core/fs"
	"crawlablite.local/core/utils"
	"crypto/subtle"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"net/http"
	"path/filepath"
)

func GetSyncScan(c *gin.Context) {
	id := c.Param("id")
	path := c.Query("path")

	workspacePath := viper.GetString("workspace")
	if _, e := primitive.ObjectIDFromHex(id); e != nil {
		accessError(c, e)
		return
	}
	dirPath, e := fs.NewFsServiceV2(filepath.Join(workspacePath, id)).ResolvePath(path)
	if e != nil {
		accessError(c, e)
		return
	}
	files, err := utils.ScanSourceDirectory(dirPath)
	if err != nil {
		HandleErrorInternalServerError(c, err)
		return
	}
	c.AbortWithStatusJSON(http.StatusOK, files)
}

func GetSyncDownload(c *gin.Context) {
	id := c.Param("id")
	path := c.Query("path")
	workspacePath := viper.GetString("workspace")
	if _, e := primitive.ObjectIDFromHex(id); e != nil {
		accessError(c, e)
		return
	}
	filePath, e := fs.NewFsServiceV2(filepath.Join(workspacePath, id)).ResolvePath(path)
	if e != nil {
		accessError(c, e)
		return
	}
	c.File(filePath)
}

func SyncAuthorizationMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		expected := viper.GetString("grpc.authKey")
		actual := c.GetHeader("X-Crawlablite-Worker-Key")
		if expected == "" || subtle.ConstantTimeCompare([]byte(expected), []byte(actual)) != 1 {
			HandleErrorUnauthorized(c, errors.New("worker sync authentication required"))
			return
		}
		c.Next()
	}
}
