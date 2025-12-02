package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"x64go/codegen"
	"x64go/lexer"
	"x64go/parser"
	rt "x64go/runtime"
)

func main() {
	input := flag.String("input", "", "Input BASIC source file (required)")
	output := flag.String("output", "", "Output file name")
	asmOnly := flag.Bool("S", false, "Emit assembly only (don't assemble or link)")
	flag.Parse()

	if *input == "" {
		fmt.Fprintln(os.Stderr, "Error: input file is required")
		os.Exit(1)
	}

	source, err := os.ReadFile(*input)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading %s: %v\n", *input, err)
		os.Exit(1)
	}

	l := lexer.NewLexer(string(source))
	tokens, err := l.Tokenize()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Lexer error: %v\n", err)
		os.Exit(1)
	}

	p := parser.NewParser(tokens)
	program, err := p.Parse()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Parse error: %v\n", err)
		os.Exit(1)
	}

	cg := codegen.NewCodeGen()
	asm := cg.Generate(program)

	runtimeAsm := rt.GenerateRuntime()

	fullAsm := fmt.Sprintf("%s\n%s", asm, runtimeAsm)

	inputPath := filepath.Base(*input)
	stem := strings.TrimSuffix(inputPath, filepath.Ext(inputPath))
	inputDir := filepath.Dir(*input)

	exeFile := *output
	if exeFile == "" {
		if runtime.GOOS == "windows" {
			exeFile = filepath.Join(inputDir, fmt.Sprintf("%s.exe", stem))
		} else {
			exeFile = filepath.Join(inputDir, stem)
		}
	}

	// Put temp files next to the executable
	exePath := filepath.Dir(exeFile)
	exeStem := filepath.Base(exeFile)
	exeStem = strings.TrimSuffix(exeStem, filepath.Ext(exeStem))
	asmFile := filepath.Join(exePath, fmt.Sprintf("%s.s", exeStem))
	objFile := filepath.Join(exePath, fmt.Sprintf("%s.o", exeStem))

	// Write assembly
	if err := os.WriteFile(asmFile, []byte(fullAsm), 0644); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing assembly: %v\n", err)
		os.Exit(1)
	}

	if *asmOnly {
		fmt.Printf("Assembly written to %s\n", asmFile)
		return
	}

	// Assemble
	asCmd := exec.Command("as", "-o", objFile, asmFile)
	asCmd.Stdout = os.Stdout
	asCmd.Stderr = os.Stderr
	if err := asCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Assembler failed: %v\n", err)
		os.Exit(1)
	}

	// Link - use appropriate flags for the platform
	ccArgs := []string{"-o", exeFile, objFile, "-lm"}
	if runtime.GOOS == "linux" {
		ccArgs = append(ccArgs, "-no-pie")
	}

	ccCmd := exec.Command("cc", ccArgs...)
	ccCmd.Stdout = os.Stdout
	ccCmd.Stderr = os.Stderr
	if err := ccCmd.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Linker failed: %v\n", err)
		os.Exit(1)
	}

	// Clean up temporary files
	os.Remove(asmFile)
	os.Remove(objFile)

	fmt.Printf("Compiled %s -> %s\n", *input, exeFile)
}
