package config

import (
	"github.com/spf13/viper"
)

func GetInputLastDir(scriptPath string) (string, bool) {
	var paths []PathInputData
	if err := viper.UnmarshalKey("paths.input_data", &paths); err != nil {
		return "", false
	}

	for _, path := range paths {
		if path.Script == scriptPath {
			return path.Input, true
		}
	}

	return "", false
}

func SetInputLastDir(scriptPath, inputPath string) {
	var paths []PathInputData
	if err := viper.UnmarshalKey("paths.input_data", &paths); err != nil {
		return
	}

	ii := -1
	var path PathInputData
	for ii, path = range paths {
		if path.Script == scriptPath {
			break
		}
	}

	if ii == -1 {
		paths = append(paths, PathInputData{
			Script: scriptPath,
			Input:  inputPath,
		})
	} else {
		paths[ii].Input = inputPath
	}

	viper.Set("paths.input_data", paths)
}
