package main

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
	"github.com/z1glr/script_gui/pkg/config"
	"github.com/z1glr/script_gui/pkg/lib"
)

func (b *Backend) OpenInput() (string, error) {
	if app, mainWindow, err := lib.GetMainWindow(); err != nil {
		return "", err
	} else {
		var path string
		var hit bool
		if path, hit = config.GetInputLastDir(*state.ScriptPath); !hit {
			path = filepath.Dir(*state.ScriptPath)
		}

		var err error
		if path, err = lib.PathOrHome(path); err != nil {
			return "", err
		}

		dialog := app.Dialog.OpenFile().
			SetTitle("Open input file").
			AttachToWindow(*mainWindow).
			SetDirectory(path).
			AddFilter("JSON files", "*.json").
			AddFilter("All Files", "*.*")

		if path, err := dialog.PromptForSingleSelection(); err != nil {
			return "", err
		} else if data, err := os.ReadFile(path); err != nil {
			return "", err
		} else {
			state.Lock()
			defer state.Unlock()

			state.InputPath = &path

			config.SetInputLastDir(*state.ScriptPath, filepath.Dir(path))
			viper.WriteConfig()

			return string(data), nil
		}
	}
}

func (b *Backend) SaveInput(data string) error {
	// if there is no opened file, launch the saves-as dialog instead
	if state.InputPath == nil {
		return b.SaveInputAs(data)
	} else {
		return b.saveInput(data)
	}
}

func (b *Backend) SaveInputAs(data string) error {
	if app, mainWindow, err := lib.GetMainWindow(); err != nil {
		return err
	} else {
		var path string
		var hit bool
		if path, hit = viper.GetStringMapString("paths.input_data")[filepath.Dir(*state.ScriptPath)]; !hit {
			path = filepath.Dir(*state.ScriptPath)
		}
		var err error
		if path, err = lib.PathOrHome(path); err != nil {
			return err
		}

		// load last path from config
		dialog := app.Dialog.SaveFile().
			SetMessage("Save input file").
			AttachToWindow(*mainWindow).
			SetDirectory(path).
			AddFilter("JSON files", "*.json").
			AddFilter("All Files", "*.*")

		// opened-file -> prefill file name
		if state.InputPath != nil {
			dialog.SetFilename(filepath.Base(*state.InputPath))
		}

		// open the dialogue
		if path, err := dialog.PromptForSingleSelection(); err == nil && path != "" {
			// save file
			state.Lock()
			state.InputPath = &path
			state.Unlock()

			res := b.saveInput(data)

			// write chosen path to config
			config.SetInputLastDir(*state.ScriptPath, path)
			viper.WriteConfig()

			return res
		}
		return nil
	}
}

func (b *Backend) saveInput(data string) error {
	return os.WriteFile(*state.InputPath, []byte(data), 0o644)
}
