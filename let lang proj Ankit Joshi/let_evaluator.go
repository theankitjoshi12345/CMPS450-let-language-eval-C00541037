package main

import (
	"fmt"
	"strconv"
)

type Binding struct {
	varname string
	value   int
}

func evaluate(node *astNode, environment []Binding) (int, error) {
	node.evaluated = true
	node.env = cloneEnvironment(environment)

	var result int
	switch node.kind {
	case "ConstExp":
		value, err := strconv.Atoi(node.value)
		if err != nil {
			return 0, fmt.Errorf("invalid integer %q: %w", node.value, err)
		}
		result = value
	case "VarExp":
		value, found := lookup(node.value, environment)
		if !found {
			return 0, fmt.Errorf("unbound identifier %q", node.value)
		}
		result = value
	case "DiffExp":
		left, err := evaluate(node.children[0], environment)
		if err != nil {
			return 0, err
		}
		right, err := evaluate(node.children[1], environment)
		if err != nil {
			return 0, err
		}
		result = left - right
	case "IsZeroExp":
		value, err := evaluate(node.children[0], environment)
		if err != nil {
			return 0, err
		}
		if value == 0 {
			result = 1
		}
	case "IfExp":
		condition, err := evaluate(node.children[0], environment)
		if err != nil {
			return 0, err
		}
		selected := 2
		if condition != 0 {
			selected = 1
		}
		markUnevaluatedEnvironment(node.children[3-selected], environment)
		result, err = evaluate(node.children[selected], environment)
		if err != nil {
			return 0, err
		}
	case "LetExp":
		boundValue, err := evaluate(node.children[0], environment)
		if err != nil {
			return 0, err
		}
		extended := make([]Binding, 1, len(environment)+1)
		extended[0] = Binding{varname: node.value, value: boundValue}
		extended = append(extended, environment...)
		result, err = evaluate(node.children[1], extended)
		if err != nil {
			return 0, err
		}
	default:
		return 0, fmt.Errorf("unknown AST node type %q", node.kind)
	}
	node.result = result
	node.hasResult = true
	return result, nil
}

func lookup(name string, environment []Binding) (int, bool) {
	for _, binding := range environment {
		if binding.varname == name {
			return binding.value, true
		}
	}
	return 0, false
}

func cloneEnvironment(environment []Binding) []Binding {
	return append([]Binding(nil), environment...)
}

func markUnevaluatedEnvironment(node *astNode, environment []Binding) {
	node.env = cloneEnvironment(environment)
	for _, child := range node.children {
		markUnevaluatedEnvironment(child, environment)
	}
}

func formatEnvironment(environment []Binding) string {
	result := "["
	for i, binding := range environment {
		if i > 0 {
			result += " "
		}
		result += fmt.Sprintf("(%s %d)", binding.varname, binding.value)
	}
	return result + "]"
}
