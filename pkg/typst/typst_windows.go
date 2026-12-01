package typst

import (
	_ "embed"
)

const binaryName = "typst_0.15.1_9dfd3a08.exe"

//go:embed typst/typst_0.15.1_9dfd3a08.exe
var binary []byte
