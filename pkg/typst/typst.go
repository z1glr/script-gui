package typst

import (
	"os"
	"path/filepath"

	"github.com/z1glr/script_gui/pkg/config"
)

// TODO: add typst license to frontend licenses

func GetCommand() (string, error) {
	typstBinaryPath := filepath.Join(config.ConfigDir, binaryName)
	if res, err := os.Stat(typstBinaryPath); err != nil && os.IsNotExist(err) {
		if err := os.WriteFile(typstBinaryPath, binary, 0o644); err != nil {
			return "", err
		}
	} else if err != nil || res.IsDir() {
		return "", err
	}

	return typstBinaryPath, nil
}
