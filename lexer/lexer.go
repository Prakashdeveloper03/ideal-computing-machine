package lexer

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

var keywordsOnce sync.Once
var keywords map[string]TokenType

func initKeywords() {
	keywords = map[string]TokenType{
		"PRINT":       Print,
		"INPUT":       Input,
		"LINE":        Line,
		"LET":         Let,
		"DIM":         Dim,
		"IF":          If,
		"THEN":        Then,
		"ELSE":        Else,
		"ELSEIF":      ElseIf,
		"ENDIF":       EndIf,
		"FOR":         For,
		"TO":          To,
		"STEP":        Step,
		"NEXT":        Next,
		"WHILE":       While,
		"WEND":        Wend,
		"DO":          Do,
		"LOOP":        Loop,
		"UNTIL":       Until,
		"GOTO":        Goto,
		"GOSUB":       Gosub,
		"RETURN":      Return,
		"ON":          On,
		"SUB":         Sub,
		"ENDSUB":      EndSub,
		"FUNCTION":    Function,
		"ENDFUNCTION": EndFunction,
		"SELECT":      Select,
		"CASE":        Case,
		"ENDSELECT":   EndSelect,
		"END":         End,
		"STOP":        Stop,
		"REM":         Rem,
		"DATA":        Data,
		"READ":        Read,
		"RESTORE":     Restore,
		"CLS":         Cls,
		"OPEN":        Open,
		"CLOSE":       Close,
		"AS":          As,
		"OUTPUT":      Output,
		"APPEND":      Append,
		"AND":         And,
		"OR":          Or,
		"NOT":         Not,
		"XOR":         Xor,
		"MOD":         Mod,
	}
}

func keywordOrIdent(s string) *Token {
	keywordsOnce.Do(initKeywords)
	base := s
	if len(s) > 0 {
		last := s[len(s)-1]
		if strings.IndexByte("%&!#$", last) >= 0 {
			base = s[:len(s)-1]
		}
	}
	if tt, ok := keywords[base]; ok {
		return &Token{Type: tt, Value: nil}
	}
	return &Token{Type: Ident, Value: s}
}

func isDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

func isAlpha(c byte) bool {
	return ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

func isAlnum(c byte) bool {
	return isAlpha(c) || isDigit(c)
}

func isHex(c byte) bool {
	return isDigit(c) || ('a' <= c && c <= 'f') || ('A' <= c && c <= 'F')
}

func toUpper(b byte) byte {
	if 'a' <= b && b <= 'z' {
		return b - 32
	}
	return b
}

type Lexer struct {
	input       string
	pos         int
	line        uint32
	atLineStart bool
}

func NewLexer(input string) *Lexer {
	return &Lexer{
		input:       input,
		pos:         0,
		line:        1,
		atLineStart: true,
	}
}

func (l *Lexer) peek() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	return l.input[l.pos]
}

func (l *Lexer) advance() byte {
	if l.pos >= len(l.input) {
		return 0
	}
	b := l.input[l.pos]
	l.pos++
	return b
}

func (l *Lexer) skipWhitespace() {
	for {
		c := l.peek()
		if c == 0 || (c != ' ' && c != '\t' && c != '\r') {
			break
		}
		l.advance()
	}
}

func (l *Lexer) skipComment() {
	for {
		c := l.peek()
		if c == 0 || c == '\n' {
			break
		}
		l.advance()
	}
}

func (l *Lexer) readString() (string, error) {
	var sb strings.Builder
	l.advance() // consume opening "
	for {
		c := l.advance()
		if c == 0 {
			return "", errors.New("Unterminated string")
		}
		if c == '"' {
			if l.peek() == '"' {
				l.advance()
				sb.WriteByte('"')
			} else {
				break
			}
		} else if c == '\n' {
			return "", errors.New("Unterminated string")
		} else {
			sb.WriteByte(c)
		}
	}
	return sb.String(), nil
}

func (l *Lexer) readNumber(first byte) *Token {
	var sb strings.Builder
	sb.WriteByte(first)
	isFloat := false
	hasExponent := false
	for {
		c := l.peek()
		if c == 0 {
			break
		}
		if isDigit(c) {
			sb.WriteByte(l.advance())
		} else if c == '.' && !isFloat && !hasExponent {
			isFloat = true
			sb.WriteByte(l.advance())
		} else if (c == 'e' || c == 'E' || c == 'd' || c == 'D') && !hasExponent {
			hasExponent = true
			isFloat = true
			sb.WriteByte(l.advance())
			// optional sign
			if sign := l.peek(); sign == '+' || sign == '-' {
				sb.WriteByte(l.advance())
			}
		} else {
			break
		}
	}
	numStr := sb.String()
	numStr = strings.ReplaceAll(numStr, "d", "e")
	numStr = strings.ReplaceAll(numStr, "D", "e")
	if isFloat {
		f, _ := strconv.ParseFloat(numStr, 64)
		return &Token{Type: Float, Value: f}
	}
	i, _ := strconv.ParseInt(numStr, 10, 64)
	return &Token{Type: Integer, Value: int64(i)}
}

func (l *Lexer) readHex() *Token {
	var sb strings.Builder
	for {
		c := l.peek()
		if c == 0 {
			break
		}
		if isHex(c) {
			sb.WriteByte(l.advance())
		} else {
			break
		}
	}
	s := sb.String()
	i, _ := strconv.ParseInt(s, 16, 64)
	return &Token{Type: Integer, Value: int64(i)}
}

func (l *Lexer) readIdentifier(first byte) string {
	var sb strings.Builder
	sb.WriteByte(toUpper(first))
	for {
		c := l.peek()
		if c == 0 {
			break
		}
		if isAlnum(c) || c == '_' {
			sb.WriteByte(toUpper(l.advance()))
		} else {
			break
		}
	}
	// type suffix
	if c := l.peek(); c != 0 && strings.IndexByte("%&!#$", c) >= 0 {
		sb.WriteByte(l.advance())
	}
	return sb.String()
}

func (l *Lexer) nextToken() (*Token, error) {
	l.skipWhitespace()
	if l.atLineStart {
		c := l.peek()
		if isDigit(c) {
			var numStr strings.Builder
			for {
				cc := l.peek()
				if !isDigit(cc) {
					break
				}
				numStr.WriteByte(l.advance())
			}
			num, _ := strconv.ParseUint(numStr.String(), 10, 32)
			l.atLineStart = false
			l.skipWhitespace()
			return &Token{Type: LineNumber, Value: uint32(num)}, nil
		}
	}
	l.atLineStart = false
	c := l.advance()
	if c == 0 {
		return &Token{Type: Eof, Value: nil}, nil
	}
	switch c {
	case '\n':
		l.line++
		l.atLineStart = true
		return &Token{Type: Newline, Value: nil}, nil
	case '"':
		l.pos-- // unread the "
		str, err := l.readString()
		if err != nil {
			return nil, err
		}
		return &Token{Type: String, Value: str}, nil
	case '\'':
		l.skipComment()
		return &Token{Type: Newline, Value: nil}, nil
	case '+':
		return &Token{Type: Plus, Value: nil}, nil
	case '-':
		return &Token{Type: Minus, Value: nil}, nil
	case '*':
		return &Token{Type: Star, Value: nil}, nil
	case '/':
		return &Token{Type: Slash, Value: nil}, nil
	case '\\':
		return &Token{Type: Backslash, Value: nil}, nil
	case '^':
		return &Token{Type: Caret, Value: nil}, nil
	case '(':
		return &Token{Type: LParen, Value: nil}, nil
	case ')':
		return &Token{Type: RParen, Value: nil}, nil
	case ',':
		return &Token{Type: Comma, Value: nil}, nil
	case ';':
		return &Token{Type: Semicolon, Value: nil}, nil
	case ':':
		return &Token{Type: Colon, Value: nil}, nil
	case '#':
		return &Token{Type: Hash, Value: nil}, nil
	case '=':
		return &Token{Type: Eq, Value: nil}, nil
	case '<':
		if l.peek() == '>' {
			l.advance()
			return &Token{Type: Ne, Value: nil}, nil
		} else if l.peek() == '=' {
			l.advance()
			return &Token{Type: Le, Value: nil}, nil
		}
		return &Token{Type: Lt, Value: nil}, nil
	case '>':
		if l.peek() == '=' {
			l.advance()
			return &Token{Type: Ge, Value: nil}, nil
		}
		return &Token{Type: Gt, Value: nil}, nil
	case '&':
		if l.peek() == 'H' || l.peek() == 'h' {
			l.advance()
			return l.readHex(), nil
		}
		return &Token{Type: Ident, Value: "&"}, nil
	default:
		if isDigit(c) {
			return l.readNumber(c), nil
		}
		if isAlpha(c) {
			id := l.readIdentifier(c)
			if id == "REM" {
				l.skipComment()
				return &Token{Type: Newline, Value: nil}, nil
			}
			return keywordOrIdent(id), nil
		}
		return nil, fmt.Errorf("Unexpected character: %c", c)
	}
}

func (l *Lexer) Tokenize() ([]*Token, error) {
	var tokens []*Token
	for {
		tok, err := l.nextToken()
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, tok)
		if tok.Type == Eof {
			break
		}
	}
	return tokens, nil
}
