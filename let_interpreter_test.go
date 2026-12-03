package main

import "testing"

func TestAssignmentExamples(t *testing.T) {
	tests := []struct {
		name     string
		program  string
		expected int
	}{
		{
			name: "let shadowing",
			program: `let x = 7
in let y = 2
in let y = let x = minus(x, 1)
in minus(x, y)
in minus(minus(x, 8), y)`,
			expected: -5,
		},
		{
			name: "if then branch",
			program: `let x = 11
in let y = 20
in if iszero(minus(x, 11)) then minus(y, 2) else minus(y, 4)`,
			expected: 18,
		},
		{
			name: "if else branch",
			program: `let x = 10
in let y = 20
in if iszero(minus(x, 11)) then minus(y, 2) else minus(y, 4)`,
			expected: 16,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			tokens, err := scan(test.program)
			if err != nil {
				t.Fatalf("scan() error = %v", err)
			}
			root, err := parse(tokens)
			if err != nil {
				t.Fatalf("parse() error = %v", err)
			}
			got, err := evaluate(root, nil)
			if err != nil {
				t.Fatalf("evaluate() error = %v", err)
			}
			if got != test.expected {
				t.Fatalf("evaluate() = %d, want %d", got, test.expected)
			}
		})
	}
}

func TestUnboundIdentifierIsAnError(t *testing.T) {
	tokens, err := scan("missing")
	if err != nil {
		t.Fatalf("scan() error = %v", err)
	}
	root, err := parse(tokens)
	if err != nil {
		t.Fatalf("parse() error = %v", err)
	}
	if _, err := evaluate(root, nil); err == nil {
		t.Fatal("evaluate() succeeded for an unbound identifier")
	}
}
