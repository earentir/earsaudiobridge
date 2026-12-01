// earsaudiobridge-gui is the desktop panel for a running client or server dashboard.
// It never opens the audio stream itself.
package main

import (
	"flag"
	"os"
	"path/filepath"
	"runtime"

	_ "github.com/earentir/audiobridge/internal/mainthread"
	"github.com/earentir/audiobridge/internal/panel"
)

var appVersion = "0.1.0"

func init() {
	runtime.LockOSThread()
}

func main() {
	runtime.LockOSThread()

	configFlag := flag.String("config", "gui.yaml", "panel config file (dashboard URL)")
	showVersion := flag.Bool("version", false, "print version")
	flag.Parse()
	if *showVersion {
		_, _ = os.Stdout.WriteString(appVersion + "\n")
		return
	}

	cfgPath := *configFlag
	if cfgPath == "" {
		cfgPath = "gui.yaml"
	}
	if !filepath.IsAbs(cfgPath) {
		if wd, err := os.Getwd(); err == nil {
			cfgPath = filepath.Join(wd, cfgPath)
		}
	}
	if err := panel.Run(cfgPath); err != nil {
		os.Exit(1)
	}
}
