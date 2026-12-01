// earsaudiobridge-gui is the desktop panel for a running client or server dashboard.
// It never opens the audio stream itself.
package main

import (
	"github.com/spf13/cobra"

	"github.com/earentir/audiobridge/internal/cli"
	"github.com/earentir/audiobridge/internal/panel"
)

var appVersion = "0.1.0"

func main() {
	var configFlag string
	root := &cobra.Command{
		Use:     "earsaudiobridge-gui",
		Short:   "Ears Audio Bridge panel",
		Version: appVersion,
		RunE: func(cmd *cobra.Command, args []string) error {
			cfgPath, err := cli.ConfigPath(configFlag, "gui.yaml")
			if err != nil {
				return err
			}
			return panel.Run(cfgPath)
		},
	}
	root.Flags().StringVar(&configFlag, "config", "gui.yaml", "panel config file (dashboard URL)")
	cli.Execute(root)
}
