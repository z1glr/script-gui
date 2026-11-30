package export

import (
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/spf13/viper"
	"github.com/z1glr/script_gui/pkg/config"
)

type pdfExport struct {
	Datetime    string         `json:"datetime"`
	Description map[string]any `json:"description"`
	Inputs      map[string]any `json:"inputs"`
	Result      map[string]any `json:"result"`
}

func FromFrontendValues(description, inputs, result map[string]any, pdfPath string) error {
	data := pdfExport{
		Datetime:    time.Now().Format(time.DateTime),
		Description: description,
		Inputs:      inputs,
		Result:      result,
	}

	return data.compile(pdfPath)
}

const binaryName = "typst_0.15.1_9dfd3a08.exe"

//go:embed typst/typst_0.15.1_9dfd3a08.exe
var typstBinary []byte

//go:embed typst/template.typ
var TypstTemplate []byte

func (d *pdfExport) compile(pdfPath string) error {
	typstBinaryPath := filepath.Join(config.ConfigDir, binaryName)

	if res, err := os.Stat(typstBinaryPath); err != nil && os.IsNotExist(err) {
		if err := os.WriteFile(typstBinaryPath, typstBinary, 0o644); err != nil {
			return err
		}
	} else if err != nil || res.IsDir() {
		return err
	}

	if tempDir, err := os.MkdirTemp("", "script-gui"); err != nil {
		return err
	} else {
		defer os.RemoveAll(tempDir)

		templatePath := filepath.Join(tempDir, "template.typ")
		templateContent := TypstTemplate

		// if set use the specified template
		if viper.GetString("frontend.export_template") != "" {
			if templateContent, err = os.ReadFile(viper.GetString("frontend.export_template")); err != nil {
				return err
			}
		}
		// write the template to the temp-dir
		if err := os.WriteFile(templatePath, templateContent, 0o644); err != nil {
			return err
		}

		if jsonBytes, err := json.Marshal(d); err != nil {
			return err
		} else if err := os.WriteFile(filepath.Join(tempDir, "data.json"), jsonBytes, 0o644); err != nil {
			return err
		} else {
			cmd := exec.Command(typstBinaryPath, "compile", "--root", tempDir, templatePath, pdfPath)

			if err := cmd.Run(); err != nil {
				return err
			}
		}

		return nil
	}
}
