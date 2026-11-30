package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/spf13/viper"
	"github.com/z1glr/script_gui/pkg/lib"
)

func (g *Backend) OpenFile() (string, error) {
	// Get the main window
	if app, mainWindow, err := lib.GetMainWindow(); err != nil {
		return "", err
	} else {
		dialog := app.Dialog.OpenFile().
			SetTitle("Open script").
			AttachToWindow(*mainWindow).
			AddFilter("Python and executables", "*.py;*.exe").
			AddFilter("Python", "*.py").
			AddFilter("Executables", "*.exe").
			AddFilter("All Files", "*.*")

		var dir string
		if state.ScriptPath != nil {
			dir = filepath.Dir(*state.ScriptPath)
		} else {
			dir = viper.GetString("paths.scripts")
		}

		var err error
		if dir, err = lib.PathOrHome(dir); err != nil {
			return "", err
		}
		dialog.SetDirectory(dir)

		if path, err := dialog.PromptForSingleSelection(); err != nil {
			return "", nil
		} else {
			if err := Reload(path); err != nil {
				return "", err
			} else {
				viper.Set("paths.scripts", filepath.Dir(path))
				go viper.WriteConfig()

				state.Lock()
				state.ScriptPath = &path
				state.Inputs = nil
				state.Result = nil
				state.Unlock()

				return string(state.Description), nil
			}
		}
	}
}

func (g *Backend) Execute(data string) (string, error) {
	if res, err := Calculate(data); err != nil {
		return "", err
	} else {
		return string(res), nil
	}
}

func Calculate(data string) ([]byte, error) {
	state.Lock()
	state.Inputs = []byte(data)
	state.Unlock()

	var cmd *exec.Cmd
	switch strings.ToLower(filepath.Ext(*state.ScriptPath)) {
	case ".py":
		cmd = exec.Command(getPythonExecutable(*state.ScriptPath), "-X", "utf8", *state.ScriptPath, "run")
	default:
		cmd = exec.Command(*state.ScriptPath, "run")
	}

	cmd.Stdin = strings.NewReader(data)
	cmd.Dir = filepath.Dir(*state.ScriptPath)

	res, err := cmd.Output()
	state.Lock()
	defer state.Unlock()
	if err != nil {
		state.Result = nil
	} else {
		state.Result = res
	}

	return state.Result, err
}

func (g *Backend) Reload() (string, error) {
	return string(state.Description), Reload(*state.ScriptPath)
}

func Reload(path string) error {
	var cmd *exec.Cmd
	switch strings.ToLower(filepath.Ext(path)) {
	case ".py":
		cmd = exec.Command(getPythonExecutable(path), "-X", "utf8", path, "describe")
	default:
		cmd = exec.Command(path, "describe")
	}

	cmd.Dir = filepath.Dir(path)

	if out, err := cmd.Output(); err != nil {
		return err
	} else {
		state.Lock()
		state.Description = out
		state.Unlock()

		return nil
	}
}

func getPythonExecutable(scriptPath string) string {
	scriptDir := filepath.Dir(scriptPath)

	var venvPython string

	if runtime.GOOS == "windows" {
		venvPython = filepath.Join(
			scriptDir, ".venv", "Scripts", "python.exe",
		)
	} else {
		venvPython = filepath.Join(
			scriptDir, ".venv", "bin", "python",
		)
	}

	// Prefer the virtual environment if available
	if info, err := os.Stat(venvPython); err == nil && !info.IsDir() {
		return venvPython
	}

	// Fall back to system Python
	if runtime.GOOS == "windows" {
		return "python"
	}

	return "python3"
}
