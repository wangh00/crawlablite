package cmd

import (
	"crawlablite.local/core/apps"
	"os"
	"testing"
)

func TestCmdServer(t *testing.T) {
	_ = os.Setenv("CRAWLABLITE_PPROF", "true")

	// app
	svr := apps.GetServerV2()

	// start
	apps.Start(svr)
}
