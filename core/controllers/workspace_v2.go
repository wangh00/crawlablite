package controllers

import (
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"path/filepath"
)

// spiderWorkspace is shared by the advisory storage scanner, not a run-center API.
func spiderWorkspace(c *gin.Context) (string, error) {
	rel, err := getSpiderRootPath(c)
	if err != nil {
		return "", err
	}
	return filepath.Abs(filepath.Join(viper.GetString("workspace"), rel))
}
