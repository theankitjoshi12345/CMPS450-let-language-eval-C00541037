package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type Token struct {
	kind  string
	value string
}

func scan(source string) ([]Token, error) {
	runes := []rune(source)
	tokens := make([]Token, 0)
	for i := 0; i < len(runes); {
		ch := runes[i]
		if unicode.IsSpace(ch) {
			i++
			continue
		}

		switch ch {
		case '(', ')', ',', '=':
			tokens = append(tokens, Token{kind: string(ch), value: string(ch)})
			i++
		default:
			if unicode.IsLetter(ch) || ch == '_' {
				start := i
				i++
				for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
					i++
				}
				value := string(runes[start:i])
				kind := value
				switch value {
				case "minus", "iszero", "if", "then", "else", "let", "in":
				default:
					kind = "identifier"
				}
				tokens = append(tokens, Token{kind: kind, value: value})
			} else if unicode.IsDigit(ch) {
				start := i
				i++
				for i < len(runes) && unicode.IsDigit(runes[i]) {
					i++
				}
				value := string(runes[start:i])
				if _, err := strconv.Atoi(value); err != nil {
					return nil, fmt.Errorf("integer %q is out of range", value)
				}
				tokens = append(tokens, Token{kind: "integer", value: value})
			} else {
				return nil, fmt.Errorf("unexpected character %q at position %d", ch, i)
			}
		}
	}
	return tokens, nil
}

func (token Token) String() string {
	return strings.TrimSpace(token.kind + " " + token.value)
}
