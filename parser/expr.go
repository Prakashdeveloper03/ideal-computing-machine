package parser

import (
	"fmt"
	"x64go/lexer"
)

// Expression parsing with precedence climbing
func (p *Parser) parseExpression() (Expr, error) {
	return p.parsePrec(1) // Start at lowest precedence
}

// / Precedence-climbing parser for binary expressions
// / min_prec: minimum precedence level to parse at this level
func (p *Parser) parsePrec(minPrec uint8) (Expr, error) {
	// Handle NOT prefix operator (binds tighter than binary ops)
	var left Expr
	if p.peek().Type == lexer.Not {
		p.advance()
		operand, err := p.parsePrec(minPrec) // NOT is right-associative
		if err != nil {
			return nil, err
		}
		left = &UnaryExpr{
			Op:      UnaryOpNot,
			Operand: operand,
		}
	} else {
		var err error
		left, err = p.parseUnary()
		if err != nil {
			return nil, err
		}
	}
	// Parse binary operators with precedence climbing
	for {
		prec, op, ok := binaryOpInfo(p.peek())
		if !ok || prec < minPrec {
			break
		}
		p.advance()
		// Power is right-associative; others are left-associative
		nextMin := prec
		if op != BinaryOpPow {
			nextMin = prec + 1
		}
		right, err := p.parsePrec(nextMin)
		if err != nil {
			return nil, err
		}
		left = &BinaryExpr{
			Op:    op,
			Left:  left,
			Right: right,
		}
	}
	return left, nil
}

func (p *Parser) parseUnary() (Expr, error) {
	switch p.peek().Type {
	case lexer.Minus:
		p.advance()
		operand, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return &UnaryExpr{
			Op:      UnaryOpNeg,
			Operand: operand,
		}, nil
	case lexer.Plus:
		p.advance()
		return p.parseUnary()
	default:
		return p.parsePrimary()
	}
}

func (p *Parser) parsePrimary() (Expr, error) {
	tok := p.peek()
	switch tok.Type {
	case lexer.Integer:
		p.advance()
		return NewLiteralInteger(tok.Value.(int64)), nil
	case lexer.Float:
		p.advance()
		return NewLiteralFloat(tok.Value.(float64)), nil
	case lexer.String:
		p.advance()
		return NewLiteralString(tok.Value.(string)), nil
	case lexer.Ident:
		p.advance()
		name := tok.Value.(string)
		if p.peek().Type == lexer.LParen {
			p.advance()
			args, err := p.parseExprList()
			if err != nil {
				return nil, err
			}
			if err := p.expect(lexer.RParen); err != nil {
				return nil, err
			}
			// Could be array access or function call
			// We'll treat everything as function call for now
			// and distinguish during codegen based on known functions
			return &FnCallExpr{Name: name, Args: args}, nil
		} else {
			return &VariableExpr{Name: name}, nil
		}
	case lexer.LParen:
		p.advance()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expect(lexer.RParen); err != nil {
			return nil, err
		}
		return expr, nil
	default:
		return nil, fmt.Errorf("unexpected token in expression: %v", tok.Type)
	}
}

func (p *Parser) parseExprList() ([]Expr, error) {
	var exprs []Expr
	if p.peek().Type == lexer.RParen {
		return exprs, nil
	}
	expr, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	exprs = append(exprs, expr)
	for p.peek().Type == lexer.Comma {
		p.advance()
		expr, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		exprs = append(exprs, expr)
	}
	return exprs, nil
}
