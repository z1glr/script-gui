package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
	"github.com/z1glr/script_gui/pkg/export"
	"github.com/z1glr/script_gui/pkg/lib"
)

func (b *Backend) SaveExportTemplate() error {
	if app, mainWindow, err := lib.GetMainWindow(); err != nil {
		return err
	} else {
		dialog := app.Dialog.SaveFile().
			SetMessage("Save export template").
			AttachToWindow(*mainWindow).
			AddFilter("typst files", "*.typ").
			AddFilter("All Files", "*.*").
			SetFilename("export template.typ")

		if dir, err := lib.PathOrHome(viper.GetString("frontend.export_template")); err != nil {
			return err
		} else {
			dialog.SetDirectory(dir)
		}

		// open the dialogue
		if path, err := dialog.PromptForSingleSelection(); err == nil && path != "" {
			if err := os.WriteFile(path, export.TypstTemplate, 0o644); err != nil {
				return err
			} else {
				return err
			}
		} else {
			return nil
		}
	}
}

func (b *Backend) ExportAsPDF() error {
	if app, mainWindow, err := lib.GetMainWindow(); err != nil {
		return err
	} else {
		// ask for the pdf path
		dialog := app.Dialog.SaveFile().
			AttachToWindow(*mainWindow).
			AddFilter("PDF Dateien", "*.pdf").
			AddFilter("Alle Dateien", "*.*")

		// use the same path as the input if available
		if state.InputPath != nil {
			dialog.SetFilename(strings.TrimSuffix(filepath.Base(*state.InputPath), filepath.Ext(*state.InputPath)))
			dialog.SetDirectory(filepath.Dir(*state.InputPath))

			// set to the same directory as the script
		} else {
			dialog.SetDirectory(*state.ScriptPath)
		}

		if pdfPath, err := dialog.PromptForSingleSelection(); err != nil {
			return err
		} else {
			var description map[string]any
			var inputs map[string]any
			var result map[string]any

			if err := json.Unmarshal(state.Description, &description); err != nil {
				return err
			} else if err := json.Unmarshal(state.Inputs, &inputs); err != nil {
				return err
			} else if err := json.Unmarshal(state.Result, &result); err != nil {
				return err
			}

			if err := export.FromFrontendValues(description, inputs, result, pdfPath); err != nil {
				return err
			}

			return nil
		}
	}
}
