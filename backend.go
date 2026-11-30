package main

import (
	"os"
	"sync"

	"github.com/spf13/viper"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/z1glr/script_gui/pkg/config"
)

type Backend struct{}

type State struct {
	sync.Mutex

	ScriptPath *string
	InputPath  *string

	Description []byte
	Inputs      []byte
	Result      []byte
}

var state State

func (g *Backend) QuitProgram() {
	application.Get().Quit()
}

func (g *Backend) SetDesign(mode config.Design) config.Design {
	viper.Set("ui.design", mode)

	viper.WriteConfig()

	return g.GetDesign()
}

func (g *Backend) GetDesign() config.Design {
	return config.Design(viper.GetString("ui.design"))
}

type WelcomeData struct {
	StaticProgram bool
}

func (g *Backend) Welcome() WelcomeData {
	data := WelcomeData{}

	// TODO: use cobra or similar instead for more flexible usage
	if len(os.Args) == 2 {
		data.StaticProgram = true
		state.ScriptPath = &os.Args[1]
	}

	return data
}
