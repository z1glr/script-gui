package config

import (
	"errors"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	LogLevel string           `mapstructure:"log_level"`
	Paths    Paths            `mapstructure:"paths"`
	UI       UISettings       `mapstructure:"ui"`
	Frontend FrontendSettings `mapstructure:"frontend"`
}

type Paths struct {
	Scripts   string          `mapstructure:"scripts"`
	InputData []PathInputData `mapstructure:"input_data"`
}

type PathInputData struct {
	Script string `mapstructure:"script"`
	Input  string `mapstructure:"input"`
}

type UISettings struct {
	Design `mapstructure:"design"`
}

type Design string

const (
	DesignAuto  Design = "auto"
	DesignLight Design = "light"
	DesignDark  Design = "dark"
)

type FrontendSettings struct {
	ExportTemplate string `mapstructure:"export_template" json:"export_template"`
}

var ConfigDir string

func init() {
	viper.SetConfigName("config")
	viper.SetConfigType("json")

	if userConfigDir, err := os.UserConfigDir(); err != nil {
		panic("can't get config-dir")
	} else {
		ConfigDir = userConfigDir + "/script-gui"
		os.Mkdir(ConfigDir, 0o644)
		viper.AddConfigPath(ConfigDir)
	}

	viper.AddConfigPath(".")
	viper.SafeWriteConfig()

	if homeDir, err := os.UserHomeDir(); err != nil {
		panic(fmt.Errorf("can't get home-dir: %v", err))
	} else {
		viper.SetDefault("paths.scripts", homeDir)
	}

	viper.SetDefault("paths.input_data", []PathInputData{})

	viper.SetDefault("ui.design", "auto")

	// flag.String("com-port", "", "COM-port used for Modbus RTU communication")
	// flag.Parse()
	// viper.BindPFlag("modbus_connections.rtu.com_port", flag.Lookup("com-port"))

	var fileLookupError viper.ConfigFileNotFoundError
	if err := viper.ReadInConfig(); err != nil {
		if !errors.As(err, &fileLookupError) {
			panic(fmt.Errorf("fatal error opening config file: %w", err))
		} else {
			fmt.Println("no config file found, using default values")
		}
	}

	var logLevel LogLevel

	viper.UnmarshalKey("log_level", &logLevel)

	slog.SetLogLoggerLevel(logLevel.ToSlog())
	log.SetFlags(log.Ltime)
}
