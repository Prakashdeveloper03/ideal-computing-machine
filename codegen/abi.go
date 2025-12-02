package codegen

import (
	"runtime"
)

// Symbol prefix: underscore on macOS, empty on Linux
var prefix string
var isWindows bool

func init() {
	if runtime.GOOS == "windows" {
		isWindows = true
	}
	if runtime.GOOS == "darwin" {
		prefix = "_"
	} else {
		prefix = ""
	}
}
