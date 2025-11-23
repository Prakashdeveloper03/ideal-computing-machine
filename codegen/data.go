package codegen

import (
	"fmt"
	"math"
	"strings"

	"x64go/parser"
)

func (cg *CodeGen) emitDataSection() {
	cg.Output += "\n.data\n"
	// String literals - clone to avoid borrow issues
	strLiterals := make([]string, len(cg.StringLiterals))
	copy(strLiterals, cg.StringLiterals)
	for i, s := range strLiterals {
		cg.Output += fmt.Sprintf("_str_%d:\n", i)
		escaped := strings.ReplaceAll(s, "\\", "\\\\")
		escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
		cg.Output += fmt.Sprintf(" .ascii \"%s\"\n", escaped)
	}
	// DATA table - always define it (even if empty) to avoid linker errors
	cg.Output += "_data_table:\n"
	dataItems := make([]parser.LiteralValue, len(cg.DataItems))
	copy(dataItems, cg.DataItems)
	for _, item := range dataItems {
		switch item.Type {
		case parser.DataTypeLong:
			cg.Output += " .quad 0 # type int\n"
			cg.Output += fmt.Sprintf(" .quad %d\n", item.IntVal)
		case parser.DataTypeDouble:
			cg.Output += " .quad 1 # type float\n"
			cg.Output += fmt.Sprintf(" .quad 0x%X\n", math.Float64bits(item.FloatVal))
		case parser.DataTypeString:
			idx := len(cg.StringLiterals)
			cg.StringLiterals = append(cg.StringLiterals, item.StringVal)
			cg.Output += " .quad 2 # type string\n"
			cg.Output += fmt.Sprintf(" .quad _str_%d\n", idx)
		}
	}
	cg.Output += fmt.Sprintf("_data_count: .quad %d\n", len(dataItems))
	// DATA pointer
	cg.Emit("_data_ptr: .quad 0")
	// GOSUB return stack pointer
	if cg.GosubUsed {
		cg.Emit("_gosub_sp: .quad 0")
	}
	cg.Emit("")
	cg.Emit(".bss")
	// GOSUB stack (if needed)
	if cg.GosubUsed {
		cg.Emit("_gosub_stack: .skip 8192 # GOSUB return stack")
	}
}
