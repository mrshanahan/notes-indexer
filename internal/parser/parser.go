package parser

import (
	"fmt"

	"mrshanahan.com/notes-indexer/internal/grammar"
)

type MDGrammarRuleInstance interface {
	GetType() grammar.MDGrammarRuleType
}

type MDToken interface {
	GetGrammarName() string
}

func Parse(rules map[string]grammar.MDGrammarRuleDef, tokens []MDToken) (MDGrammarRuleInstance, error) {
	roots := []string{}
	for name, rule := range rules {
		if rule.IsRoot {
			roots = append(roots, name)
		}
	}
	if len(roots) == 0 {
		return nil, fmt.Errorf("invalid grammar rules - no root rule found")
	} else if len(roots) > 1 {
		return nil, fmt.Errorf("invalid grammar rules - multiple root rules found: %v", roots)
	}

	return nil, nil
}
