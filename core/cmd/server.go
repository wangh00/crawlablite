package cmd

import (
	"crawlablite.local/core/apps"
	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(serverCmd)
}

var serverCmd = &cobra.Command{
	Use:     "server",
	Aliases: []string{"s"},
	Short:   "Start Crawlablite server",
	Long:    `Start Crawlablite node server that can serve as API, task scheduler, task runner, etc.`,
	Run: func(cmd *cobra.Command, args []string) {
		// app
		svr := apps.GetServerV2()

		// start
		apps.Start(svr)
	},
}
