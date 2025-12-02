package codegen

import (
	"fmt"
	"strings"

	"x64go/parser"
)

func isStringVar(name string) bool {
	return strings.HasSuffix(name, "$")
}

// Variable storage information
type VarInfo struct {
	Offset   int32
	DataType parser.DataType
}

// Metadata for array storage
type ArrayInfo struct {
	PtrOffset  int32
	DimOffsets []int32
}

type CodeGen struct {
	Output         string
	Vars           map[string]VarInfo
	Arrays         map[string]ArrayInfo
	StackOffset    int32
	LabelCounter   uint32
	StringLiterals []string
	DataItems      []parser.LiteralValue
	CurrentProc    *string
	ProcVars       map[string]VarInfo
	GosubUsed      bool
}

func NewCodeGen() *CodeGen {
	return &CodeGen{
		Vars:           make(map[string]VarInfo),
		Arrays:         make(map[string]ArrayInfo),
		StringLiterals: []string{},
		ProcVars:       make(map[string]VarInfo),
	}
}

func (cg *CodeGen) Emit(s string) {
	cg.Output += s + "\n"
}

func (cg *CodeGen) EmitLabel(label string) {
	cg.Output += label + ":\n"
}

func (cg *CodeGen) NewLabel(prefix string) string {
	label := fmt.Sprintf(".L%s_%d", prefix, cg.LabelCounter)
	cg.LabelCounter++
	return label
}

func (cg *CodeGen) AddStringLiteral(s string) int {
	idx := len(cg.StringLiterals)
	cg.StringLiterals = append(cg.StringLiterals, s)
	return idx
}

// Get variable info, allocating if necessary
func (cg *CodeGen) GetVarInfo(name string) VarInfo {
	if cg.CurrentProc != nil {
		// Check local variables first
		if info, ok := cg.ProcVars[name]; ok {
			return info
		}
	}
	if info, ok := cg.Vars[name]; ok {
		return info
	}
	// Allocate new variable - determine type from suffix
	dataType := parser.DataTypeDouble.FromSuffix(name)
	cg.StackOffset -= 8 // All types use 8 bytes for alignment
	offset := cg.StackOffset
	info := VarInfo{Offset: offset, DataType: dataType}
	if cg.CurrentProc != nil {
		cg.ProcVars[name] = info
	} else {
		cg.Vars[name] = info
	}
	return info
}

// Get just the stack offset for a variable (convenience method)
func (cg *CodeGen) GetVarOffset(name string) int32 {
	return cg.GetVarInfo(name).Offset
}

func (cg *CodeGen) Generate(program *parser.Program) string {
	// First pass: collect DATA statements and check for GOSUB
	for _, stmt := range program.Statements {
		cg.preprocess(stmt)
	}
	// Emit assembly header
	cg.Emit(".intel_syntax noprefix")
	cg.Emit(".text")
	cg.Emit(fmt.Sprintf(".globl %s%s", prefix, "main"))
	cg.Emit("")
	// Generate procedures first
	for _, stmt := range program.Statements {
		switch s := stmt.(type) {
		case *parser.SubStmt:
			cg.genProcedure(s.Name, s.Params, s.Body, false)
		case *parser.FunctionStmt:
			cg.genProcedure(s.Name, s.Params, s.Body, true)
		}
	}
	// Generate main
	cg.EmitLabel(fmt.Sprintf("%s%s", prefix, "main"))
	cg.Emit(" push rbp")
	cg.Emit(" mov rbp, rsp")
	// Reserve stack space (will patch later)
	cg.Emit(" sub rsp, 0 # STACK_RESERVE")
	// Initialize GOSUB return stack if needed
	if cg.GosubUsed {
		cg.Emit(" # Initialize GOSUB return stack")
		cg.Emit(" lea rax, [rip + _gosub_stack + 8192]") // Point to end (stack grows down)
		cg.Emit(" mov QWORD PTR [rip + _gosub_sp], rax")
	}
	// Generate main body
	for _, stmt := range program.Statements {
		switch s := stmt.(type) {
		case *parser.SubStmt, *parser.FunctionStmt:
			// Already handled
		default:
			cg.genStmt(s)
		}
	}
	// Exit
	cg.Emit(" xor eax, eax")
	cg.Emit(" leave")
	cg.Emit(" ret")
	cg.Emit("")
	// Patch stack reserve
	// System V AMD64 ABI stack alignment rules:
	// - On function entry (after call pushed return addr): rsp % 16 == 8
	// - After push rbp: rsp % 16 == 0
	// - Before any call: rsp % 16 == 0
	//
	// Since we use 16-byte sub/add for all temporaries in expression evaluation,
	// we just need sub rsp, N where N is a multiple of 16 to maintain alignment.
	stackNeeded := -cg.StackOffset
	stackSize := (stackNeeded + 15) &^ 15 // Round up to multiple of 16
	old := " sub rsp, 0 # STACK_RESERVE"
	newStr := fmt.Sprintf(" sub rsp, %d # STACK_RESERVE", stackSize)
	cg.Output = strings.ReplaceAll(cg.Output, old, newStr)
	// Emit data section
	cg.emitDataSection()
	return cg.Output
}
