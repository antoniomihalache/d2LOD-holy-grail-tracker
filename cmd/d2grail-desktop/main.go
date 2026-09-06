package main

import (
	"d2grail/internal/config"
	"d2grail/internal/ui"
	"encoding/json"
	"flag"
	"fyne.io/fyne/v2/app"
	"os"
	"path/filepath"
)

func main() {
	path := flag.String("config", "", "configuration file")
	flag.Parse()
	a := app.NewWithID("io.d2grail.desktop")
	c := config.Default()
	var loadErr error
	dir, e := os.UserConfigDir()
	if e == nil {
		c.StateFile = filepath.Join(dir, "d2-grail", "state.json")
	}
	if *path != "" {
		c, loadErr = config.Load(*path)
	} else if saved := a.Preferences().String("settings"); saved != "" {
		loadErr = json.Unmarshal([]byte(saved), &c)
		if loadErr == nil {
			loadErr = c.Validate()
		}
	}
	w := ui.NewWindow(a, c, loadErr)
	w.ShowAndRun()
}
