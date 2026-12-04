package controllers

import (
	"crawlablite.local/core/argumenthints"
	"errors"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Pure advisory read: no execution, persistent scanner state, parameter changes or tasks.
func GetSpiderArgumentHints(c *gin.Context) {
	id, e := primitive.ObjectIDFromHex(c.Param("id"))
	if e != nil || id.IsZero() {
		HandleErrorBadRequest(c, errors.New("invalid spider id"))
		return
	}
	spider, e := requireSpiderManager(c, id)
	if e != nil {
		accessError(c, e)
		return
	}
	command, provided := c.GetQuery("cmd")
	if !provided {
		command = spider.Cmd
	}
	root, e := spiderWorkspace(c)
	if e != nil {
		accessError(c, e)
		return
	}
	inspector := viper.GetString("arguments.inspector")
	if inspector == "" {
		inspector = "../tools/inspect_argparse.py"
	}
	report, e := argumenthints.Scan(c.Request.Context(), viper.GetString("workspace"), root, command, inspector, viper.GetString("arguments.python"))
	if e != nil {
		HandleErrorBadRequest(c, e)
		return
	}
	HandleSuccessWithData(c, report)
}
