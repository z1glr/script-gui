package lib

import (
	"errors"
	"fmt"
	"os"

	"github.com/wailsapp/wails/v3/pkg/application"
)

func PathOrHome(path string) (string, error) {
	if res, err := os.Stat(path); errors.Is(err, os.ErrNotExist) || !res.IsDir() {
		return os.UserHomeDir()
	} else {
		return path, nil
	}
}

func GetMainWindow() (*application.App, *application.Window, error) {
	app := application.Get()

	// Get the main window
	var err error
	window, ok := app.Window.GetByName("main")
	if !ok {
		err = fmt.Errorf("Can't find main-window for the dialog")
	}

	return app, &window, err
}
