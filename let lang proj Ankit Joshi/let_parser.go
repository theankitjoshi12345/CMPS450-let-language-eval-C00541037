package main

import (
	"fmt"
	"strconv"
)

type astNode struct {
	kind      string
	value     string
	children  []*astNode
	env       []Binding
	result    int
	hasResult bool
	evaluated bool
}

type parser struct {
	tokens []Token
	pos    int
}

func parse(tokens []Token) (*astNode, error) {
	p := &parser{tokens: tokens}
	root, err := p.parseExpression()
	if err != nil {
		return nil, err
	}
	if p.pos != len(p.tokens) {
		return nil, fmt.Errorf("unexpected token %q after complete expression", p.tokens[p.pos].value)
	}
	return root, nil
}

func (p *parser) parseExpression() (*astNode, error) {
	if p.pos >= len(p.tokens) {
		return nil, fmt.Errorf("expected an expression, reached end of input")
	}

	token := p.tokens[p.pos]
	p.pos++
	switch token.kind {
	case "integer":
		if _, err := strconv.Atoi(token.value); err != nil {
			return nil, fmt.Errorf("integer %q is out of range", token.value)
		}
		return &astNode{kind: "ConstExp", value: token.value}, nil
	case "identifier":
		return &astNode{kind: "VarExp", value: token.value}, nil
	case "minus":
		if err := p.expect("("); err != nil {
			return nil, err
		}
		left, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expect(","); err != nil {
			return nil, err
		}
		right, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		return &astNode{kind: "DiffExp", children: []*astNode{left, right}}, nil
	case "iszero":
		if err := p.expect("("); err != nil {
			return nil, err
		}
		expression, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expect(")"); err != nil {
			return nil, err
		}
		return &astNode{kind: "IsZeroExp", children: []*astNode{expression}}, nil
	case "if":
		condition, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expect("then"); err != nil {
			return nil, err
		}
		thenBranch, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expect("else"); err != nil {
			return nil, err
		}
		elseBranch, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &astNode{kind: "IfExp", children: []*astNode{condition, thenBranch, elseBranch}}, nil
	case "let":
		if p.pos >= len(p.tokens) || p.tokens[p.pos].kind != "identifier" {
			return nil, fmt.Errorf("expected identifier after let")
		}
		name := p.tokens[p.pos].value
		p.pos++
		if err := p.expect("="); err != nil {
			return nil, err
		}
		boundExpression, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		if err := p.expect("in"); err != nil {
			return nil, err
		}
		body, err := p.parseExpression()
		if err != nil {
			return nil, err
		}
		return &astNode{
			kind:     "LetExp",
			value:    name,
			children: []*astNode{boundExpression, body},
		}, nil
	default:
		return nil, fmt.Errorf("unexpected token %q where an expression was expected", token.value)
	}
}

func (p *parser) expect(kind string) error {
	if p.pos >= len(p.tokens) {
		return fmt.Errorf("expected %q, reached end of input", kind)
	}
	if p.tokens[p.pos].kind != kind {
		return fmt.Errorf("expected %q, got %q", kind, p.tokens[p.pos].value)
	}
	p.pos++
	return nil
}

func printTree(root *astNode, includeEnvironment bool) {
	printNode(root, 0, includeEnvironment, false)
}

func printNode(node *astNode, indent int, includeEnvironment, trailingComma bool) {
	prefix := indentation(indent)
	if includeEnvironment {
		if node.evaluated {
			fmt.Printf("%s%s {env=%s", prefix, node.kind, formatEnvironment(node.env))
			if node.hasResult {
				fmt.Printf(", val=%d", node.result)
			}
			fmt.Println("}(")
		} else {
			fmt.Printf("%s%s {env=%s, not evaluated}(\n", prefix, node.kind, formatEnvironment(node.env))
		}
	} else {
		fmt.Printf("%s%s(\n", prefix, node.kind)
	}

	if node.kind == "LetExp" {
		fmt.Printf("%s    %q,\n", prefix, node.value)
	}
	if node.kind == "VarExp" {
		fmt.Printf("%s    %q\n", prefix, node.value)
	}
	if node.kind == "ConstExp" {
		fmt.Printf("%s    %s\n", prefix, node.value)
	}
	for i, child := range node.children {
		printNode(child, indent+1, includeEnvironment, i < len(node.children)-1)
	}
	if trailingComma {
		fmt.Printf("%s),\n", prefix)
	} else {
		fmt.Printf("%s)\n", prefix)
	}
}

func indentation(level int) string {
	result := ""
	for i := 0; i < level; i++ {
		result += "    "
	}
	return result
}
