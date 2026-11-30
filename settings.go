package main

import (
	"fmt"

	"github.com/spf13/viper"
	"github.com/z1glr/script_gui/pkg/config"
	"github.com/z1glr/script_gui/pkg/lib"
)

func (b *Backend) GetSettings() config.FrontendSettings {
	var conf config.FrontendSettings

	if err := viper.UnmarshalKey("frontend", &conf); err != nil {
		fmt.Println(fmt.Errorf("can't unmarshall config to struct: %v", err))
	}

	return conf
}

func (b *Backend) SaveSettings(settings config.FrontendSettings) error {
	viper.Set("frontend", settings)

	return viper.WriteConfig()
}

func (b *Backend) SelectExportTemplate() (string, error) {
	if app, mainWindow, err := lib.GetMainWindow(); err != nil {
		return "", err
	} else {
		dialog := app.Dialog.OpenFile().
			SetTitle("Open template file").
			AttachToWindow(*mainWindow).
			AddFilter("typst files", "*.typ").
			AddFilter("All Files", "*.*")

		if dir, err := lib.PathOrHome(viper.GetString("frontend.export_template")); err != nil {
			return "", err
		} else {
			dialog.SetDirectory(dir)
		}

		if path, err := dialog.PromptForSingleSelection(); err != nil {
			return "", err
		} else {
			return path, nil
		}
	}
}
