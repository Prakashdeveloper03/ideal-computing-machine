package codegen

import (
	"fmt"

	"x64go/parser"
)

// Preprocess statement: collect DATA items and check for GOSUB usage
func (cg *CodeGen) preprocess(stmt parser.Stmt) {
	switch s := stmt.(type) {
	case *parser.DataStmt:
		cg.DataItems = append(cg.DataItems, s.Values...)
	case *parser.GosubStmt:
		cg.GosubUsed = true
	}
	// Recurse into nested statements
	var bodies [][]parser.Stmt
	switch s := stmt.(type) {
	case *parser.IfStmt:
		bodies = append(bodies, s.ThenBranch)
		if s.ElseBranch != nil {
			bodies = append(bodies, s.ElseBranch)
		}
	case *parser.ForStmt:
		bodies = append(bodies, s.Body)
	case *parser.WhileStmt:
		bodies = append(bodies, s.Body)
	case *parser.DoLoopStmt:
		bodies = append(bodies, s.Body)
	case *parser.SubStmt:
		bodies = append(bodies, s.Body)
	case *parser.FunctionStmt:
		bodies = append(bodies, s.Body)
	}
	for _, body := range bodies {
		for _, subStmt := range body {
			cg.preprocess(subStmt)
		}
	}
}

func (cg *CodeGen) genProcedure(name string, params []string, body []parser.Stmt, isFunction bool) {
	cg.CurrentProc = &name
	cg.ProcVars = make(map[string]VarInfo)
	oldStackOffset := cg.StackOffset
	cg.StackOffset = 0
	// Procedure label
	cg.EmitLabel(fmt.Sprintf("_proc_%s", name))
	cg.Emit(" push rbp")
	cg.Emit(" mov rbp, rsp")
	// Reserve stack space FIRST (before storing params)
	cg.Emit(" sub rsp, 64 # local vars")

	if isWindows {
		// Windows ABI: RCX, RDX, R8, R9
		// Shadow space is at [rbp + 16] (return addr + rbp = 16 bytes)
		// But wait, parameters are passed in registers, but caller allocated shadow space for us to save them.
		// We can save them to the shadow space or our local stack.
		// For simplicity, we'll save them to our local stack variables.

		intRegs := []string{"rcx", "rdx", "r8", "r9"}
		for i, param := range params {
			cg.StackOffset -= 8
			dataType := parser.DataTypeDouble.FromSuffix(param)
			cg.ProcVars[param] = VarInfo{Offset: cg.StackOffset, DataType: dataType}
			if i < len(intRegs) {
				if dataType == parser.DataTypeDouble || dataType == parser.DataTypeSingle {
					cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm%d", cg.StackOffset, i))
				} else {
					cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], %s", cg.StackOffset, intRegs[i]))
				}
			} else {
				// 5th+ arg is on stack, above return address and shadow space?
				// Windows stack: [Shadow(32)] [RetAddr] [RBP] [Locals]
				// Caller stack: [Arg5] [Shadow(32)] [RetAddr]
				// So Arg5 is at [rbp + 16 + 32 + (i-4)*8] = [rbp + 48 + ...]
				offset := 48 + (i-4)*8
				cg.Emit(fmt.Sprintf(" mov rax, QWORD PTR [rbp + %d]", offset))
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", cg.StackOffset))
			}
		}
	} else {
		// System V ABI
		// Parameters are passed in registers (System V ABI)
		// Store them in the reserved stack space
		intRegs := []string{"rdi", "rsi", "rdx", "rcx", "r8", "r9"}
		for i, param := range params {
			cg.StackOffset -= 8
			dataType := parser.DataTypeDouble.FromSuffix(param)
			cg.ProcVars[param] = VarInfo{Offset: cg.StackOffset, DataType: dataType}
			if i < len(intRegs) {
				if dataType == parser.DataTypeDouble || dataType == parser.DataTypeSingle {
					cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm%d", cg.StackOffset, i))
				} else {
					cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], %s", cg.StackOffset, intRegs[i]))
				}
			}
		}
	}

	// If function, allocate return value slot
	if isFunction {
		cg.StackOffset -= 8
		dataType := parser.DataTypeDouble.FromSuffix(name)
		cg.ProcVars[name] = VarInfo{Offset: cg.StackOffset, DataType: dataType}
	}
	// Generate body
	for _, s := range body {
		cg.genStmt(s)
	}
	// Return
	if isFunction {
		retInfo := cg.ProcVars[name]
		// For now, return all values via xmm0 (will be type-aware later)
		cg.Emit(fmt.Sprintf(" movsd xmm0, QWORD PTR [rbp + %d]", retInfo.Offset))
		if isWindows && retInfo.DataType.IsInteger() {
			cg.Emit(" movq rax, xmm0") // Move to RAX for integer return
		}
	}
	cg.Emit(" leave")
	cg.Emit(" ret")
	cg.Emit("")
	cg.CurrentProc = nil
	cg.StackOffset = oldStackOffset
}

func (cg *CodeGen) genStmt(stmt parser.Stmt) {
	switch s := stmt.(type) {
	case *parser.LabelStmt:
		cg.EmitLabel(fmt.Sprintf("_line_%d", s.Num))
	case *parser.LetStmt:
		if len(s.Indices) > 0 {
			// Array assignment
			cg.genArrayStore(s.Name, s.Indices, s.Value)
		} else if isStringVar(s.Name) {
			cg.genStringAssign(s.Name, s.Value)
		} else {
			// Evaluate expression and get its type
			exprType := cg.genExpr(s.Value)
			varInfo := cg.GetVarInfo(s.Name)
			// Coerce to target type
			cg.GenCoercion(exprType, varInfo.DataType)
			// Store based on target type
			switch varInfo.DataType {
			case parser.DataTypeInteger:
				cg.Emit(fmt.Sprintf(" mov WORD PTR [rbp + %d], ax", varInfo.Offset))
			case parser.DataTypeLong:
				cg.Emit(fmt.Sprintf(" mov DWORD PTR [rbp + %d], eax", varInfo.Offset))
			case parser.DataTypeSingle:
				cg.Emit(fmt.Sprintf(" movss DWORD PTR [rbp + %d], xmm0", varInfo.Offset))
			case parser.DataTypeDouble:
				cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", varInfo.Offset))
			case parser.DataTypeString:
				// Should be handled by gen_string_assign above
				panic("String assignment should be handled separately")
			}
		}
	case *parser.PrintStmt:
		for _, item := range s.Items {
			switch pi := item.(type) {
			case *parser.ExprPrintItem:
				cg.genPrintExpr(pi.Expr)
			case *parser.TabPrintItem:
				cg.Emit(" mov rdi, 9 # tab")
				cg.Emit(" call _rt_print_char")
			case *parser.EmptyPrintItem:
				// No-op
			}
		}
		if s.Newline {
			cg.Emit(" call _rt_print_newline")
		}
	case *parser.InputStmt:
		if s.Prompt != nil {
			idx := cg.AddStringLiteral(*s.Prompt)
			cg.Emit(fmt.Sprintf(" lea rdi, [rip + _str_%d]", idx))
			cg.Emit(fmt.Sprintf(" mov rsi, %d", len(*s.Prompt)))
			cg.Emit(" call _rt_print_string")
		}
		for _, varName := range s.Vars {
			if isStringVar(varName) {
				cg.Emit(" call _rt_input_string")
				offset := cg.GetVarOffset(varName)
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", offset))
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rdx", offset-8))
			} else {
				cg.Emit(" call _rt_input_number")
				offset := cg.GetVarOffset(varName)
				cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", offset))
			}
		}
	case *parser.LineInputStmt:
		if s.Prompt != nil {
			idx := cg.AddStringLiteral(*s.Prompt)
			cg.Emit(fmt.Sprintf(" lea rdi, [rip + _str_%d]", idx))
			cg.Emit(fmt.Sprintf(" mov rsi, %d", len(*s.Prompt)))
			cg.Emit(" call _rt_print_string")
		}
		cg.Emit(" call _rt_input_string")
		offset := cg.GetVarOffset(s.Var)
		cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", offset))
		cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rdx", offset-8))
	case *parser.IfStmt:
		elseLabel := cg.NewLabel("else")
		endLabel := cg.NewLabel("endif")
		condType := cg.genExpr(s.Condition)
		// Compare with 0 - conditions typically return Long (integer) now
		if condType.IsInteger() {
			cg.Emit(" test eax, eax")
			cg.Emit(fmt.Sprintf(" je %s", elseLabel))
		} else {
			cg.Emit(" xorpd xmm1, xmm1")
			cg.Emit(" ucomisd xmm0, xmm1")
			cg.Emit(fmt.Sprintf(" je %s", elseLabel))
		}
		for _, subStmt := range s.ThenBranch {
			cg.genStmt(subStmt)
		}
		cg.Emit(fmt.Sprintf(" jmp %s", endLabel))
		cg.EmitLabel(elseLabel)
		if s.ElseBranch != nil {
			for _, subStmt := range s.ElseBranch {
				cg.genStmt(subStmt)
			}
		}
		cg.EmitLabel(endLabel)
	case *parser.ForStmt:
		startLabel := cg.NewLabel("for")
		endLabel := cg.NewLabel("endfor")
		varOffset := cg.GetVarOffset(s.Var)
		// Initialize loop variable - coerce to double
		startType := cg.genExpr(s.Start)
		cg.GenCoercion(startType, parser.DataTypeDouble)
		cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", varOffset))
		// Store end value - coerce to double
		cg.StackOffset -= 8
		endOffset := cg.StackOffset
		endType := cg.genExpr(s.End)
		cg.GenCoercion(endType, parser.DataTypeDouble)
		cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", endOffset))
		// Store step value - coerce to double
		cg.StackOffset -= 8
		stepOffset := cg.StackOffset
		if s.Step != nil {
			stepType := cg.genExpr(*s.Step)
			cg.GenCoercion(stepType, parser.DataTypeDouble)
		} else {
			cg.Emit(" mov rax, 0x3FF0000000000000 # 1.0")
			cg.Emit(" movq xmm0, rax")
		}
		cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", stepOffset))
		cg.EmitLabel(startLabel)
		// Check condition (var > end for positive step, var < end for negative)
		cg.Emit(fmt.Sprintf(" movsd xmm0, QWORD PTR [rbp + %d]", varOffset))
		cg.Emit(fmt.Sprintf(" movsd xmm1, QWORD PTR [rbp + %d]", endOffset))
		cg.Emit(fmt.Sprintf(" movsd xmm2, QWORD PTR [rbp + %d]", stepOffset))
		cg.Emit(" xorpd xmm3, xmm3")
		cg.Emit(" ucomisd xmm2, xmm3")
		cg.Emit(fmt.Sprintf(" jb .Lfor_neg_%d", cg.LabelCounter))
		// Positive step: exit if var > end
		cg.Emit(" ucomisd xmm0, xmm1")
		cg.Emit(fmt.Sprintf(" ja %s", endLabel))
		cg.Emit(fmt.Sprintf(" jmp .Lfor_body_%d", cg.LabelCounter))
		// Negative step: exit if var < end
		cg.EmitLabel(fmt.Sprintf(".Lfor_neg_%d", cg.LabelCounter))
		cg.Emit(" ucomisd xmm0, xmm1")
		cg.Emit(fmt.Sprintf(" jb %s", endLabel))
		cg.EmitLabel(fmt.Sprintf(".Lfor_body_%d", cg.LabelCounter))
		cg.LabelCounter++
		// Body
		for _, subStmt := range s.Body {
			cg.genStmt(subStmt)
		}
		// Increment
		cg.Emit(fmt.Sprintf(" movsd xmm0, QWORD PTR [rbp + %d]", varOffset))
		cg.Emit(fmt.Sprintf(" addsd xmm0, QWORD PTR [rbp + %d]", stepOffset))
		cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", varOffset))
		cg.Emit(fmt.Sprintf(" jmp %s", startLabel))
		cg.EmitLabel(endLabel)
	case *parser.WhileStmt:
		startLabel := cg.NewLabel("while")
		endLabel := cg.NewLabel("endwhile")
		cg.EmitLabel(startLabel)
		condType := cg.genExpr(s.Condition)
		if condType.IsInteger() {
			cg.Emit(" test eax, eax")
			cg.Emit(fmt.Sprintf(" je %s", endLabel))
		} else {
			cg.Emit(" xorpd xmm1, xmm1")
			cg.Emit(" ucomisd xmm0, xmm1")
			cg.Emit(fmt.Sprintf(" je %s", endLabel))
		}
		for _, subStmt := range s.Body {
			cg.genStmt(subStmt)
		}
		cg.Emit(fmt.Sprintf(" jmp %s", startLabel))
		cg.EmitLabel(endLabel)
	case *parser.DoLoopStmt:
		startLabel := cg.NewLabel("do")
		endLabel := cg.NewLabel("enddo")
		cg.EmitLabel(startLabel)
		if s.CondAtStart {
			if s.Condition != nil {
				condType := cg.genExpr(*s.Condition)
				if condType.IsInteger() {
					cg.Emit(" test eax, eax")
					if s.IsUntil {
						cg.Emit(fmt.Sprintf(" jne %s", endLabel))
					} else {
						cg.Emit(fmt.Sprintf(" je %s", endLabel))
					}
				} else {
					cg.Emit(" xorpd xmm1, xmm1")
					cg.Emit(" ucomisd xmm0, xmm1")
					if s.IsUntil {
						cg.Emit(fmt.Sprintf(" jne %s", endLabel))
					} else {
						cg.Emit(fmt.Sprintf(" je %s", endLabel))
					}
				}
			}
		}
		for _, subStmt := range s.Body {
			cg.genStmt(subStmt)
		}
		if !s.CondAtStart {
			if s.Condition != nil {
				condType := cg.genExpr(*s.Condition)
				if condType.IsInteger() {
					cg.Emit(" test eax, eax")
					if s.IsUntil {
						cg.Emit(fmt.Sprintf(" je %s", startLabel))
					} else {
						cg.Emit(fmt.Sprintf(" jne %s", startLabel))
					}
				} else {
					cg.Emit(" xorpd xmm1, xmm1")
					cg.Emit(" ucomisd xmm0, xmm1")
					if s.IsUntil {
						cg.Emit(fmt.Sprintf(" je %s", startLabel))
					} else {
						cg.Emit(fmt.Sprintf(" jne %s", startLabel))
					}
				}
			} else {
				cg.Emit(fmt.Sprintf(" jmp %s", startLabel))
			}
		} else {
			cg.Emit(fmt.Sprintf(" jmp %s", startLabel))
		}
		cg.EmitLabel(endLabel)
	case *parser.GotoStmt:
		label := ""
		if s.Target.IsLine {
			label = fmt.Sprintf("_line_%d", s.Target.Line)
		} else {
			label = fmt.Sprintf("_label_%s", s.Target.Label)
		}
		cg.Emit(fmt.Sprintf(" jmp %s", label))
	case *parser.GosubStmt:
		label := ""
		if s.Target.IsLine {
			label = fmt.Sprintf("_line_%d", s.Target.Line)
		} else {
			label = fmt.Sprintf("_label_%s", s.Target.Label)
		}
		retLabel := cg.NewLabel("gosub_ret")
		// Push return address to GOSUB stack
		cg.Emit(fmt.Sprintf(" lea rax, [rip + %s]", retLabel))
		cg.Emit(" mov rdi, QWORD PTR [rip + _gosub_sp]")
		cg.Emit(" sub rdi, 8")
		cg.Emit(" mov QWORD PTR [rdi], rax")
		cg.Emit(" mov QWORD PTR [rip + _gosub_sp], rdi")
		cg.Emit(fmt.Sprintf(" jmp %s", label))
		cg.EmitLabel(retLabel)
	case *parser.ReturnStmt:
		// Pop return address from GOSUB stack and jump
		cg.Emit(" mov rdi, QWORD PTR [rip + _gosub_sp]")
		cg.Emit(" mov rax, QWORD PTR [rdi]")
		cg.Emit(" add rdi, 8")
		cg.Emit(" mov QWORD PTR [rip + _gosub_sp], rdi")
		cg.Emit(" jmp rax")
	case *parser.OnGotoStmt:
		exprType := cg.genExpr(s.Expr)
		// Convert to integer in rax
		if exprType.IsInteger() {
			cg.Emit(" movsxd rax, eax")
		} else {
			cg.Emit(" cvttsd2si rax, xmm0")
		}
		// Create jump table
		for i, target := range s.Targets {
			label := ""
			if target.IsLine {
				label = fmt.Sprintf("_line_%d", target.Line)
			} else {
				label = fmt.Sprintf("_label_%s", target.Label)
			}
			cg.Emit(fmt.Sprintf(" cmp rax, %d", i+1))
			cg.Emit(fmt.Sprintf(" je %s", label))
		}
	case *parser.DimStmt:
		for _, arr := range s.Arrays {
			cg.genDimArray(&arr)
		}
	case *parser.CallStmt:
		cg.genCall(s.Name, s.Args)
	case *parser.ReadStmt:
		for _, varName := range s.Vars {
			if isStringVar(varName) {
				cg.Emit(" call _rt_read_string")
				offset := cg.GetVarOffset(varName)
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", offset))
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rdx", offset-8))
			} else {
				cg.Emit(" call _rt_read_number")
				offset := cg.GetVarOffset(varName)
				cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", offset))
			}
		}
	case *parser.RestoreStmt:
		idx := 0
		if s.Target != nil {
			// TODO: find DATA line index
		}
		cg.Emit(fmt.Sprintf(" mov rdi, %d", idx))
		cg.Emit(" call _rt_restore")
	case *parser.ClsStmt:
		cg.Emit(" call _rt_cls")
	case *parser.SelectCaseStmt:
		endLabel := cg.NewLabel("endselect")
		// Evaluate SELECT expression and save to temp
		exprType := cg.genExpr(s.Expr)
		cg.GenCoercion(exprType, parser.DataTypeDouble)
		cg.StackOffset -= 8
		tempOffset := cg.StackOffset
		cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", tempOffset))
		// Generate code for each case
		for i, c := range s.Cases {
			nextCaseLabel := ""
			if i+1 < len(s.Cases) {
				nextCaseLabel = cg.NewLabel("case")
			} else {
				nextCaseLabel = endLabel
			}
			caseValue, body := c.Value, c.Body
			if caseValue != nil {
				// Evaluate case value and compare
				valType := cg.genExpr(*caseValue)
				cg.GenCoercion(valType, parser.DataTypeDouble)
				cg.Emit(fmt.Sprintf(" movsd xmm1, QWORD PTR [rbp + %d]", tempOffset))
				cg.Emit(" ucomisd xmm0, xmm1")
				cg.Emit(fmt.Sprintf(" jne %s", nextCaseLabel))
			}
			// CASE ELSE (None) falls through without comparison
			// Generate case body
			for _, subStmt := range body {
				cg.genStmt(subStmt)
			}
			// Jump to end (skip remaining cases)
			if i+1 < len(s.Cases) {
				cg.Emit(fmt.Sprintf(" jmp %s", endLabel))
				cg.EmitLabel(nextCaseLabel)
			}
		}
		cg.EmitLabel(endLabel)
	case *parser.EndStmt, *parser.StopStmt:
		cg.Emit(" xor eax, eax")
		cg.Emit(" leave")
		cg.Emit(" ret")
	case *parser.OpenStmt:
		// Generate filename string (ptr in rax, len in rdx)
		cg.genExpr(s.Filename)
		cg.Emit(" mov rdi, rax # filename ptr")
		cg.Emit(" mov rsi, rdx # filename len")
		modeNum := 0
		switch s.Mode {
		case parser.FileModeInput:
			modeNum = 0
		case parser.FileModeOutput:
			modeNum = 1
		case parser.FileModeAppend:
			modeNum = 2
		}
		cg.Emit(fmt.Sprintf(" mov rdx, %d # mode", modeNum))
		cg.Emit(fmt.Sprintf(" mov rcx, %d # file number", s.FileNum))
		cg.Emit(" call _rt_file_open")
	case *parser.CloseStmt:
		cg.Emit(fmt.Sprintf(" mov rdi, %d", s.FileNum))
		cg.Emit(" call _rt_file_close")
	case *parser.PrintFileStmt:
		for _, item := range s.Items {
			switch pi := item.(type) {
			case *parser.ExprPrintItem:
				cg.genPrintExprToFile(pi.Expr, s.FileNum)
			case *parser.TabPrintItem:
				cg.Emit(fmt.Sprintf(" mov rdi, %d", s.FileNum))
				cg.Emit(" mov rsi, 9 # tab")
				cg.Emit(" call _rt_file_print_char")
			case *parser.EmptyPrintItem:
				// No-op
			}
		}
		if s.Newline {
			cg.Emit(fmt.Sprintf(" mov rdi, %d", s.FileNum))
			cg.Emit(" call _rt_file_print_newline")
		}
	case *parser.InputFileStmt:
		for _, varName := range s.Vars {
			if isStringVar(varName) {
				cg.Emit(fmt.Sprintf(" mov rdi, %d", s.FileNum))
				cg.Emit(" call _rt_file_input_string")
				offset := cg.GetVarOffset(varName)
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", offset))
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rdx", offset-8))
			} else {
				cg.Emit(fmt.Sprintf(" mov rdi, %d", s.FileNum))
				cg.Emit(" call _rt_file_input_number")
				offset := cg.GetVarOffset(varName)
				cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", offset))
			}
		}
	}
}

func (cg *CodeGen) genDimArray(arr *parser.ArrayDecl) {
	elemSize := 16
	if !isStringVar(arr.Name) {
		elemSize = 8
	}
	// First, evaluate and store all dimension bounds
	// BASIC DIM A(N) means indices 0..N (N+1 elements), so add 1 to each bound
	var dimOffsets []int32
	for _, dim := range arr.Dimensions {
		dimType := cg.genExpr(dim)
		if dimType.IsInteger() {
			// Value already in eax, sign-extend to rax
			cg.Emit(" movsxd rax, eax")
		} else {
			cg.Emit(" cvttsd2si rax, xmm0")
		}
		cg.Emit(" inc rax") // DIM A(N) has N+1 elements (0 to N)
		cg.StackOffset -= 8
		dimOffsets = append(dimOffsets, cg.StackOffset)
		cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", cg.StackOffset))
	}
	// Calculate total elements: dim0 * dim1 * dim2 * ...
	cg.Emit(fmt.Sprintf(" mov rax, QWORD PTR [rbp + %d]", dimOffsets[0]))
	for _, offset := range dimOffsets[1:] {
		cg.Emit(fmt.Sprintf(" imul rax, QWORD PTR [rbp + %d]", offset))
	}
	// Allocate: total_elements * elem_size
	cg.Emit(fmt.Sprintf(" imul rdi, rax, %d", elemSize))
	cg.Emit(fmt.Sprintf(" call %smalloc", prefix))
	// Store array pointer
	cg.StackOffset -= 8
	ptrOffset := cg.StackOffset
	cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", ptrOffset))
	// Record array info
	cg.Arrays[arr.Name] = ArrayInfo{PtrOffset: ptrOffset, DimOffsets: dimOffsets}
}

func (cg *CodeGen) genArrayLoad(name string, indices []parser.Expr) {
	arrInfo, ok := cg.Arrays[name]
	if !ok {
		panic("Array not declared")
	}
	ptrOffset := arrInfo.PtrOffset
	dimOffsets := arrInfo.DimOffsets
	elemSize := 16
	if !isStringVar(name) {
		elemSize = 8
	}
	// Calculate linear index using row-major order:
	// For A(i, j, k): linear = ((i * dim1) + j) * dim2 + k
	// Start with first index
	idxType := cg.genExpr(indices[0])
	if idxType.IsInteger() {
		// Already in eax, sign-extend to rax
		cg.Emit(" movsxd rax, eax")
	} else {
		cg.Emit(" cvttsd2si rax, xmm0")
	}
	// For each subsequent index, multiply by dimension bound and add
	for i, idxExpr := range indices[1:] {
		// Save current accumulated index - use 16 bytes for alignment
		cg.Emit(" sub rsp, 16")
		cg.Emit(" mov QWORD PTR [rsp], rax")
		// Evaluate next index
		idxType = cg.genExpr(idxExpr)
		if idxType.IsInteger() {
			cg.Emit(" movsxd rcx, eax")
		} else {
			cg.Emit(" cvttsd2si rcx, xmm0")
		}
		cg.Emit(" mov rax, QWORD PTR [rsp]")
		cg.Emit(" add rsp, 16")
		// rax = rax * dim[i] + indices[i]
		cg.Emit(fmt.Sprintf(" imul rax, QWORD PTR [rbp + %d]", dimOffsets[i+1]))
		cg.Emit(" add rax, rcx")
	}
	// Multiply by element size and add to base pointer
	cg.Emit(fmt.Sprintf(" imul rax, %d", elemSize))
	cg.Emit(fmt.Sprintf(" add rax, QWORD PTR [rbp + %d]", ptrOffset))
	// Load value from computed address
	if isStringVar(name) {
		cg.Emit(" mov rcx, rax")
		cg.Emit(" mov rax, QWORD PTR [rcx]")
		cg.Emit(" mov rdx, QWORD PTR [rcx + 8]")
	} else {
		cg.Emit(" movsd xmm0, QWORD PTR [rax]")
	}
}

func (cg *CodeGen) genArrayStore(name string, indices []parser.Expr, value parser.Expr) {
	arrInfo, ok := cg.Arrays[name]
	if !ok {
		panic("Array not declared")
	}
	ptrOffset := arrInfo.PtrOffset
	dimOffsets := arrInfo.DimOffsets
	elemSize := 16
	if !isStringVar(name) {
		elemSize = 8
	}
	// Calculate linear index using row-major order (same as gen_array_load)
	idxType := cg.genExpr(indices[0])
	if idxType.IsInteger() {
		cg.Emit(" movsxd rax, eax")
	} else {
		cg.Emit(" cvttsd2si rax, xmm0")
	}
	for i, idxExpr := range indices[1:] {
		// Save current accumulated index - use 16 bytes for alignment
		cg.Emit(" sub rsp, 16")
		cg.Emit(" mov QWORD PTR [rsp], rax")
		idxType = cg.genExpr(idxExpr)
		if idxType.IsInteger() {
			cg.Emit(" movsxd rcx, eax")
		} else {
			cg.Emit(" cvttsd2si rcx, xmm0")
		}
		cg.Emit(" mov rax, QWORD PTR [rsp]")
		cg.Emit(" add rsp, 16")
		cg.Emit(fmt.Sprintf(" imul rax, QWORD PTR [rbp + %d]", dimOffsets[i+1]))
		cg.Emit(" add rax, rcx")
	}
	// Compute final address and save it - use 16 bytes for alignment
	cg.Emit(fmt.Sprintf(" imul rax, %d", elemSize))
	cg.Emit(fmt.Sprintf(" add rax, QWORD PTR [rbp + %d]", ptrOffset))
	cg.Emit(" sub rsp, 16")
	cg.Emit(" mov QWORD PTR [rsp], rax") // save address
	// Evaluate value
	valType := cg.genExpr(value)
	// Store value at computed address
	cg.Emit(" mov rcx, QWORD PTR [rsp]")
	cg.Emit(" add rsp, 16")
	if isStringVar(name) {
		cg.Emit(" mov QWORD PTR [rcx], rax")
		cg.Emit(" mov QWORD PTR [rcx + 8], rdx")
	} else {
		// Coerce to double for array storage
		cg.GenCoercion(valType, parser.DataTypeDouble)
		cg.Emit(" movsd QWORD PTR [rcx], xmm0")
	}
}

func (cg *CodeGen) genStringAssign(name string, value parser.Expr) {
	cg.genExpr(value)
	offset := cg.GetVarOffset(name)
	// For strings, also allocate space for length
	cg.StackOffset -= 8 // extra space for length
	cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", offset))
	cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rdx", offset-8))
}
