package lexer

type TokenType int

const (
	Illegal TokenType = iota
	Integer
	Float
	String
	Ident
	Print
	Input
	Line
	Let
	Dim
	If
	Then
	Else
	ElseIf
	EndIf
	For
	To
	Step
	Next
	While
	Wend
	Do
	Loop
	Until
	Goto
	Gosub
	Return
	On
	Sub
	EndSub
	Function
	EndFunction
	Select
	Case
	EndSelect
	End
	Stop
	Rem
	Data
	Read
	Restore
	Cls
	Open
	Close
	As
	Output
	Append
	And
	Or
	Not
	Xor
	Mod
	Plus
	Minus
	Star
	Slash
	Backslash
	Caret
	Eq
	Ne
	Lt
	Gt
	Le
	Ge
	LParen
	RParen
	Comma
	Semicolon
	Colon
	Hash
	Newline
	LineNumber
	Eof
)

type Token struct {
	Type  TokenType
	Value interface{}
}
