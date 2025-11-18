package parser

import (
	"x64go/lexer"
)

type BinaryOp int

const (
	BinaryOpAdd BinaryOp = iota
	BinaryOpSub
	BinaryOpMul
	BinaryOpDiv
	BinaryOpIntDiv
	BinaryOpMod
	BinaryOpPow
	BinaryOpEq
	BinaryOpNe
	BinaryOpLt
	BinaryOpGt
	BinaryOpLe
	BinaryOpGe
	BinaryOpAnd
	BinaryOpOr
	BinaryOpXor
)

func binaryOpInfo(token *lexer.Token) (uint8, BinaryOp, bool) {
	switch token.Type {
	case lexer.Or:
		return 1, BinaryOpOr, true
	case lexer.And:
		return 2, BinaryOpAnd, true
	case lexer.Xor:
		return 3, BinaryOpXor, true
	case lexer.Eq:
		return 4, BinaryOpEq, true
	case lexer.Ne:
		return 4, BinaryOpNe, true
	case lexer.Lt:
		return 4, BinaryOpLt, true
	case lexer.Gt:
		return 4, BinaryOpGt, true
	case lexer.Le:
		return 4, BinaryOpLe, true
	case lexer.Ge:
		return 4, BinaryOpGe, true
	case lexer.Plus:
		return 5, BinaryOpAdd, true
	case lexer.Minus:
		return 5, BinaryOpSub, true
	case lexer.Star:
		return 6, BinaryOpMul, true
	case lexer.Slash:
		return 6, BinaryOpDiv, true
	case lexer.Backslash:
		return 6, BinaryOpIntDiv, true
	case lexer.Mod:
		return 6, BinaryOpMod, true
	case lexer.Caret:
		return 7, BinaryOpPow, true
	default:
		return 0, 0, false
	}
}

// ============================================================================
// AST Definitions
// ============================================================================

type Program struct {
	Statements []Stmt
}

type Stmt interface {
	stmt()
}

type LabelStmt struct {
	Num uint32
}

func (l *LabelStmt) stmt() {}

type LetStmt struct {
	Name    string
	Indices []Expr // nil or empty for non-array
	Value   Expr
}

func (l *LetStmt) stmt() {}

type PrintStmt struct {
	Items   []PrintItem
	Newline bool
}

func (p *PrintStmt) stmt() {}

type InputStmt struct {
	Prompt *string
	Vars   []string
}

func (i *InputStmt) stmt() {}

type LineInputStmt struct {
	Prompt *string
	Var    string
}

func (li *LineInputStmt) stmt() {}

type IfStmt struct {
	Condition  Expr
	ThenBranch []Stmt
	ElseBranch []Stmt // nil for no else
}

func (i *IfStmt) stmt() {}

type ForStmt struct {
	Var   string
	Start Expr
	End   Expr
	Step  *Expr // nil for default 1
	Body  []Stmt
}

func (f *ForStmt) stmt() {}

type WhileStmt struct {
	Condition Expr
	Body      []Stmt
}

func (w *WhileStmt) stmt() {}

type DoLoopStmt struct {
	Condition   *Expr // nil for unconditional
	CondAtStart bool
	IsUntil     bool
	Body        []Stmt
}

func (d *DoLoopStmt) stmt() {}

type GotoStmt struct {
	Target GotoTarget
}

func (g *GotoStmt) stmt() {}

type GosubStmt struct {
	Target GotoTarget
}

func (g *GosubStmt) stmt() {}

type ReturnStmt struct{}

func (r *ReturnStmt) stmt() {}

type OnGotoStmt struct {
	Expr    Expr
	Targets []GotoTarget
}

func (o *OnGotoStmt) stmt() {}

type DimStmt struct {
	Arrays []ArrayDecl
}

func (d *DimStmt) stmt() {}

type SubStmt struct {
	Name   string
	Params []string
	Body   []Stmt
}

func (s *SubStmt) stmt() {}

type FunctionStmt struct {
	Name   string
	Params []string
	Body   []Stmt
}

func (f *FunctionStmt) stmt() {}

type CallStmt struct {
	Name string
	Args []Expr
}

func (c *CallStmt) stmt() {}

type DataStmt struct {
	Values []LiteralValue
}

func (d *DataStmt) stmt() {}

type ReadStmt struct {
	Vars []string
}

func (r *ReadStmt) stmt() {}

type RestoreStmt struct {
	Target *GotoTarget // nil for current
}

func (r *RestoreStmt) stmt() {}

type ClsStmt struct{}

func (c *ClsStmt) stmt() {}

type SelectCaseStmt struct {
	Expr  Expr
	Cases []Case // each Case is (value *Expr, body []Stmt)
}

func (s *SelectCaseStmt) stmt() {}

type Case struct {
	Value *Expr
	Body  []Stmt
}

type EndStmt struct{}

func (e *EndStmt) stmt() {}

type StopStmt struct{}

func (s *StopStmt) stmt() {}

type OpenStmt struct {
	Filename Expr
	Mode     FileMode
	FileNum  int32
}

func (o *OpenStmt) stmt() {}

type CloseStmt struct {
	FileNum int32
}

func (c *CloseStmt) stmt() {}

type PrintFileStmt struct {
	FileNum int32
	Items   []PrintItem
	Newline bool
}

func (p *PrintFileStmt) stmt() {}

type InputFileStmt struct {
	FileNum int32
	Vars    []string
}

func (i *InputFileStmt) stmt() {}

type FileMode int

const (
	FileModeInput FileMode = iota
	FileModeOutput
	FileModeAppend
)

type PrintItem interface {
	printItem()
}

type ExprPrintItem struct {
	Expr Expr
}

func (e *ExprPrintItem) printItem() {}

type TabPrintItem struct{}

func (t *TabPrintItem) printItem() {}

type EmptyPrintItem struct{}

func (e *EmptyPrintItem) printItem() {}

type ArrayDecl struct {
	Name       string
	Dimensions []Expr
}

type GotoTarget struct {
	IsLine bool
	Line   uint32
	Label  string
}

func (g GotoTarget) LineNum() uint32 {
	if g.IsLine {
		return g.Line
	}
	return 0
}

func (g GotoTarget) LabelName() string {
	if !g.IsLine {
		return g.Label
	}
	return ""
}

type Expr interface {
	expr()
}

type LiteralExpr struct {
	Value LiteralValue
}

func (l *LiteralExpr) expr() {}

type VariableExpr struct {
	Name string
}

func (v *VariableExpr) expr() {}

type ArrayAccessExpr struct {
	Name    string
	Indices []Expr
}

func (a *ArrayAccessExpr) expr() {}

type UnaryExpr struct {
	Op      UnaryOp
	Operand Expr
}

func (u *UnaryExpr) expr() {}

type BinaryExpr struct {
	Op    BinaryOp
	Left  Expr
	Right Expr
}

func (b *BinaryExpr) expr() {}

type FnCallExpr struct {
	Name string
	Args []Expr
}

func (f *FnCallExpr) expr() {}

type LiteralValue struct {
	IntVal    int64
	FloatVal  float64
	StringVal string
	Type      DataType
}

func NewLiteralInteger(val int64) *LiteralExpr {
	return &LiteralExpr{Value: LiteralValue{IntVal: val, Type: DataTypeLong}}
}

func NewLiteralFloat(val float64) *LiteralExpr {
	return &LiteralExpr{Value: LiteralValue{FloatVal: val, Type: DataTypeDouble}}
}

func NewLiteralString(val string) *LiteralExpr {
	return &LiteralExpr{Value: LiteralValue{StringVal: val, Type: DataTypeString}}
}

type UnaryOp int

const (
	UnaryOpNeg UnaryOp = iota
	UnaryOpNot
)

type DataType int

const (
	DataTypeInteger DataType = iota // %
	DataTypeLong                    // &
	DataTypeSingle                  // !
	DataTypeDouble                  // # default
	DataTypeString                  // $
)

func (d DataType) FromSuffix(name string) DataType {
	if len(name) == 0 {
		return DataTypeDouble
	}
	last := rune(name[len(name)-1])
	switch last {
	case '%':
		return DataTypeInteger
	case '&':
		return DataTypeLong
	case '!':
		return DataTypeSingle
	case '#':
		return DataTypeDouble
	case '$':
		return DataTypeString
	default:
		return DataTypeDouble
	}
}

func (d DataType) IsInteger() bool {
	return d == DataTypeInteger || d == DataTypeLong
}

func (d DataType) IsNumeric() bool {
	return d != DataTypeString
}
