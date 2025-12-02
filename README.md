# x64go - BASIC to x86-64 Assembly Compiler

x64go is a BASIC language compiler written in Go that targets x86-64 assembly. It supports both Windows (x64 ABI) and Linux/macOS (System V ABI).

## Features

-   **Cross-Platform Generation**: Generates assembly compatible with the host OS (Windows or Linux/macOS).
-   **Data Types**: Integer (`%`), Long (`&`), Single (`!`), Double (`#`), String (`$`).
-   **Control Flow**: `IF...THEN...ELSE`, `FOR...NEXT`, `WHILE...WEND`, `DO...LOOP`.
-   **Functions**: Built-in math and string functions (`SIN`, `COS`, `MID$`, `LEFT$`, etc.).
-   **User Procedures**: `SUB` and `FUNCTION` support.
-   **File I/O**: Basic file writing support.

## Prerequisites

To build the compiler, you need:
-   **Go 1.25+**

To assemble and link the generated code, you need an assembler and linker:
-   **Windows**: MinGW-w64 (provides `gcc` and `as`) or NASM.
-   **Linux**: GCC or Clang.

## Building the Compiler

Run the following command in the project root:

```bash
go build .
```

This will create `x64go.exe` (on Windows) or `x64go` (on Linux/macOS).

## Usage

To compile a BASIC file to assembly:

```bash
./x64go -input your_program.bas -S
```

This generates `your_program.s`.

### Assembling and Linking (Windows with MinGW)

If you have MinGW installed:

```bash
gcc -o your_program.exe your_program.s
./your_program.exe
```