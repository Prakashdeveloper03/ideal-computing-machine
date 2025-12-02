package lexer

import (
	"strings"
	"testing"
)

func TestIntegerLiteral(t *testing.T) {
	l := NewLexer("X = 42")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[1].Type != Eq {
		t.Errorf("Expected Eq, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Integer {
		t.Errorf("Expected Integer, got %v", tokens[2].Type)
	}
	if tokens[2].Value.(int64) != 42 {
		t.Errorf("Expected 42, got %v", tokens[2].Value)
	}
}

func TestFloatLiteralDecimal(t *testing.T) {
	l := NewLexer("X = 3.14159")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[2].Type != Float {
		t.Errorf("Expected Float, got %v", tokens[2].Type)
	}
	if tokens[2].Value.(float64) != 3.14159 {
		t.Errorf("Expected 3.14159, got %v", tokens[2].Value)
	}
}

func TestFloatLiteralExponent(t *testing.T) {
	l := NewLexer("X = 1E5")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[2].Value.(float64) != 100000.0 {
		t.Errorf("Expected 100000.0, got %v", tokens[2].Value)
	}

	l = NewLexer("X = 2e-3")
	tokens, err = l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[2].Value.(float64) != 0.002 {
		t.Errorf("Expected 0.002, got %v", tokens[2].Value)
	}
}

func TestFloatLiteralDExponent(t *testing.T) {
	l := NewLexer("X = 1D5")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[2].Value.(float64) != 100000.0 {
		t.Errorf("Expected 100000.0, got %v", tokens[2].Value)
	}

	l = NewLexer("X = 2d+3")
	tokens, err = l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[2].Value.(float64) != 2000.0 {
		t.Errorf("Expected 2000.0, got %v", tokens[2].Value)
	}
}

func TestHexLiteral(t *testing.T) {
	l := NewLexer("X = &HFF")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[2].Value.(int64) != 255 {
		t.Errorf("Expected 255, got %v", tokens[2].Value)
	}

	l = NewLexer("X = &h10")
	tokens, err = l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[2].Value.(int64) != 16 {
		t.Errorf("Expected 16, got %v", tokens[2].Value)
	}
}

func TestStringLiteral(t *testing.T) {
	l := NewLexer(`PRINT "Hello, World!"`)
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Print {
		t.Errorf("Expected Print, got %v", tokens[0].Type)
	}
	if tokens[1].Type != String {
		t.Errorf("Expected String, got %v", tokens[1].Type)
	}
	if tokens[1].Value.(string) != "Hello, World!" {
		t.Errorf("Expected \"Hello, World!\", got %v", tokens[1].Value)
	}
}

func TestStringEscapedQuote(t *testing.T) {
	l := NewLexer(`X$ = "He said ""Hi"""`)
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[2].Value.(string) != `He said "Hi"` {
		t.Errorf("Expected \"He said \\\"Hi\\\"\", got %v", tokens[2].Value)
	}
}

func TestStringUnterminated(t *testing.T) {
	l := NewLexer(`X$ = "unterminated`)
	_, err := l.Tokenize()
	if err == nil || !strings.Contains(err.Error(), "Unterminated") {
		t.Errorf("Expected Unterminated string error, got %v", err)
	}
}

func TestIdentifier(t *testing.T) {
	l := NewLexer("MyVar COUNTER foo123")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Ident || tokens[0].Value.(string) != "MYVAR" {
		t.Errorf("Expected Ident MYVAR, got %v", tokens[0])
	}
	if tokens[1].Type != Ident || tokens[1].Value.(string) != "COUNTER" {
		t.Errorf("Expected Ident COUNTER, got %v", tokens[1])
	}
	if tokens[2].Type != Ident || tokens[2].Value.(string) != "FOO123" {
		t.Errorf("Expected Ident FOO123, got %v", tokens[2])
	}
}

func TestTypeSuffixAll(t *testing.T) {
	l := NewLexer("A% B& C! D# E$")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Value.(string) != "A%" {
		t.Errorf("Expected A%%, got %v", tokens[0].Value)
	}
	if tokens[1].Value.(string) != "B&" {
		t.Errorf("Expected B&, got %v", tokens[1].Value)
	}
	if tokens[2].Value.(string) != "C!" {
		t.Errorf("Expected C!, got %v", tokens[2].Value)
	}
	if tokens[3].Value.(string) != "D#" {
		t.Errorf("Expected D#, got %v", tokens[3].Value)
	}
	if tokens[4].Value.(string) != "E$" {
		t.Errorf("Expected E$, got %v", tokens[4].Value)
	}
}

func TestKeywordsPrintInput(t *testing.T) {
	l := NewLexer("PRINT INPUT LINE")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Print {
		t.Errorf("Expected Print, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Input {
		t.Errorf("Expected Input, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Line {
		t.Errorf("Expected Line, got %v", tokens[2].Type)
	}
}

func TestKeywordsAssignment(t *testing.T) {
	l := NewLexer("LET DIM")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Let {
		t.Errorf("Expected Let, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Dim {
		t.Errorf("Expected Dim, got %v", tokens[1].Type)
	}
}

func TestKeywordsConditionals(t *testing.T) {
	l := NewLexer("IF THEN ELSE ELSEIF ENDIF")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != If {
		t.Errorf("Expected If, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Then {
		t.Errorf("Expected Then, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Else {
		t.Errorf("Expected Else, got %v", tokens[2].Type)
	}
	if tokens[3].Type != ElseIf {
		t.Errorf("Expected ElseIf, got %v", tokens[3].Type)
	}
	if tokens[4].Type != EndIf {
		t.Errorf("Expected EndIf, got %v", tokens[4].Type)
	}
}

func TestKeywordsForLoop(t *testing.T) {
	l := NewLexer("FOR TO STEP NEXT")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != For {
		t.Errorf("Expected For, got %v", tokens[0].Type)
	}
	if tokens[1].Type != To {
		t.Errorf("Expected To, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Step {
		t.Errorf("Expected Step, got %v", tokens[2].Type)
	}
	if tokens[3].Type != Next {
		t.Errorf("Expected Next, got %v", tokens[3].Type)
	}
}

func TestKeywordsWhileLoop(t *testing.T) {
	l := NewLexer("WHILE WEND")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != While {
		t.Errorf("Expected While, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Wend {
		t.Errorf("Expected Wend, got %v", tokens[1].Type)
	}
}

func TestKeywordsDoLoop(t *testing.T) {
	l := NewLexer("DO LOOP UNTIL")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Do {
		t.Errorf("Expected Do, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Loop {
		t.Errorf("Expected Loop, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Until {
		t.Errorf("Expected Until, got %v", tokens[2].Type)
	}
}

func TestKeywordsControlFlow(t *testing.T) {
	l := NewLexer("GOTO GOSUB RETURN ON")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Goto {
		t.Errorf("Expected Goto, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Gosub {
		t.Errorf("Expected Gosub, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Return {
		t.Errorf("Expected Return, got %v", tokens[2].Type)
	}
	if tokens[3].Type != On {
		t.Errorf("Expected On, got %v", tokens[3].Type)
	}
}

func TestKeywordsProcedures(t *testing.T) {
	l := NewLexer("SUB ENDSUB FUNCTION ENDFUNCTION")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Sub {
		t.Errorf("Expected Sub, got %v", tokens[0].Type)
	}
	if tokens[1].Type != EndSub {
		t.Errorf("Expected EndSub, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Function {
		t.Errorf("Expected Function, got %v", tokens[2].Type)
	}
	if tokens[3].Type != EndFunction {
		t.Errorf("Expected EndFunction, got %v", tokens[3].Type)
	}
}

func TestKeywordsSelectCase(t *testing.T) {
	l := NewLexer("SELECT CASE ENDSELECT")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Select {
		t.Errorf("Expected Select, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Case {
		t.Errorf("Expected Case, got %v", tokens[1].Type)
	}
	if tokens[2].Type != EndSelect {
		t.Errorf("Expected EndSelect, got %v", tokens[2].Type)
	}
}

func TestKeywordsProgramControl(t *testing.T) {
	l := NewLexer("END STOP CLS")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != End {
		t.Errorf("Expected End, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Stop {
		t.Errorf("Expected Stop, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Cls {
		t.Errorf("Expected Cls, got %v", tokens[2].Type)
	}
}

func TestKeywordsData(t *testing.T) {
	l := NewLexer("DATA READ RESTORE")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Data {
		t.Errorf("Expected Data, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Read {
		t.Errorf("Expected Read, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Restore {
		t.Errorf("Expected Restore, got %v", tokens[2].Type)
	}
}

func TestKeywordsLogical(t *testing.T) {
	l := NewLexer("AND OR NOT XOR MOD")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != And {
		t.Errorf("Expected And, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Or {
		t.Errorf("Expected Or, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Not {
		t.Errorf("Expected Not, got %v", tokens[2].Type)
	}
	if tokens[3].Type != Xor {
		t.Errorf("Expected Xor, got %v", tokens[3].Type)
	}
	if tokens[4].Type != Mod {
		t.Errorf("Expected Mod, got %v", tokens[4].Type)
	}
}

func TestKeywordsCaseInsensitive(t *testing.T) {
	l := NewLexer("print Print PRINT PrInT")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Print {
		t.Errorf("Expected Print, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Print {
		t.Errorf("Expected Print, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Print {
		t.Errorf("Expected Print, got %v", tokens[2].Type)
	}
	if tokens[3].Type != Print {
		t.Errorf("Expected Print, got %v", tokens[3].Type)
	}
}

func TestArithmeticOperators(t *testing.T) {
	l := NewLexer("+ - * / \\ ^")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Plus {
		t.Errorf("Expected Plus, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Minus {
		t.Errorf("Expected Minus, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Star {
		t.Errorf("Expected Star, got %v", tokens[2].Type)
	}
	if tokens[3].Type != Slash {
		t.Errorf("Expected Slash, got %v", tokens[3].Type)
	}
	if tokens[4].Type != Backslash {
		t.Errorf("Expected Backslash, got %v", tokens[4].Type)
	}
	if tokens[5].Type != Caret {
		t.Errorf("Expected Caret, got %v", tokens[5].Type)
	}
}

func TestComparisonOperators(t *testing.T) {
	l := NewLexer("= <> < > <= >=")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Eq {
		t.Errorf("Expected Eq, got %v", tokens[0].Type)
	}
	if tokens[1].Type != Ne {
		t.Errorf("Expected Ne, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Lt {
		t.Errorf("Expected Lt, got %v", tokens[2].Type)
	}
	if tokens[3].Type != Gt {
		t.Errorf("Expected Gt, got %v", tokens[3].Type)
	}
	if tokens[4].Type != Le {
		t.Errorf("Expected Le, got %v", tokens[4].Type)
	}
	if tokens[5].Type != Ge {
		t.Errorf("Expected Ge, got %v", tokens[5].Type)
	}
}

func TestPunctuation(t *testing.T) {
	l := NewLexer("( ) , ; :")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != LParen {
		t.Errorf("Expected LParen, got %v", tokens[0].Type)
	}
	if tokens[1].Type != RParen {
		t.Errorf("Expected RParen, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Comma {
		t.Errorf("Expected Comma, got %v", tokens[2].Type)
	}
	if tokens[3].Type != Semicolon {
		t.Errorf("Expected Semicolon, got %v", tokens[3].Type)
	}
	if tokens[4].Type != Colon {
		t.Errorf("Expected Colon, got %v", tokens[4].Type)
	}
}

func TestLineNumbers(t *testing.T) {
	l := NewLexer("10 PRINT\n20 END")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != LineNumber || tokens[0].Value.(uint32) != 10 {
		t.Errorf("Expected LineNumber 10, got %v", tokens[0])
	}
	if tokens[1].Type != Print {
		t.Errorf("Expected Print, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Newline {
		t.Errorf("Expected Newline, got %v", tokens[2].Type)
	}
	if tokens[3].Type != LineNumber || tokens[3].Value.(uint32) != 20 {
		t.Errorf("Expected LineNumber 20, got %v", tokens[3])
	}
	if tokens[4].Type != End {
		t.Errorf("Expected End, got %v", tokens[4].Type)
	}
}

func TestNewline(t *testing.T) {
	l := NewLexer("A\nB\nC")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Ident || tokens[0].Value.(string) != "A" {
		t.Errorf("Expected Ident A, got %v", tokens[0])
	}
	if tokens[1].Type != Newline {
		t.Errorf("Expected Newline, got %v", tokens[1].Type)
	}
	if tokens[2].Type != Ident || tokens[2].Value.(string) != "B" {
		t.Errorf("Expected Ident B, got %v", tokens[2])
	}
	if tokens[3].Type != Newline {
		t.Errorf("Expected Newline, got %v", tokens[3].Type)
	}
	if tokens[4].Type != Ident || tokens[4].Value.(string) != "C" {
		t.Errorf("Expected Ident C, got %v", tokens[4])
	}
	if tokens[5].Type != Eof {
		t.Errorf("Expected Eof, got %v", tokens[5].Type)
	}
}

func TestEof(t *testing.T) {
	l := NewLexer("")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 1 || tokens[0].Type != Eof {
		t.Errorf("Expected single Eof, got %v", tokens)
	}
}

func TestRemComment(t *testing.T) {
	l := NewLexer("X = 1 REM this is a comment\nY = 2")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Ident || tokens[0].Value.(string) != "X" {
		t.Errorf("got %v", tokens[0])
	}
	if tokens[1].Type != Eq {
		t.Errorf("got %v", tokens[1])
	}
	if tokens[2].Type != Integer || tokens[2].Value.(int64) != 1 {
		t.Errorf("got %v", tokens[2])
	}
	if tokens[3].Type != Newline {
		t.Errorf("got %v", tokens[3])
	}
	if tokens[4].Type != Newline {
		t.Errorf("got %v", tokens[4])
	}
	if tokens[5].Type != Ident || tokens[5].Value.(string) != "Y" {
		t.Errorf("got %v", tokens[5])
	}
}

func TestApostropheComment(t *testing.T) {
	l := NewLexer("X = 1 ' this is a comment\nY = 2")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Ident || tokens[0].Value.(string) != "X" {
		t.Errorf("got %v", tokens[0])
	}
	if tokens[1].Type != Eq {
		t.Errorf("got %v", tokens[1])
	}
	if tokens[2].Type != Integer || tokens[2].Value.(int64) != 1 {
		t.Errorf("got %v", tokens[2])
	}
	if tokens[3].Type != Newline {
		t.Errorf("got %v", tokens[3])
	}
	if tokens[4].Type != Newline {
		t.Errorf("got %v", tokens[4])
	}
	if tokens[5].Type != Ident || tokens[5].Value.(string) != "Y" {
		t.Errorf("got %v", tokens[5])
	}
}

func TestForLoopStatement(t *testing.T) {
	l := NewLexer("FOR I = 1 TO 10 STEP 2")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != For {
		t.Errorf("got %v", tokens[0])
	}
	if tokens[1].Type != Ident || tokens[1].Value.(string) != "I" {
		t.Errorf("got %v", tokens[1])
	}
	if tokens[2].Type != Eq {
		t.Errorf("got %v", tokens[2])
	}
	if tokens[3].Type != Integer || tokens[3].Value.(int64) != 1 {
		t.Errorf("got %v", tokens[3])
	}
	if tokens[4].Type != To {
		t.Errorf("got %v", tokens[4])
	}
	if tokens[5].Type != Integer || tokens[5].Value.(int64) != 10 {
		t.Errorf("got %v", tokens[5])
	}
	if tokens[6].Type != Step {
		t.Errorf("got %v", tokens[6])
	}
	if tokens[7].Type != Integer || tokens[7].Value.(int64) != 2 {
		t.Errorf("got %v", tokens[7])
	}
}

func TestFunctionCall(t *testing.T) {
	l := NewLexer("X = SIN(3.14) + COS(0)")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Ident || tokens[0].Value.(string) != "X" {
		t.Errorf("got %v", tokens[0])
	}
	if tokens[1].Type != Eq {
		t.Errorf("got %v", tokens[1])
	}
	if tokens[2].Type != Ident || tokens[2].Value.(string) != "SIN" {
		t.Errorf("got %v", tokens[2])
	}
	if tokens[3].Type != LParen {
		t.Errorf("got %v", tokens[3])
	}
	if tokens[4].Type != Float || tokens[4].Value.(float64) != 3.14 {
		t.Errorf("got %v", tokens[4])
	}
	if tokens[5].Type != RParen {
		t.Errorf("got %v", tokens[5])
	}
	if tokens[6].Type != Plus {
		t.Errorf("got %v", tokens[6])
	}
	if tokens[7].Type != Ident || tokens[7].Value.(string) != "COS" {
		t.Errorf("got %v", tokens[7])
	}
	if tokens[8].Type != LParen {
		t.Errorf("got %v", tokens[8])
	}
	if tokens[9].Type != Integer || tokens[9].Value.(int64) != 0 {
		t.Errorf("got %v", tokens[9])
	}
	if tokens[10].Type != RParen {
		t.Errorf("got %v", tokens[10])
	}
}

func TestIfStatement(t *testing.T) {
	l := NewLexer("IF X > 10 AND Y < 5 THEN PRINT X")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != If {
		t.Errorf("got %v", tokens[0])
	}
	if tokens[1].Type != Ident || tokens[1].Value.(string) != "X" {
		t.Errorf("got %v", tokens[1])
	}
	if tokens[2].Type != Gt {
		t.Errorf("got %v", tokens[2])
	}
	if tokens[3].Type != Integer || tokens[3].Value.(int64) != 10 {
		t.Errorf("got %v", tokens[3])
	}
	if tokens[4].Type != And {
		t.Errorf("got %v", tokens[4])
	}
	if tokens[5].Type != Ident || tokens[5].Value.(string) != "Y" {
		t.Errorf("got %v", tokens[5])
	}
	if tokens[6].Type != Lt {
		t.Errorf("got %v", tokens[6])
	}
	if tokens[7].Type != Integer || tokens[7].Value.(int64) != 5 {
		t.Errorf("got %v", tokens[7])
	}
	if tokens[8].Type != Then {
		t.Errorf("got %v", tokens[8])
	}
	if tokens[9].Type != Print {
		t.Errorf("got %v", tokens[9])
	}
	if tokens[10].Type != Ident || tokens[10].Value.(string) != "X" {
		t.Errorf("got %v", tokens[10])
	}
}

func TestPrintWithSeparators(t *testing.T) {
	l := NewLexer("PRINT A; B, C")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Print {
		t.Errorf("got %v", tokens[0])
	}
	if tokens[1].Type != Ident || tokens[1].Value.(string) != "A" {
		t.Errorf("got %v", tokens[1])
	}
	if tokens[2].Type != Semicolon {
		t.Errorf("got %v", tokens[2])
	}
	if tokens[3].Type != Ident || tokens[3].Value.(string) != "B" {
		t.Errorf("got %v", tokens[3])
	}
	if tokens[4].Type != Comma {
		t.Errorf("got %v", tokens[4])
	}
	if tokens[5].Type != Ident || tokens[5].Value.(string) != "C" {
		t.Errorf("got %v", tokens[5])
	}
}

func TestDimArray(t *testing.T) {
	l := NewLexer("DIM A(10), B$(100)")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Dim {
		t.Errorf("got %v", tokens[0])
	}
	if tokens[1].Type != Ident || tokens[1].Value.(string) != "A" {
		t.Errorf("got %v", tokens[1])
	}
	if tokens[2].Type != LParen {
		t.Errorf("got %v", tokens[2])
	}
	if tokens[3].Type != Integer || tokens[3].Value.(int64) != 10 {
		t.Errorf("got %v", tokens[3])
	}
	if tokens[4].Type != RParen {
		t.Errorf("got %v", tokens[4])
	}
	if tokens[5].Type != Comma {
		t.Errorf("got %v", tokens[5])
	}
	if tokens[6].Type != Ident || tokens[6].Value.(string) != "B$" {
		t.Errorf("got %v", tokens[6])
	}
	if tokens[7].Type != LParen {
		t.Errorf("got %v", tokens[7])
	}
	if tokens[8].Type != Integer || tokens[8].Value.(int64) != 100 {
		t.Errorf("got %v", tokens[8])
	}
	if tokens[9].Type != RParen {
		t.Errorf("got %v", tokens[9])
	}
}

func TestColonStatementSeparator(t *testing.T) {
	l := NewLexer("X = 1 : Y = 2 : PRINT X")
	tokens, err := l.Tokenize()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Type != Ident || tokens[0].Value.(string) != "X" {
		t.Errorf("got %v", tokens[0])
	}
	if tokens[1].Type != Eq {
		t.Errorf("got %v", tokens[1])
	}
	if tokens[2].Type != Integer || tokens[2].Value.(int64) != 1 {
		t.Errorf("got %v", tokens[2])
	}
	if tokens[3].Type != Colon {
		t.Errorf("got %v", tokens[3])
	}
	if tokens[4].Type != Ident || tokens[4].Value.(string) != "Y" {
		t.Errorf("got %v", tokens[4])
	}
	if tokens[5].Type != Eq {
		t.Errorf("got %v", tokens[5])
	}
	if tokens[6].Type != Integer || tokens[6].Value.(int64) != 2 {
		t.Errorf("got %v", tokens[6])
	}
	if tokens[7].Type != Colon {
		t.Errorf("got %v", tokens[7])
	}
	if tokens[8].Type != Print {
		t.Errorf("got %v", tokens[8])
	}
}

func TestUnexpectedCharacter(t *testing.T) {
	l := NewLexer("X = @")
	_, err := l.Tokenize()
	if err == nil || !strings.Contains(err.Error(), "Unexpected") {
		t.Errorf("Expected Unexpected character error, got %v", err)
	}
}
