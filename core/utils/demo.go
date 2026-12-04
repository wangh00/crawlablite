package utils

import (
	"fmt"
	"crawlablite.local/core/sys_exec"
	"crawlablite.local/db/mongo"
	"crawlablite.local/trace"
	"github.com/spf13/viper"
)

func GetApiAddress() (res string) {
	apiAddress := viper.GetString("api.address")
	if apiAddress == "" {
		return "http://localhost:8000"
	}
	return apiAddress
}

func IsDemo() (ok bool) {
	return EnvIsTrue("demo", true)
}

func InitializedDemo() (ok bool) {
	col := mongo.GetMongoCol("users")
	n, err := col.Count(nil)
	if err != nil {
		return true
	}
	return n > 0
}

func ImportDemo() (err error) {
	cmdStr := fmt.Sprintf("crawlab-cli login -a %s && crawlab-demo import", GetApiAddress())
	cmd, err := sys_exec.BuildCmd(cmdStr)
	if err != nil {
		return err
	}
	if err := cmd.Run(); err != nil {
		trace.PrintError(err)
	}
	return nil
}

func ReimportDemo() (err error) {
	cmdStr := fmt.Sprintf("crawlab-cli login -a %s && crawlab-demo reimport", GetApiAddress())
	cmd, err := sys_exec.BuildCmd(cmdStr)
	if err != nil {
		return err
	}
	if err := cmd.Run(); err != nil {
		trace.PrintError(err)
	}
	return nil
}

func CleanupDemo() (err error) {
	cmdStr := fmt.Sprintf("crawlab-cli login -a %s && crawlab-demo reimport", GetApiAddress())
	cmd, err := sys_exec.BuildCmd(cmdStr)
	if err != nil {
		return err
	}
	if err := cmd.Run(); err != nil {
		trace.PrintError(err)
	}
	return nil
}
