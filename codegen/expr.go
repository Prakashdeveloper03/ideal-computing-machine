package codegen

import (
	"fmt"
	"math"
	"strings"

	"x64go/parser"
)

// Simple math functions: BASIC name -> libc function name
var libcMathFns = map[string]string{
	"SIN": "sin",
	"COS": "cos",
	"TAN": "tan",
	"ATN": "atan",
	"EXP": "exp",
	"LOG": "log",
}

// Inline math functions: BASIC name -> x86-64 instruction
var inlineMathFns = map[string]string{
	"SQR": "sqrtsd xmm0, xmm0",
	"INT": "roundsd xmm0, xmm0, 1",
	"FIX": "roundsd xmm0, xmm0, 3",
}

// Emit type-specific instruction for binary operations
func (cg *CodeGen) EmitTyped(workType parser.DataType, intInstr, singleInstr, doubleInstr string) {
	switch workType {
	case parser.DataTypeInteger, parser.DataTypeLong:
		cg.Emit(intInstr)
	case parser.DataTypeSingle:
		cg.Emit(singleInstr)
	default:
		cg.Emit(doubleInstr)
	}
}

// Convert float operands to integers (truncate). Used for IntDiv, Mod, logical ops.
func (cg *CodeGen) EmitCvtFloatToInt(workType parser.DataType) {
	if !workType.IsInteger() {
		cg.EmitTyped(workType, "", " cvttss2si eax, xmm0", " cvttsd2si eax, xmm0")
		cg.EmitTyped(workType, "", " cvttss2si ecx, xmm1", " cvttsd2si ecx, xmm1")
	}
}

// Convert integer/single operands to double. Used for Div, Pow.
func (cg *CodeGen) EmitCvtToDouble(workType parser.DataType) {
	switch workType {
	case parser.DataTypeInteger, parser.DataTypeLong:
		cg.Emit(" cvtsi2sd xmm0, eax")
		cg.Emit(" cvtsi2sd xmm1, ecx")
	case parser.DataTypeSingle:
		cg.Emit(" cvtss2sd xmm0, xmm0")
		cg.Emit(" cvtss2sd xmm1, xmm1")
	}
}

// Determine the result type of an expression
func (cg *CodeGen) ExprType(expr parser.Expr) parser.DataType {
	switch e := expr.(type) {
	case *parser.LiteralExpr:
		return e.Value.Type
	case *parser.VariableExpr:
		return parser.DataTypeDouble.FromSuffix(e.Name)
	case *parser.ArrayAccessExpr:
		return parser.DataTypeDouble.FromSuffix(e.Name)
	case *parser.FnCallExpr:
		return cg.FnReturnType(e.Name)
	case *parser.UnaryExpr:
		return cg.ExprType(e.Operand)
	case *parser.BinaryExpr:
		lt := cg.ExprType(e.Left)
		rt := cg.ExprType(e.Right)
		return cg.PromoteTypes(lt, rt, e.Op)
	}
	panic("Unknown expr type")
}

// Get the return type of a function (built-in or user-defined)
func (cg *CodeGen) FnReturnType(name string) parser.DataType {
	upper := strings.ToUpper(name)
	if strings.HasSuffix(upper, "$") {
		return parser.DataTypeString
	}
	switch upper {
	case "LEN", "ASC", "INSTR", "CINT", "CLNG":
		return parser.DataTypeLong
	default:
		return parser.DataTypeDouble.FromSuffix(name)
	}
}

// Promote two types to a common type for binary operations
func (cg *CodeGen) PromoteTypes(left, right parser.DataType, op parser.BinaryOp) parser.DataType {
	// Comparison operators always return Integer (0 or -1 for boolean)
	if op == parser.BinaryOpEq || op == parser.BinaryOpNe || op == parser.BinaryOpLt || op == parser.BinaryOpGt || op == parser.BinaryOpLe || op == parser.BinaryOpGe {
		return parser.DataTypeLong // Boolean result as Long
	}
	// Division (/) always produces Double per GW-BASIC
	if op == parser.BinaryOpDiv {
		return parser.DataTypeDouble
	}
	// Integer division (\) always produces Long
	if op == parser.BinaryOpIntDiv {
		return parser.DataTypeLong
	}
	// MOD produces integer type
	if op == parser.BinaryOpMod {
		return parser.DataTypeLong
	}
	// Power (^) always produces Double (uses libm pow())
	if op == parser.BinaryOpPow {
		return parser.DataTypeDouble
	}
	// String concatenation
	if left == parser.DataTypeString && right == parser.DataTypeString {
		return parser.DataTypeString
	}
	// Numeric promotion: Integer < Long < Single < Double
	switch {
	case left == parser.DataTypeDouble || right == parser.DataTypeDouble:
		return parser.DataTypeDouble
	case left == parser.DataTypeSingle || right == parser.DataTypeSingle:
		return parser.DataTypeSingle
	case left == parser.DataTypeLong || right == parser.DataTypeLong:
		return parser.DataTypeLong
	default:
		return parser.DataTypeInteger
	}
}

// Generate code to coerce a value from one type to another.
// Convention: integers in eax, floats in xmm0
func (cg *CodeGen) GenCoercion(from, to parser.DataType) {
	if from == to {
		return
	}
	switch from {
	case parser.DataTypeInteger:
		switch to {
		case parser.DataTypeLong:
			cg.Emit(" movsx eax, ax") // sign-extend 16-bit to 32-bit
		case parser.DataTypeSingle:
			cg.Emit(" cvtsi2ss xmm0, eax")
		case parser.DataTypeDouble:
			cg.Emit(" cvtsi2sd xmm0, eax")
		}
	case parser.DataTypeLong:
		switch to {
		case parser.DataTypeInteger:
			// No-op in eax, value is truncated when stored
		case parser.DataTypeSingle:
			cg.Emit(" cvtsi2ss xmm0, eax")
		case parser.DataTypeDouble:
			cg.Emit(" cvtsi2sd xmm0, eax")
		}
	case parser.DataTypeSingle:
		switch to {
		case parser.DataTypeDouble:
			cg.Emit(" cvtss2sd xmm0, xmm0")
		case parser.DataTypeInteger, parser.DataTypeLong:
			cg.Emit(" cvttss2si eax, xmm0")
		}
	case parser.DataTypeDouble:
		switch to {
		case parser.DataTypeSingle:
			cg.Emit(" cvtsd2ss xmm0, xmm0")
		case parser.DataTypeInteger, parser.DataTypeLong:
			cg.Emit(" cvttsd2si eax, xmm0")
		}
	}
	// String conversions are not supported implicitly
	if from == parser.DataTypeString || to == parser.DataTypeString {
		panic("Cannot implicitly convert to/from String")
	}
}

// Generate code for an expression.
// Returns the DataType of the result.
// Convention: integers in eax, floats in xmm0, strings in rax(ptr)/rdx(len)
func (cg *CodeGen) genExpr(expr parser.Expr) parser.DataType {
	switch e := expr.(type) {
	case *parser.LiteralExpr:
		switch e.Value.Type {
		case parser.DataTypeLong:
			// Load as integer into eax
			cg.Emit(fmt.Sprintf(" mov eax, %d", e.Value.IntVal))
			return parser.DataTypeLong
		case parser.DataTypeDouble:
			// Load as double into xmm0
			bits := e.Value.FloatVal
			cg.Emit(fmt.Sprintf(" mov rax, 0x%X", math.Float64bits(bits)))
			cg.Emit(" movq xmm0, rax")
			return parser.DataTypeDouble
		case parser.DataTypeString:
			idx := cg.AddStringLiteral(e.Value.StringVal)
			cg.Emit(fmt.Sprintf(" lea rax, [rip + _str_%d]", idx))
			cg.Emit(fmt.Sprintf(" mov rdx, %d", len(e.Value.StringVal)))
			return parser.DataTypeString
		}
		return parser.DataTypeDouble // Should not happen
	case *parser.VariableExpr:
		info := cg.GetVarInfo(e.Name)
		switch info.DataType {
		case parser.DataTypeInteger:
			cg.Emit(fmt.Sprintf(" movsx eax, WORD PTR [rbp + %d]", info.Offset))
		case parser.DataTypeLong:
			cg.Emit(fmt.Sprintf(" mov eax, DWORD PTR [rbp + %d]", info.Offset))
		case parser.DataTypeSingle:
			cg.Emit(fmt.Sprintf(" movss xmm0, DWORD PTR [rbp + %d]", info.Offset))
		case parser.DataTypeDouble:
			cg.Emit(fmt.Sprintf(" movsd xmm0, QWORD PTR [rbp + %d]", info.Offset))
		case parser.DataTypeString:
			cg.Emit(fmt.Sprintf(" mov rax, QWORD PTR [rbp + %d]", info.Offset))
			cg.Emit(fmt.Sprintf(" mov rdx, QWORD PTR [rbp + %d]", info.Offset-8))
		}
		return info.DataType
	case *parser.ArrayAccessExpr:
		cg.genArrayLoad(e.Name, e.Indices)
		return parser.DataTypeDouble.FromSuffix(e.Name)
	case *parser.UnaryExpr:
		operandType := cg.genExpr(e.Operand)
		switch e.Op {
		case parser.UnaryOpNeg:
			if operandType.IsInteger() {
				cg.Emit(" neg eax")
				return operandType
			} else {
				// Negate float by XORing sign bit
				if operandType == parser.DataTypeSingle {
					cg.Emit(" mov eax, 0x80000000")
					cg.Emit(" movd xmm1, eax")
					cg.Emit(" xorps xmm0, xmm1")
				} else {
					cg.Emit(" mov rax, 0x8000000000000000")
					cg.Emit(" movq xmm1, rax")
					cg.Emit(" xorpd xmm0, xmm1")
				}
				return operandType
			}
		case parser.UnaryOpNot:
			// NOT: if 0 then -1, else 0 - result is always Long
			if operandType.IsInteger() {
				cg.Emit(" test eax, eax")
			} else if operandType == parser.DataTypeSingle {
				cg.Emit(" xorps xmm1, xmm1")
				cg.Emit(" ucomiss xmm0, xmm1")
			} else {
				cg.Emit(" xorpd xmm1, xmm1")
				cg.Emit(" ucomisd xmm0, xmm1")
			}
			cg.Emit(" sete al")
			cg.Emit(" movzx eax, al")
			cg.Emit(" neg eax")
			return parser.DataTypeLong
		}
	case *parser.BinaryExpr:
		return cg.genBinaryExpr(e.Op, e.Left, e.Right)
	case *parser.FnCallExpr:
		cg.genFnCall(e.Name, e.Args)
		return cg.FnReturnType(e.Name)
	}
	panic("Unknown expr type")
}

// Generate code for a binary expression
func (cg *CodeGen) genBinaryExpr(op parser.BinaryOp, left, right parser.Expr) parser.DataType {
	resultType := cg.PromoteTypes(cg.ExprType(left), cg.ExprType(right), op)
	// Handle string concatenation specially
	if resultType == parser.DataTypeString && op == parser.BinaryOpAdd {
		// Evaluate left string (ptr in rax, len in rdx)
		cg.genExpr(left)
		// Save left string on stack (ptr, len)
		cg.Emit(" push rdx") // left len
		cg.Emit(" push rax") // left ptr
		// Evaluate right string (ptr in rax, len in rdx)
		cg.genExpr(right)
		// Now: right ptr in rax, right len in rdx
		// Stack: left ptr, left len
		// Call runtime string concat: rt_strcat(left_ptr, left_len, right_ptr, right_len)
		cg.Emit(" mov rcx, rdx") // right len -> rcx (4th arg)
		cg.Emit(" mov rdx, rax") // right ptr -> rdx (3rd arg)
		cg.Emit(" pop rdi")      // left ptr -> rdi (1st arg)
		cg.Emit(" pop rsi")      // left len -> rsi (2nd arg)
		cg.Emit(" call _rt_strcat")
		// Result: ptr in rax, len in rdx
		return parser.DataTypeString
	}
	// For comparison/logical ops, we'll work in the promoted type but return Long
	workType := resultType
	if op == parser.BinaryOpEq || op == parser.BinaryOpNe || op == parser.BinaryOpLt || op == parser.BinaryOpGt || op == parser.BinaryOpLe || op == parser.BinaryOpGe || op == parser.BinaryOpAnd || op == parser.BinaryOpOr || op == parser.BinaryOpXor {
		workType = cg.PromoteTypes(cg.ExprType(left), cg.ExprType(right), parser.BinaryOpAdd)
	}
	// Evaluate left operand and coerce to work type
	leftType := cg.genExpr(left)
	cg.GenCoercion(leftType, workType)
	// Save left result - use 16 bytes to maintain 16-byte stack alignment
	// This ensures any function calls while evaluating right operand have aligned stack
	cg.Emit(" sub rsp, 16")
	if workType.IsInteger() {
		cg.Emit(" mov QWORD PTR [rsp], rax")
	} else if workType == parser.DataTypeSingle {
		cg.Emit(" movss DWORD PTR [rsp], xmm0")
	} else {
		cg.Emit(" movsd QWORD PTR [rsp], xmm0")
	}
	// Evaluate right operand and coerce to work type
	rightType := cg.genExpr(right)
	cg.GenCoercion(rightType, workType)
	// Move right to secondary register/location and restore left
	if workType.IsInteger() {
		cg.Emit(" mov ecx, eax")             // right in ecx
		cg.Emit(" mov rax, QWORD PTR [rsp]") // left in rax
	} else if workType == parser.DataTypeSingle {
		cg.Emit(" movss xmm1, xmm0")            // right in xmm1
		cg.Emit(" movss xmm0, DWORD PTR [rsp]") // left in xmm0
	} else {
		cg.Emit(" movsd xmm1, xmm0")            // right in xmm1
		cg.Emit(" movsd xmm0, QWORD PTR [rsp]") // left in xmm0
	}
	cg.Emit(" add rsp, 16")
	// Generate operation
	switch op {
	case parser.BinaryOpAdd:
		cg.EmitTyped(workType, " add eax, ecx", " addss xmm0, xmm1", " addsd xmm0, xmm1")
	case parser.BinaryOpSub:
		cg.EmitTyped(workType, " sub eax, ecx", " subss xmm0, xmm1", " subsd xmm0, xmm1")
	case parser.BinaryOpMul:
		cg.EmitTyped(workType, " imul eax, ecx", " mulss xmm0, xmm1", " mulsd xmm0, xmm1")
	case parser.BinaryOpDiv:
		cg.EmitCvtToDouble(workType)
		cg.Emit(" divsd xmm0, xmm1")
	case parser.BinaryOpIntDiv:
		cg.EmitCvtFloatToInt(workType)
		cg.Emit(" cdq")
		cg.Emit(" idiv ecx")
	case parser.BinaryOpMod:
		cg.EmitCvtFloatToInt(workType)
		cg.Emit(" cdq")
		cg.Emit(" idiv ecx")
		cg.Emit(" mov eax, edx")
	case parser.BinaryOpPow:
		cg.EmitCvtToDouble(workType)
		cg.Emit(fmt.Sprintf(" call %spow", prefix))
	case parser.BinaryOpEq, parser.BinaryOpNe, parser.BinaryOpLt, parser.BinaryOpGt, parser.BinaryOpLe, parser.BinaryOpGe:
		// (signed_setcc, unsigned_setcc) - signed for integers, unsigned for floats
		var signed, unsigned string
		switch op {
		case parser.BinaryOpEq:
			signed, unsigned = "sete", "sete"
		case parser.BinaryOpNe:
			signed, unsigned = "setne", "setne"
		case parser.BinaryOpLt:
			signed, unsigned = "setl", "setb"
		case parser.BinaryOpGt:
			signed, unsigned = "setg", "seta"
		case parser.BinaryOpLe:
			signed, unsigned = "setle", "setbe"
		case parser.BinaryOpGe:
			signed, unsigned = "setge", "setae"
		}
		cg.EmitTyped(workType, " cmp eax, ecx", " ucomiss xmm0, xmm1", " ucomisd xmm0, xmm1")
		setcc := signed
		if !workType.IsInteger() {
			setcc = unsigned
		}
		cg.Emit(fmt.Sprintf(" %s al", setcc))
		cg.Emit(" movzx eax, al")
		cg.Emit(" neg eax")
	case parser.BinaryOpAnd, parser.BinaryOpOr, parser.BinaryOpXor:
		cg.EmitCvtFloatToInt(workType)
		instr := ""
		switch op {
		case parser.BinaryOpAnd:
			instr = "and"
		case parser.BinaryOpOr:
			instr = "or"
		case parser.BinaryOpXor:
			instr = "xor"
		}
		cg.Emit(fmt.Sprintf(" %s eax, ecx", instr))
	}
	return resultType
}

func (cg *CodeGen) genPrintExpr(expr parser.Expr) {
	// Check the expression type first
	expectedType := cg.ExprType(expr)
	if expectedType == parser.DataTypeString {
		// String expression - evaluate and print as string
		// genExpr for strings puts ptr in rax, len in rdx
		cg.genExpr(expr)
		if isWindows {
			cg.Emit(" mov rcx, rax") // ptr -> rcx
			cg.Emit(" mov rdx, rdx") // len -> rdx
			cg.Emit(" sub rsp, 32")
			cg.Emit(" call _rt_print_string")
			cg.Emit(" add rsp, 32")
		} else {
			cg.Emit(" mov rdi, rax")
			cg.Emit(" mov rsi, rdx")
			cg.Emit(" call _rt_print_string")
		}
	} else {
		// Numeric expression - evaluate and convert to double for printing
		exprType := cg.genExpr(expr)
		cg.GenCoercion(exprType, parser.DataTypeDouble)
		if isWindows {
			// xmm0 is already set
			cg.Emit(" sub rsp, 32")
			cg.Emit(" call _rt_print_float")
			cg.Emit(" add rsp, 32")
		} else {
			cg.Emit(" call _rt_print_float")
		}
	}
}

func (cg *CodeGen) genPrintExprToFile(expr parser.Expr, fileNum int32) {
	// Check the expression type first
	expectedType := cg.ExprType(expr)
	if expectedType == parser.DataTypeString {
		// String expression - evaluate and print as string
		// genExpr for strings puts ptr in rax, len in rdx
		cg.genExpr(expr)
		cg.Emit(fmt.Sprintf(" mov rdi, %d", fileNum))
		cg.Emit(" mov rsi, rax")
		cg.Emit(" mov rdx, rdx") // rdx already has length
		cg.Emit(" call _rt_file_print_string")
	} else {
		// Numeric expression - evaluate and convert to double for printing
		exprType := cg.genExpr(expr)
		cg.GenCoercion(exprType, parser.DataTypeDouble)
		cg.Emit(fmt.Sprintf(" mov rdi, %d", fileNum))
		cg.Emit(" call _rt_file_print_float")
	}
}

func (cg *CodeGen) genFnCall(name string, args []parser.Expr) {
	upperName := strings.ToUpper(name)
	// Table-driven: libc math functions (SIN, COS, TAN, ATN, EXP, LOG)
	if libcFn, ok := libcMathFns[upperName]; ok {
		argType := cg.genExpr(args[0])
		cg.GenCoercion(argType, parser.DataTypeDouble)
		cg.Emit(fmt.Sprintf(" call %s%s", prefix, libcFn))
		return
	}
	// Table-driven: inline math functions (SQR, INT, FIX)
	if instr, ok := inlineMathFns[upperName]; ok {
		argType := cg.genExpr(args[0])
		cg.GenCoercion(argType, parser.DataTypeDouble)
		cg.Emit(fmt.Sprintf(" %s", instr))
		return
	}
	// Complex built-in functions
	switch upperName {
	case "ABS":
		argType := cg.genExpr(args[0])
		cg.GenCoercion(argType, parser.DataTypeDouble)
		cg.Emit(" mov rax, 0x7FFFFFFFFFFFFFFF")
		cg.Emit(" movq xmm1, rax")
		cg.Emit(" andpd xmm0, xmm1")
	case "SGN":
		argType := cg.genExpr(args[0])
		cg.GenCoercion(argType, parser.DataTypeDouble)
		cg.Emit(" xorpd xmm1, xmm1")
		cg.Emit(" ucomisd xmm0, xmm1")
		cg.Emit(" seta al")
		cg.Emit(" movzx eax, al")
		cg.Emit(" setb cl")
		cg.Emit(" movzx ecx, cl")
		cg.Emit(" sub eax, ecx")
		cg.Emit(" cvtsi2sd xmm0, eax")
	case "RND":
		if len(args) > 0 {
			argType := cg.genExpr(args[0])
			cg.GenCoercion(argType, parser.DataTypeDouble)
		}
		cg.Emit(" call _rt_rnd")
	case "LEN":
		cg.genExpr(args[0])
		// String length is in rdx after genExpr
		cg.Emit(" mov eax, edx") // LEN returns Long (integer)
	case "LEFT$":
		cg.genExpr(args[0]) // string: rax=ptr, rdx=len
		if isWindows {
			cg.Emit(" mov rcx, rax")
			// rdx is already len
		} else {
			cg.Emit(" mov rdi, rax")
			cg.Emit(" mov rsi, rdx")
		}
		countType := cg.genExpr(args[1]) // count
		if countType.IsInteger() {
			if isWindows {
				cg.Emit(" movsxd r8, eax")
			} else {
				cg.Emit(" movsxd rdx, eax")
			}
		} else {
			if isWindows {
				cg.Emit(" cvttsd2si r8, xmm0")
			} else {
				cg.Emit(" cvttsd2si rdx, xmm0")
			}
		}
		cg.Emit(" call _rt_left")
	case "RIGHT$":
		cg.genExpr(args[0])
		if isWindows {
			cg.Emit(" mov rcx, rax")
			// rdx is already len
		} else {
			cg.Emit(" mov rdi, rax")
			cg.Emit(" mov rsi, rdx")
		}
		countType := cg.genExpr(args[1])
		if countType.IsInteger() {
			if isWindows {
				cg.Emit(" movsxd r8, eax")
			} else {
				cg.Emit(" movsxd rdx, eax")
			}
		} else {
			if isWindows {
				cg.Emit(" cvttsd2si r8, xmm0")
			} else {
				cg.Emit(" cvttsd2si rdx, xmm0")
			}
		}
		cg.Emit(" call _rt_right")
	case "MID$":
		cg.genExpr(args[0])
		if isWindows {
			cg.Emit(" mov rcx, rax")
			// rdx is already len
		} else {
			cg.Emit(" mov rdi, rax")
			cg.Emit(" mov rsi, rdx")
		}
		posType := cg.genExpr(args[1])
		if posType.IsInteger() {
			if isWindows {
				cg.Emit(" movsxd r8, eax")
			} else {
				cg.Emit(" movsxd rdx, eax")
			}
		} else {
			if isWindows {
				cg.Emit(" cvttsd2si r8, xmm0")
			} else {
				cg.Emit(" cvttsd2si rdx, xmm0")
			}
		}
		if len(args) > 2 {
			lenType := cg.genExpr(args[2])
			if lenType.IsInteger() {
				if isWindows {
					cg.Emit(" movsxd r9, eax")
				} else {
					cg.Emit(" movsxd rcx, eax")
				}
			} else {
				if isWindows {
					cg.Emit(" cvttsd2si r9, xmm0")
				} else {
					cg.Emit(" cvttsd2si rcx, xmm0")
				}
			}
		} else {
			if isWindows {
				cg.Emit(" mov r9, -1")
			} else {
				cg.Emit(" mov rcx, -1") // rest of string
			}
		}
		cg.Emit(" call _rt_mid")
	case "INSTR":
		// INSTR([start,] haystack$, needle$)
		var startArg *parser.Expr
		var hayArg, needleArg parser.Expr
		if len(args) == 3 {
			startArg = &args[0]
			hayArg = args[1]
			needleArg = args[2]
		} else {
			startArg = nil
			hayArg = args[0]
			needleArg = args[1]
		}
		if startArg != nil {
			startType := cg.genExpr(*startArg)
			if isWindows {
				// Windows: start is 5th arg, passed on stack [rsp+32] (shadow space is 32)
				// Wait, caller allocates shadow space.
				// We need to push it?
				// _rt_instr expects [rbp+48].
				// This means it expects it to be pushed BEFORE the call.
				// But we are generating code inline.
				// We should push it to stack?
				// If we push it, RSP changes.
				// Let's store it in a register and push it later?
				// Or just push it now.
				if startType.IsInteger() {
					cg.Emit(" movsxd rax, eax")
				} else {
					cg.Emit(" cvttsd2si rax, xmm0")
				}
				cg.Emit(" push rax") // Save start on stack
			} else {
				if startType.IsInteger() {
					cg.Emit(" movsxd r8, eax")
				} else {
					cg.Emit(" cvttsd2si r8, xmm0")
				}
			}
		} else {
			if isWindows {
				cg.Emit(" push 1") // Default start = 1
			} else {
				cg.Emit(" mov r8, 1")
			}
		}
		cg.genExpr(hayArg)
		if isWindows {
			cg.Emit(" mov rcx, rax")
			// rdx is len
		} else {
			cg.Emit(" mov rdi, rax")
			cg.Emit(" mov rsi, rdx")
		}
		cg.genExpr(needleArg)
		// rax = needle ptr, rdx = needle len
		if isWindows {
			cg.Emit(" mov r8, rax") // needle ptr
			cg.Emit(" mov r9, rdx") // needle len

			// Allocate shadow space (32)
			cg.Emit(" sub rsp, 32")
			cg.Emit(" call _rt_instr")
			// Cleanup shadow (32) + pushed arg (8)
			cg.Emit(" add rsp, 40")
		} else {
			// Need: rdx = needle ptr, rcx = needle len
			cg.Emit(" mov rcx, rdx") // save needle len first
			cg.Emit(" mov rdx, rax") // then set needle ptr
			cg.Emit(" call _rt_instr")
		}
		// Result is in rax, move to eax for Long return type
		cg.Emit(" mov eax, eax") // zero-extend/truncate to 32-bit
	case "ASC":
		cg.genExpr(args[0])
		cg.Emit(" movzx eax, BYTE PTR [rax]")
		// ASC returns integer in eax (Long type)
	case "CHR$":
		argType := cg.genExpr(args[0])
		if argType.IsInteger() {
			if isWindows {
				cg.Emit(" movsxd rcx, eax")
			} else {
				cg.Emit(" movsxd rdi, eax")
			}
		} else {
			if isWindows {
				cg.Emit(" cvttsd2si rcx, xmm0")
			} else {
				cg.Emit(" cvttsd2si rdi, xmm0")
			}
		}
		cg.Emit(" call _rt_chr")
	case "VAL":
		cg.genExpr(args[0])
		if isWindows {
			cg.Emit(" mov rcx, rax")
			// rdx is len
		} else {
			cg.Emit(" mov rdi, rax")
			cg.Emit(" mov rsi, rdx")
		}
		cg.Emit(" call _rt_val")
	case "STR$":
		argType := cg.genExpr(args[0])
		// STR$ expects double in xmm0
		cg.GenCoercion(argType, parser.DataTypeDouble)
		cg.Emit(" call _rt_str")
	case "CINT", "CLNG":
		argType := cg.genExpr(args[0])
		// Convert to integer with rounding - result in eax
		// BASIC CINT/CLNG round to nearest integer (not truncate)
		if !argType.IsInteger() {
			// Coerce to Double first (handles Single -> Double conversion)
			cg.GenCoercion(argType, parser.DataTypeDouble)
			// Use cvtsd2si which rounds using MXCSR mode (default: round-to-nearest)
			cg.Emit(" cvtsd2si eax, xmm0")
		}
		// Result is integer (Long) in eax
	case "CSNG", "CDBL":
		argType := cg.genExpr(args[0])
		// Convert to double
		cg.GenCoercion(argType, parser.DataTypeDouble)
	case "TIMER":
		cg.Emit(" call _rt_timer")
	default:
		// User-defined function or array access
		upper := strings.ToUpper(name)
		if _, ok := cg.Arrays[upper]; ok || strings.HasSuffix(upper, "$") {
			// Array access
			cg.genArrayLoad(upper, args)
		} else {
			// User function call
			cg.genCall(name, args)
		}
	}
}

func (cg *CodeGen) genCall(name string, args []parser.Expr) {
	if isWindows {
		// Windows ABI: RCX, RDX, R8, R9, then stack
		intRegs := []string{"rcx", "rdx", "r8", "r9"}

		// Save current xmm0 if we'll use it for args
		if len(args) > 0 {
			cg.Emit(" sub rsp, 16")
			cg.Emit(" movsd QWORD PTR [rsp], xmm0")
		}

		numArgs := 0
		for _, arg := range args {
			if cg.ExprType(arg) == parser.DataTypeString {
				numArgs += 2
			} else {
				numArgs += 1
			}
		}

		// Evaluate args and store in temporary vars (allocated in stack frame)
		tempOffsets := make([]int32, numArgs)
		currentArg := 0
		argIsFloat := make([]bool, numArgs)

		for _, arg := range args {
			argType := cg.genExpr(arg)
			if argType == parser.DataTypeString {
				// Store len
				cg.StackOffset -= 8
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rdx", cg.StackOffset))
				tempOffsets[currentArg+1] = cg.StackOffset
				// Store ptr
				cg.StackOffset -= 8
				cg.Emit(fmt.Sprintf(" mov QWORD PTR [rbp + %d], rax", cg.StackOffset))
				tempOffsets[currentArg] = cg.StackOffset

				argIsFloat[currentArg] = false
				argIsFloat[currentArg+1] = false
				currentArg += 2
			} else {
				cg.GenCoercion(argType, parser.DataTypeDouble)
				cg.StackOffset -= 8
				cg.Emit(fmt.Sprintf(" movsd QWORD PTR [rbp + %d], xmm0", cg.StackOffset))
				tempOffsets[currentArg] = cg.StackOffset
				argIsFloat[currentArg] = true
				currentArg++
			}
		}

		// Now push in reverse order (ArgN ... Arg1)
		for i := numArgs - 1; i >= 0; i-- {
			if argIsFloat[i] {
				cg.Emit(fmt.Sprintf(" movsd xmm0, QWORD PTR [rbp + %d]", tempOffsets[i]))
				cg.Emit(" sub rsp, 8")
				cg.Emit(" movsd QWORD PTR [rsp], xmm0")
			} else {
				cg.Emit(fmt.Sprintf(" mov rax, QWORD PTR [rbp + %d]", tempOffsets[i]))
				cg.Emit(" push rax")
			}
		}

		// Now Stack Top is Arg1.
		// Pop first 4 into regs.
		for i := 0; i < numArgs && i < 4; i++ {
			if argIsFloat[i] {
				cg.Emit(fmt.Sprintf(" movsd xmm%d, QWORD PTR [rsp]", i))
				cg.Emit(" add rsp, 8")
			} else {
				cg.Emit(fmt.Sprintf(" pop %s", intRegs[i]))
			}
		}

		// Allocate shadow space
		cg.Emit(" sub rsp, 32")

		// Call
		cg.Emit(fmt.Sprintf(" call _proc_%s", name))

		// Cleanup
		// Remove shadow space (32) + remaining args ((numArgs-4)*8)
		stackCleanup := 32
		if numArgs > 4 {
			stackCleanup += (numArgs - 4) * 8
		}
		cg.Emit(fmt.Sprintf(" add rsp, %d", stackCleanup))

		// Restore xmm0 if saved
		if len(args) > 0 {
			cg.Emit(" add rsp, 16") // We did sub rsp, 16 at start
		}

	} else {
		// System V ABI (Original Code)
		// Push args in registers (System V ABI)
		intRegs := []string{"rdi", "rsi", "rdx", "rcx", "r8", "r9"}
		// Save current xmm0 if we'll use it for args
		// Use 16 bytes to maintain stack alignment during arg evaluation
		if len(args) > 0 {
			cg.Emit(" sub rsp, 16")
			cg.Emit(" movsd QWORD PTR [rsp], xmm0")
		}
		// Pass args: numeric as doubles in integer registers, strings as ptr/len pairs
		regIdx := 0
		for _, arg := range args {
			argType := cg.genExpr(arg)
			if argType == parser.DataTypeString {
				// String: ptr in rax, len in rdx - pass as two args
				if regIdx < len(intRegs) {
					cg.Emit(fmt.Sprintf(" mov %s, rax", intRegs[regIdx]))
					regIdx++
				}
				if regIdx < len(intRegs) {
					cg.Emit(fmt.Sprintf(" mov %s, rdx", intRegs[regIdx]))
					regIdx++
				}
			} else {
				// Numeric: coerce to double and pass in integer register
				cg.GenCoercion(argType, parser.DataTypeDouble)
				if regIdx < len(intRegs) {
					cg.Emit(fmt.Sprintf(" movq %s, xmm0", intRegs[regIdx]))
					regIdx++
				}
			}
		}
		cg.Emit(fmt.Sprintf(" call _proc_%s", name))
		if len(args) > 0 {
			cg.Emit(" add rsp, 16")
		}
	}
}
