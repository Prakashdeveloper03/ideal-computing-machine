package parser

import (
	"errors"
	"fmt"

	"x64go/lexer"
)

// ============================================================================
// Parser
// ============================================================================

var (
	ErrEndIf       = errors.New("END IF")
	ErrEndSub      = errors.New("END SUB")
	ErrEndFunction = errors.New("END FUNCTION")
	ErrEndSelect   = errors.New("END SELECT")
	ErrNext        = errors.New("NEXT")
	ErrWend        = errors.New("WEND")
	ErrLoop        = errors.New("LOOP")
	ErrLoopWhile   = errors.New("LOOP WHILE")
	ErrLoopUntil   = errors.New("LOOP UNTIL")
	ErrElse        = errors.New("ELSE")
	ErrElseIf      = errors.New("ELSEIF")
	ErrCase        = errors.New("CASE")
	ErrCaseElse    = errors.New("CASE ELSE")
)

type Parser struct {
	tokens              []*lexer.Token
	pos                 int
	lastLoopCondition   *Expr
	lastLoopIsUntil     bool
	lastElseIfCondition *Expr
}

func NewParser(tokens []*lexer.Token) *Parser {
	return &Parser{
		tokens: tokens,
	}
}

func (p *Parser) peek() *lexer.Token {
	if p.pos >= len(p.tokens) {
		return &lexer.Token{Type: lexer.Eof}
	}
	return p.tokens[p.pos]
}

func (p *Parser) advance() *lexer.Token {
	if p.pos >= len(p.tokens) {
		return &lexer.Token{Type: lexer.Eof}
	}
	tok := p.tokens[p.pos]
	p.pos++
	return tok
}

func (p *Parser) expect(expected lexer.TokenType) error {
	tok := p.advance()
	if tok.Type != expected {
		return fmt.Errorf("expected %v, got %v", expected, tok.Type)
	}
	return nil
}

func (p *Parser) skipNewlines() {
	for p.peek().Type == lexer.Newline {
		p.advance()
	}
}

func (p *Parser) Parse() (*Program, error) {
	p.skipNewlines()
	var statements []Stmt
	for p.peek().Type != lexer.Eof {
		stmt, err := p.parseStatement()
		if err != nil {
			if errors.Is(err, ErrEndIf) || errors.Is(err, ErrEndSub) || errors.Is(err, ErrEndFunction) || errors.Is(err, ErrEndSelect) ||
				errors.Is(err, ErrNext) || errors.Is(err, ErrWend) || errors.Is(err, ErrLoop) || errors.Is(err, ErrLoopWhile) ||
				errors.Is(err, ErrLoopUntil) || errors.Is(err, ErrElse) || errors.Is(err, ErrElseIf) || errors.Is(err, ErrCase) || errors.Is(err, ErrCaseElse) {
				// Terminator, stop parsing this block
				return &Program{Statements: statements}, nil
			}
			return nil, err
		}
		statements = append(statements, stmt)
		p.skipNewlines()
	}
	return &Program{Statements: statements}, nil
}

func (p *Parser) parseStatement() (Stmt, error) {
	// Handle line numbers as labels
	if p.peek().Type == lexer.LineNumber {
		num := p.peek().Value.(uint32)
		p.advance()
		return &LabelStmt{Num: num}, nil
	}
	// Handle colon as statement separator
	if p.peek().Type == lexer.Colon {
		p.advance()
		return p.parseStatement()
	}
	switch p.peek().Type {
	case lexer.Print:
		return p.parsePrint()
	case lexer.Input:
		return p.parseInput()
	case lexer.Line:
		return p.parseLineInput()
	case lexer.Let:
		return p.parseLet()
	case lexer.If:
		return p.parseIf()
	case lexer.For:
		return p.parseFor()
	case lexer.While:
		return p.parseWhile()
	case lexer.Do:
		return p.parseDoLoop()
	case lexer.Goto:
		return p.parseGoto()
	case lexer.Gosub:
		return p.parseGosub()
	case lexer.Return:
		p.advance()
		return &ReturnStmt{}, nil
	case lexer.On:
		return p.parseOnGoto()
	case lexer.Dim:
		return p.parseDim()
	case lexer.Sub:
		return p.parseSub()
	case lexer.Function:
		return p.parseFunction()
	case lexer.Data:
		return p.parseData()
	case lexer.Read:
		return p.parseRead()
	case lexer.Restore:
		return p.parseRestore()
	case lexer.Cls:
		p.advance()
		return &ClsStmt{}, nil
	case lexer.Open:
		return p.parseOpen()
	case lexer.Close:
		return p.parseClose()
	case lexer.End:
		p.advance()
		// Check for END IF, END SUB, END FUNCTION, END SELECT
		switch p.peek().Type {
		case lexer.If:
			p.advance()
			return nil, ErrEndIf
		case lexer.Sub:
			p.advance()
			return nil, ErrEndSub
		case lexer.Function:
			p.advance()
			return nil, ErrEndFunction
		case lexer.Select:
			p.advance()
			return nil, ErrEndSelect
		default:
			return &EndStmt{}, nil
		}
	case lexer.EndIf:
		p.advance()
		return nil, ErrEndIf
	case lexer.EndSub:
		p.advance()
		return nil, ErrEndSub
	case lexer.EndFunction:
		p.advance()
		return nil, ErrEndFunction
	case lexer.EndSelect:
		p.advance()
		return nil, ErrEndSelect
	case lexer.Stop:
		p.advance()
		return &StopStmt{}, nil
	case lexer.Next:
		p.advance()
		// Skip optional variable name
		if p.peek().Type == lexer.Ident {
			p.advance()
		}
		return nil, ErrNext
	case lexer.Wend:
		p.advance()
		return nil, ErrWend
	case lexer.Loop:
		p.advance()
		// Check for WHILE/UNTIL condition
		switch p.peek().Type {
		case lexer.While:
			p.advance()
			cond, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			p.lastLoopCondition = &cond
			p.lastLoopIsUntil = false
			return nil, ErrLoopWhile
		case lexer.Until:
			p.advance()
			cond, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			p.lastLoopCondition = &cond
			p.lastLoopIsUntil = true
			return nil, ErrLoopUntil
		default:
			return nil, ErrLoop
		}
	case lexer.Else:
		p.advance()
		return nil, ErrElse
	case lexer.ElseIf:
		p.advance()
		cond, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expect(lexer.Then); err != nil {
			return nil, err
		}
		p.lastElseIfCondition = &cond
		return nil, ErrElseIf
	case lexer.Select:
		return p.parseSelectCase()
	case lexer.Case:
		p.advance()
		// Check for CASE ELSE
		if p.peek().Type == lexer.Else {
			p.advance()
			return nil, ErrCaseElse
		} else {
			// Parse the case value
			value, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			return nil, fmt.Errorf("CASE: %v", value)
		}
	case lexer.Ident:
		return p.parseAssignmentOrCall()
	case lexer.Newline:
		p.advance()
		return p.parseStatement()
	default:
		return nil, fmt.Errorf("unexpected token: %v", p.peek().Type)
	}
}

func (p *Parser) parsePrint() (Stmt, error) {
	p.advance() // consume PRINT
	// Check for PRINT #n (file output)
	fileNum := int32(-1)
	if p.peek().Type == lexer.Hash {
		p.advance() // consume #
		numTok := p.advance()
		if numTok.Type != lexer.Integer {
			return nil, fmt.Errorf("expected file number after #, got %v", numTok.Type)
		}
		fileNum = int32(numTok.Value.(int64))
		if p.peek().Type == lexer.Comma {
			p.advance() // consume comma after file number
		}
	}
	var items []PrintItem
	newline := true
	for !isTerminator(p.peek()) {
		if p.peek().Type == lexer.Semicolon {
			p.advance()
			items = append(items, &EmptyPrintItem{})
			newline = false
		} else if p.peek().Type == lexer.Comma {
			p.advance()
			items = append(items, &TabPrintItem{})
			newline = false
		} else {
			expr, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			items = append(items, &ExprPrintItem{Expr: expr})
			newline = true
		}
	}
	if fileNum != -1 {
		return &PrintFileStmt{
			FileNum: fileNum,
			Items:   items,
			Newline: newline,
		}, nil
	}
	return &PrintStmt{
		Items:   items,
		Newline: newline,
	}, nil
}

func isTerminator(tok *lexer.Token) bool {
	switch tok.Type {
	case lexer.Newline, lexer.Colon, lexer.Eof, lexer.Else:
		return true
	default:
		return false
	}
}

func (p *Parser) parseInput() (Stmt, error) {
	p.advance() // consume INPUT
	// Check for INPUT #n (file input)
	if p.peek().Type == lexer.Hash {
		p.advance() // consume #
		numTok := p.advance()
		if numTok.Type != lexer.Integer {
			return nil, fmt.Errorf("expected file number after #, got %v", numTok.Type)
		}
		fileNum := int32(numTok.Value.(int64))
		if p.peek().Type == lexer.Comma {
			p.advance() // consume comma after file number
		}
		var vars []string
		for p.peek().Type == lexer.Ident {
			nameTok := p.advance()
			vars = append(vars, nameTok.Value.(string))
			if p.peek().Type == lexer.Comma {
				p.advance()
			} else {
				break
			}
		}
		return &InputFileStmt{FileNum: fileNum, Vars: vars}, nil
	}
	var prompt *string
	var vars []string
	// Check for prompt string
	if p.peek().Type == lexer.String {
		strTok := p.advance()
		prompt = getStringVal(strTok)
		if p.peek().Type == lexer.Comma || p.peek().Type == lexer.Semicolon {
			p.advance()
		}
	}
	// Read variable names
	for p.peek().Type == lexer.Ident {
		nameTok := p.advance()
		vars = append(vars, nameTok.Value.(string))
		if p.peek().Type == lexer.Comma {
			p.advance()
		} else {
			break
		}
	}
	return &InputStmt{Prompt: prompt, Vars: vars}, nil
}

func getStringVal(tok *lexer.Token) *string {
	if s, ok := tok.Value.(string); ok {
		return &s
	}
	return nil
}

func (p *Parser) parseLineInput() (Stmt, error) {
	p.advance() // consume LINE
	if err := p.expect(lexer.Input); err != nil {
		return nil, err
	}
	var prompt *string
	// Check for prompt string
	if p.peek().Type == lexer.String {
		strTok := p.advance()
		prompt = getStringVal(strTok)
		if p.peek().Type == lexer.Comma || p.peek().Type == lexer.Semicolon {
			p.advance()
		}
	}
	varTok := p.advance()
	if varTok.Type != lexer.Ident {
		return nil, errors.New("expected variable name after LINE INPUT")
	}
	varName := varTok.Value.(string)
	return &LineInputStmt{Prompt: prompt, Var: varName}, nil
}

func (p *Parser) parseLet() (Stmt, error) {
	p.advance() // consume LET
	return p.parseAssignment()
}

func (p *Parser) parseAssignment() (Stmt, error) {
	nameTok := p.advance()
	if nameTok.Type != lexer.Ident {
		return nil, errors.New("expected variable name")
	}
	name := nameTok.Value.(string)
	// Check for array subscript
	var indices []Expr
	if p.peek().Type == lexer.LParen {
		p.advance()
		var err error
		indices, err = p.parseExprList()
		if err != nil {
			return nil, err
		}
		if err := p.expect(lexer.RParen); err != nil {
			return nil, err
		}
	}
	if err := p.expect(lexer.Eq); err != nil {
		return nil, err
	}
	value, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	return &LetStmt{
		Name:    name,
		Indices: indices,
		Value:   value,
	}, nil
}

func (p *Parser) parseAssignmentOrCall() (Stmt, error) {
	nameTok := p.advance()
	if nameTok.Type != lexer.Ident {
		return nil, errors.New("expected identifier")
	}
	name := nameTok.Value.(string)
	// Check for array subscript or function call
	if p.peek().Type == lexer.LParen {
		p.advance()
		args, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		if err := p.expect(lexer.RParen); err != nil {
			return nil, err
		}
		if p.peek().Type == lexer.Eq {
			// Array assignment
			p.advance()
			value, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			return &LetStmt{
				Name:    name,
				Indices: args,
				Value:   value,
			}, nil
		} else {
			// Subroutine call
			return &CallStmt{Name: name, Args: args}, nil
		}
	} else if p.peek().Type == lexer.Eq {
		// Simple assignment
		p.advance()
		value, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &LetStmt{
			Name:    name,
			Indices: nil,
			Value:   value,
		}, nil
	} else {
		// Subroutine call without parens
		var args []Expr
		for !isTerminator(p.peek()) {
			arg, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			args = append(args, arg)
			if p.peek().Type == lexer.Comma {
				p.advance()
			} else {
				break
			}
		}
		return &CallStmt{Name: name, Args: args}, nil
	}
}

func (p *Parser) parseIf() (Stmt, error) {
	p.advance() // consume IF
	condition, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.expect(lexer.Then); err != nil {
		return nil, err
	}
	// Check for single-line IF
	if p.peek().Type != lexer.Newline && p.peek().Type != lexer.Eof {
		// Single-line IF
		thenStmt, err := p.parseStatement()
		if err != nil {
			return nil, err
		}
		var elseBranch []Stmt
		if p.peek().Type == lexer.Else {
			p.advance()
			elseStmt, err := p.parseStatement()
			if err != nil {
				return nil, err
			}
			elseBranch = []Stmt{elseStmt}
		}
		return &IfStmt{
			Condition:  condition,
			ThenBranch: []Stmt{thenStmt},
			ElseBranch: elseBranch,
		}, nil
	}
	// Block IF - parse body, handling ELSEIF as nested IF
	p.skipNewlines()
	thenBranch, elseBranch, err := p.parseIfBody()
	if err != nil {
		return nil, err
	}
	return &IfStmt{
		Condition:  condition,
		ThenBranch: thenBranch,
		ElseBranch: elseBranch,
	}, nil
}

// / Parse the body of an IF block, returning (then_branch, else_branch)
// / Handles ELSEIF by constructing nested IF statements in else_branch
func (p *Parser) parseIfBody() ([]Stmt, []Stmt, error) {
	var body []Stmt
	for {
		stmtResult, err := p.parseStatement()
		if err == nil {
			body = append(body, stmtResult)
		} else if errors.Is(err, ErrEndIf) {
			return body, nil, nil
		} else if errors.Is(err, ErrElse) {
			// Parse ELSE body until END IF
			p.skipNewlines()
			var elseBody []Stmt
			for {
				stmtResult, err := p.parseStatement()
				if err == nil {
					elseBody = append(elseBody, stmtResult)
				} else if errors.Is(err, ErrEndIf) {
					break
				} else {
					return nil, nil, err
				}
				p.skipNewlines()
			}
			return body, elseBody, nil
		} else if errors.Is(err, ErrElseIf) {
			// Get the stored condition
			if p.lastElseIfCondition == nil {
				return nil, nil, errors.New("internal error: ELSEIF condition not stored")
			}
			elseifCondition := *p.lastElseIfCondition
			p.lastElseIfCondition = nil
			// Recursively parse the rest as a nested IF
			p.skipNewlines()
			nestedThen, nestedElse, err := p.parseIfBody()
			if err != nil {
				return nil, nil, err
			}
			nestedIf := &IfStmt{
				Condition:  elseifCondition,
				ThenBranch: nestedThen,
				ElseBranch: nestedElse,
			}
			return body, []Stmt{nestedIf}, nil
		} else {
			return nil, nil, err
		}
		p.skipNewlines()
	}
}

func (p *Parser) parseFor() (Stmt, error) {
	p.advance() // consume FOR
	varTok := p.advance()
	if varTok.Type != lexer.Ident {
		return nil, errors.New("expected variable name after FOR")
	}
	varName := varTok.Value.(string)
	if err := p.expect(lexer.Eq); err != nil {
		return nil, err
	}
	start, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.expect(lexer.To); err != nil {
		return nil, err
	}
	end, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	var step *Expr
	if p.peek().Type == lexer.Step {
		p.advance()
		s, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		step = &s
	}
	p.skipNewlines()
	var body []Stmt
	for {
		stmtResult, err := p.parseStatement()
		if err == nil {
			body = append(body, stmtResult)
		} else if errors.Is(err, ErrNext) {
			break
		} else {
			return nil, err
		}
		p.skipNewlines()
	}
	return &ForStmt{
		Var:   varName,
		Start: start,
		End:   end,
		Step:  step,
		Body:  body,
	}, nil
}

func (p *Parser) parseWhile() (Stmt, error) {
	p.advance() // consume WHILE
	condition, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	p.skipNewlines()
	var body []Stmt
	for {
		stmtResult, err := p.parseStatement()
		if err == nil {
			body = append(body, stmtResult)
		} else if errors.Is(err, ErrWend) {
			break
		} else {
			return nil, err
		}
		p.skipNewlines()
	}
	return &WhileStmt{Condition: condition, Body: body}, nil
}

func (p *Parser) parseDoLoop() (Stmt, error) {
	p.advance() // consume DO
	// Check for DO WHILE/UNTIL at start
	var condAtStart bool
	var isUntil bool
	var condition *Expr
	switch p.peek().Type {
	case lexer.While:
		p.advance()
		c, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		condition = &c
		condAtStart = true
		isUntil = false
	case lexer.Until:
		p.advance()
		c, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		condition = &c
		condAtStart = true
		isUntil = true
	default:
		condAtStart = false
		isUntil = false
		condition = nil
	}
	p.skipNewlines()
	var body []Stmt
	var endCondition *Expr
	var endIsUntil bool
	// Clear any previous loop condition
	p.lastLoopCondition = nil
	for {
		stmtResult, err := p.parseStatement()
		if err == nil {
			body = append(body, stmtResult)
		} else if errors.Is(err, ErrLoop) {
			break
		} else if errors.Is(err, ErrLoopWhile) {
			if p.lastLoopCondition != nil {
				endCondition = p.lastLoopCondition
			}
			endIsUntil = false
			break
		} else if errors.Is(err, ErrLoopUntil) {
			if p.lastLoopCondition != nil {
				endCondition = p.lastLoopCondition
			}
			endIsUntil = true
			break
		} else {
			return nil, err
		}
		p.skipNewlines()
	}
	// Use end condition if no start condition, or start condition takes precedence
	finalCondition := condition
	if finalCondition == nil {
		finalCondition = endCondition
	}
	finalIsUntil := isUntil
	if !condAtStart {
		finalIsUntil = endIsUntil
	}
	return &DoLoopStmt{
		Condition:   finalCondition,
		CondAtStart: condAtStart,
		IsUntil:     finalIsUntil,
		Body:        body,
	}, nil
}

func (p *Parser) parseSelectCase() (Stmt, error) {
	p.advance() // consume SELECT
	if err := p.expect(lexer.Case); err != nil {
		return nil, err
	}
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	p.skipNewlines()
	var cases []Case
	// Parse CASE blocks until END SELECT
	for {
		// Check for END SELECT
		if p.peek().Type == lexer.End || p.peek().Type == lexer.EndSelect {
			// Consume END SELECT
			if p.peek().Type == lexer.End {
				p.advance()
				if err := p.expect(lexer.Select); err != nil {
					return nil, err
				}
			} else {
				p.advance() // consume ENDSELECT
			}
			break
		}
		// Expect CASE keyword
		if err := p.expect(lexer.Case); err != nil {
			return nil, err
		}
		// Check for CASE ELSE
		var caseValue *Expr
		if p.peek().Type == lexer.Else {
			p.advance()
			caseValue = nil
		} else {
			cv, err := p.parseExpression()
			if err != nil {
				return nil, err
			}
			caseValue = &cv
		}
		p.skipNewlines()
		// Parse case body until next CASE or END SELECT
		var caseBody []Stmt
		for {
			// Check for terminators before parsing statement
			switch p.peek().Type {
			case lexer.Case, lexer.End, lexer.EndSelect, lexer.Eof:
				goto nextCase
			}
			stmtResult, err := p.parseStatement()
			if err != nil {
				return nil, err
			}
			caseBody = append(caseBody, stmtResult)
			p.skipNewlines()
		}
	nextCase:
		cases = append(cases, Case{Value: caseValue, Body: caseBody})
	}
	return &SelectCaseStmt{Expr: expr, Cases: cases}, nil
}

func (p *Parser) parseGoto() (Stmt, error) {
	p.advance() // consume GOTO
	target, err := p.parseGotoTarget()
	if err != nil {
		return nil, err
	}
	return &GotoStmt{Target: target}, nil
}

func (p *Parser) parseGosub() (Stmt, error) {
	p.advance() // consume GOSUB
	target, err := p.parseGotoTarget()
	if err != nil {
		return nil, err
	}
	return &GosubStmt{Target: target}, nil
}

func (p *Parser) parseGotoTarget() (GotoTarget, error) {
	tok := p.advance()
	switch tok.Type {
	case lexer.Integer, lexer.LineNumber:
		num := uint32(tok.Value.(int64))
		return GotoTarget{IsLine: true, Line: num}, nil
	case lexer.Ident:
		return GotoTarget{IsLine: false, Label: tok.Value.(string)}, nil
	default:
		return GotoTarget{}, fmt.Errorf("expected line number or label, got %v", tok.Type)
	}
}

func (p *Parser) parseOnGoto() (Stmt, error) {
	p.advance() // consume ON
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if err := p.expect(lexer.Goto); err != nil {
		return nil, err
	}
	var targets []GotoTarget
	for {
		target, err := p.parseGotoTarget()
		if err != nil {
			return nil, err
		}
		targets = append(targets, target)
		if p.peek().Type == lexer.Comma {
			p.advance()
		} else {
			break
		}
	}
	return &OnGotoStmt{Expr: expr, Targets: targets}, nil
}

func (p *Parser) parseDim() (Stmt, error) {
	p.advance() // consume DIM
	var arrays []ArrayDecl
	for {
		nameTok := p.advance()
		if nameTok.Type != lexer.Ident {
			return nil, errors.New("expected array name after DIM")
		}
		name := nameTok.Value.(string)
		if err := p.expect(lexer.LParen); err != nil {
			return nil, err
		}
		dims, err := p.parseExprList()
		if err != nil {
			return nil, err
		}
		if err := p.expect(lexer.RParen); err != nil {
			return nil, err
		}
		arrays = append(arrays, ArrayDecl{Name: name, Dimensions: dims})
		if p.peek().Type == lexer.Comma {
			p.advance()
		} else {
			break
		}
	}
	return &DimStmt{Arrays: arrays}, nil
}

func (p *Parser) parseSub() (Stmt, error) {
	p.advance() // consume SUB
	nameTok := p.advance()
	if nameTok.Type != lexer.Ident {
		return nil, errors.New("expected subroutine name")
	}
	name := nameTok.Value.(string)
	var params []string
	if p.peek().Type == lexer.LParen {
		p.advance()
		var err error
		params, err = p.parseParamList()
		if err != nil {
			return nil, err
		}
		if err := p.expect(lexer.RParen); err != nil {
			return nil, err
		}
	}
	p.skipNewlines()
	var body []Stmt
	for {
		stmtResult, err := p.parseStatement()
		if err == nil {
			body = append(body, stmtResult)
		} else if errors.Is(err, ErrEndSub) {
			break
		} else {
			return nil, err
		}
		p.skipNewlines()
	}
	return &SubStmt{Name: name, Params: params, Body: body}, nil
}

func (p *Parser) parseFunction() (Stmt, error) {
	p.advance() // consume FUNCTION
	nameTok := p.advance()
	if nameTok.Type != lexer.Ident {
		return nil, errors.New("expected function name")
	}
	name := nameTok.Value.(string)
	var params []string
	if p.peek().Type == lexer.LParen {
		p.advance()
		var err error
		params, err = p.parseParamList()
		if err != nil {
			return nil, err
		}
		if err := p.expect(lexer.RParen); err != nil {
			return nil, err
		}
	}
	p.skipNewlines()
	var body []Stmt
	for {
		stmtResult, err := p.parseStatement()
		if err == nil {
			body = append(body, stmtResult)
		} else if errors.Is(err, ErrEndFunction) {
			break
		} else {
			return nil, err
		}
		p.skipNewlines()
	}
	return &FunctionStmt{Name: name, Params: params, Body: body}, nil
}

func (p *Parser) parseParamList() ([]string, error) {
	var params []string
	for p.peek().Type == lexer.Ident {
		nameTok := p.advance()
		params = append(params, nameTok.Value.(string))
		if p.peek().Type == lexer.Comma {
			p.advance()
		} else {
			break
		}
	}
	return params, nil
}

func (p *Parser) parseData() (Stmt, error) {
	p.advance() // consume DATA
	var values []LiteralValue
	for {
		switch p.peek().Type {
		case lexer.Integer:
			iTok := p.advance()
			val := iTok.Value.(int64)
			values = append(values, LiteralValue{IntVal: val})
		case lexer.Float:
			fTok := p.advance()
			val := fTok.Value.(float64)
			values = append(values, LiteralValue{FloatVal: val})
		case lexer.String:
			sTok := p.advance()
			val := sTok.Value.(string)
			values = append(values, LiteralValue{StringVal: val})
		case lexer.Minus:
			p.advance()
			nextTok := p.advance()
			switch nextTok.Type {
			case lexer.Integer:
				val := -nextTok.Value.(int64)
				values = append(values, LiteralValue{IntVal: val})
			case lexer.Float:
				val := -nextTok.Value.(float64)
				values = append(values, LiteralValue{FloatVal: val})
			default:
				return nil, errors.New("expected number after minus in DATA")
			}
		default:
			goto done
		}
		if p.peek().Type == lexer.Comma {
			p.advance()
		} else {
			goto done
		}
	}
done:
	return &DataStmt{Values: values}, nil
}

func (p *Parser) parseRead() (Stmt, error) {
	p.advance() // consume READ
	var vars []string
	for p.peek().Type == lexer.Ident {
		nameTok := p.advance()
		vars = append(vars, nameTok.Value.(string))
		if p.peek().Type == lexer.Comma {
			p.advance()
		} else {
			break
		}
	}
	return &ReadStmt{Vars: vars}, nil
}

func (p *Parser) parseRestore() (Stmt, error) {
	p.advance() // consume RESTORE
	var target *GotoTarget
	if p.peek().Type == lexer.Integer || p.peek().Type == lexer.Ident {
		t, err := p.parseGotoTarget()
		if err != nil {
			return nil, err
		}
		target = &t
	}
	return &RestoreStmt{Target: target}, nil
}

func (p *Parser) parseOpen() (Stmt, error) {
	p.advance() // consume OPEN
	filename, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	// Expect FOR
	if err := p.expect(lexer.For); err != nil { // Note: In Rust it's Token::For, but in lexer it's not defined? Assume it's there or adjust
		return nil, err
	}
	// Parse mode (INPUT, OUTPUT, APPEND)
	var mode FileMode
	switch p.peek().Type {
	case lexer.Input:
		p.advance()
		mode = FileModeInput
	case lexer.Output:
		p.advance()
		mode = FileModeOutput
	case lexer.Append:
		p.advance()
		mode = FileModeAppend
	default:
		return nil, fmt.Errorf("expected INPUT, OUTPUT, or APPEND, got %v", p.peek().Type)
	}
	// Expect AS
	if err := p.expect(lexer.As); err != nil {
		return nil, err
	}
	// Expect #n
	if err := p.expect(lexer.Hash); err != nil {
		return nil, err
	}
	numTok := p.advance()
	if numTok.Type != lexer.Integer {
		return nil, fmt.Errorf("expected file number after #, got %v", numTok.Type)
	}
	fileNum := int32(numTok.Value.(int64))
	return &OpenStmt{
		Filename: filename,
		Mode:     mode,
		FileNum:  fileNum,
	}, nil
}

func (p *Parser) parseClose() (Stmt, error) {
	p.advance() // consume CLOSE
	// Expect #n
	if err := p.expect(lexer.Hash); err != nil {
		return nil, err
	}
	numTok := p.advance()
	if numTok.Type != lexer.Integer {
		return nil, fmt.Errorf("expected file number after #, got %v", numTok.Type)
	}
	fileNum := int32(numTok.Value.(int64))
	return &CloseStmt{FileNum: fileNum}, nil
}
