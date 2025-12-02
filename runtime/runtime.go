package runtime

import (
	_ "embed"
	stdruntime "runtime"
	"strings"
)

//go:embed runtime/data_defs.s
var dataDefs string

//go:embed runtime/print.s
var printFuncs string

//go:embed runtime/input.s
var inputFuncs string

//go:embed runtime/string.s
var stringFuncs string

//go:embed runtime/math.s
var mathFuncs string

//go:embed runtime/data.s
var dataFuncs string

//go:embed runtime/file.s
var fileFuncs string

//go:embed runtime/print_windows.s
var printFuncsWindows string

//go:embed runtime/input_windows.s
var inputFuncsWindows string

//go:embed runtime/string_windows.s
var stringFuncsWindows string

//go:embed runtime/math_windows.s
var mathFuncsWindows string

//go:embed runtime/file_windows.s
var fileFuncsWindows string

// GenerateRuntime assembles all runtime components into a single assembly string.
// On macOS, C library functions are prefixed with underscore (_).
// On other platforms (e.g., Linux), no prefix is used.
func GenerateRuntime() string {
	libcPrefix := ""
	if stdruntime.GOOS == "darwin" { // macOS
		libcPrefix = "_"
	}

	var print, input, str, math, file string
	if stdruntime.GOOS == "windows" {
		print = printFuncsWindows
		input = inputFuncsWindows
		str = stringFuncsWindows
		math = mathFuncsWindows
		file = fileFuncsWindows
	} else {
		print = printFuncs
		input = inputFuncs
		str = stringFuncs
		math = mathFuncs
		file = fileFuncs
	}

	output := `# BASIC Runtime Library
# Uses libc for cross-platform compatibility
.intel_syntax noprefix

` + dataDefs + `

.text

` + strings.ReplaceAll(print, "{libc}", libcPrefix) + `

` + strings.ReplaceAll(input, "{libc}", libcPrefix) + `

` + strings.ReplaceAll(str, "{libc}", libcPrefix) + `

` + strings.ReplaceAll(math, "{libc}", libcPrefix) + `

` + strings.ReplaceAll(dataFuncs, "{libc}", libcPrefix) + `

` + strings.ReplaceAll(file, "{libc}", libcPrefix) + `

`
	return output
}
