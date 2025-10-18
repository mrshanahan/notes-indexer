package grammar

import (
	"fmt"
	"strings"

	"mrshanahan.com/notes-indexer/internal/util"
)

type mdGrammarRuleType int

const (
	RULE_TOKEN mdGrammarRuleType = iota
	RULE_REF
	RULE_ATMOSTONE
	RULE_UNION
	RULE_PRODUCT
	RULE_ZEROPLUS
	RULE_ONEPLUS
	RULE_LITERAL
	RULE_CUSTOMREPEAT
	RULE_DEFINITION
	RULE_GROUP_REFERENCE
	RULE_GROUP_DEFINITION
)

var mdGrammarRuleTypeNames map[mdGrammarRuleType]string = map[mdGrammarRuleType]string{
	RULE_TOKEN:            "TOKEN",
	RULE_REF:              "RULE",
	RULE_ATMOSTONE:        "OPTIONS",
	RULE_UNION:            "UNION",
	RULE_PRODUCT:          "PRODUCT",
	RULE_ZEROPLUS:         "ZERO_PLUS",
	RULE_ONEPLUS:          "ONE_PLUS",
	RULE_LITERAL:          "LITERAL",
	RULE_CUSTOMREPEAT:     "CUSTOM_REPEAT",
	RULE_DEFINITION:       "DEFINITION",
	RULE_GROUP_REFERENCE:  "GROUP",
	RULE_GROUP_DEFINITION: "GROUPDEF",
}

func (t mdGrammarRuleType) String() string {
	return mdGrammarRuleTypeNames[t]
}

type mdGrammarRule interface {
	GetType() mdGrammarRuleType
}

type mdTokenRule struct {
	tokenType string
}

func (r *mdTokenRule) GetType() mdGrammarRuleType { return RULE_TOKEN }

func (r *mdTokenRule) String() string { return fmt.Sprintf("TOKEN(%v)", r.tokenType) }

type mdRefRule struct {
	name string
}

func (r *mdRefRule) GetType() mdGrammarRuleType { return RULE_REF }

func (r *mdRefRule) String() string { return fmt.Sprintf("RULE(%v)", r.name) }

type mdAtMostOneRule struct {
	term mdGrammarRule
}

func (r *mdAtMostOneRule) GetType() mdGrammarRuleType { return RULE_ATMOSTONE }

func (r *mdAtMostOneRule) String() string { return fmt.Sprintf("(%v)?", r.term) }

type mdUnionRule struct {
	terms []mdGrammarRule
}

func (r *mdUnionRule) GetType() mdGrammarRuleType { return RULE_UNION }

func (r *mdUnionRule) String() string {
	strTerms := util.Map(r.terms, func(t mdGrammarRule) string { return fmt.Sprintf("%v", t) })
	return strings.Join(strTerms, " | ")
}

type mdProductRule struct {
	terms []mdGrammarRule
}

func (r *mdProductRule) GetType() mdGrammarRuleType { return RULE_PRODUCT }

func (r *mdProductRule) String() string {
	strTerms := util.Map(r.terms, func(t mdGrammarRule) string { return fmt.Sprintf("%v", t) })
	return fmt.Sprintf("PROD(%s)", strings.Join(strTerms, " "))
}

type mdZeroPlusRule struct {
	term mdGrammarRule
}

func (r *mdZeroPlusRule) GetType() mdGrammarRuleType { return RULE_ZEROPLUS }

func (r *mdZeroPlusRule) String() string {
	return fmt.Sprintf("(%v)*", r.term)
}

type mdOnePlusRule struct {
	term mdGrammarRule
}

func (r *mdOnePlusRule) GetType() mdGrammarRuleType { return RULE_ONEPLUS }

func (r *mdOnePlusRule) String() string {
	return fmt.Sprintf("(%v)+", r.term)
}

type mdCustomRepeatRule struct {
	term mdGrammarRule
	from int
	to   int
}

func (r *mdCustomRepeatRule) GetType() mdGrammarRuleType { return RULE_CUSTOMREPEAT }

func (r *mdCustomRepeatRule) String() string {
	return fmt.Sprintf("(%v){%d,%d}", r.term, r.from, r.to)
}

type mdLiteralRule struct {
	value string
}

func (r *mdLiteralRule) GetType() mdGrammarRuleType { return RULE_LITERAL }

func (r *mdLiteralRule) String() string { return fmt.Sprintf("'%s'", r.value) }

type mdDefinition struct {
	name string
	rule mdGrammarRule
}

func (r *mdDefinition) GetType() mdGrammarRuleType { return RULE_DEFINITION }

func (r *mdDefinition) String() string { return fmt.Sprintf("DEFN(%s): %v", r.name, r.rule) }

type mdGroupReferenceRule struct {
	name string
}

func (r *mdGroupReferenceRule) GetType() mdGrammarRuleType { return RULE_GROUP_REFERENCE }

func (r *mdGroupReferenceRule) String() string { return fmt.Sprintf("<%s>)", r.name) }

type mdGroupDefinitionRule struct {
	name string
	rule mdGrammarRule
}

func (r *mdGroupDefinitionRule) GetType() mdGrammarRuleType { return RULE_GROUP_DEFINITION }

func (r *mdGroupDefinitionRule) String() string { return fmt.Sprintf("(<%s>:%v)", r.name, r.rule) }

func parseGrammarRules(rules string) (map[string]mdGrammarRule, error) {
	var err error
	tokens, err := tokenize(rules)
	if err != nil {
		return nil, fmt.Errorf("failed to tokenize: %w", err)
	}

	ruleMap := map[string]mdGrammarRule{}

	i := 0
	var rule mdGrammarRule
	rule, i, err = parseRuleDefinition(i, tokens)
	for err == nil && i <= len(tokens)-1 {
		ruleDef := rule.(*mdDefinition)
		ruleMap[ruleDef.name] = ruleDef.rule
		rule, i, err = parseRuleDefinition(i, tokens)
	}

	if err != nil {
		return ruleMap, fmt.Errorf("failed to parse rule definition: %w", err)
	}

	ruleDef := rule.(*mdDefinition)
	ruleMap[ruleDef.name] = ruleDef.rule
	return ruleMap, nil
}

// Where are numeric literals valid?
// - Function rule invocation
// - Pattern range indicator

func parseRuleDefinition(i int, tokens []mdGrammarRuleToken) (mdGrammarRule, int, error) {
	if i+1 >= len(tokens)-1 {
		return nil, i, fmt.Errorf("not enough tokens remaining to consume rule definition")
	}

	fst, snd := tokens[i], tokens[i+1]
	if fst.GetType() != RULE_TOKEN_RULE_NAME || snd.GetType() != RULE_TOKEN_COLON {
		return nil, i, fmt.Errorf("expected rule definition name, got %v %v", fst, snd)
	}

	ruleDefName := fst.(*mdGrammarRuleRuleName).Name

	var rule mdGrammarRule
	var err error
	rule, i, err = parseGrammarRule(i+2, tokens, 0)
	if err != nil {
		return nil, i + 2, fmt.Errorf("could not parse rule defined by definition %s: %w", ruleDefName, err)
	}
	return &mdDefinition{ruleDefName, rule}, i, nil
}

func parseGrammarRule(i int, tokens []mdGrammarRuleToken, nestedLevel int) (mdGrammarRule, int, error) {
	rule, continueProcessing, i, err := parseGrammarSubRule(i, tokens, nestedLevel)
	if err != nil || i > len(tokens)-1 {
		return rule, i, err
	}

	if continueProcessing {
		// Sub-group completed due to hitting top-level OR - send it back in until no more ORs
		unionsubrule := &mdUnionRule{[]mdGrammarRule{rule}}
		for continueProcessing && i <= len(tokens)-1 {
			rule, continueProcessing, i, err = parseGrammarSubRule(i, tokens, nestedLevel)
			if err != nil {
				return nil, i, err
			}
			unionsubrule.terms = append(unionsubrule.terms, rule)
		}
		rule = unionsubrule
	}

	return rule, i, nil
}

// This function will pass back up in a few scenarios:
// - No more tokens
// - Next tokens indicate a new rule definition (error if nestedLevel > 0)
// - Next token is an OR
// - Next token is a close paren (error if nestedLevel = 0)
func parseGrammarSubRule(i int, tokens []mdGrammarRuleToken, nestedLevel int) (mdGrammarRule, bool, int, error) {
	// TODO: Named groups
	subrule := &mdProductRule{[]mdGrammarRule{}}
	var rule mdGrammarRule
	var err error

	for i <= len(tokens)-1 {
		t := tokens[i]
		switch t.GetType() {
		// Valid tokens at this point:
		// - Char literals
		// - Token name
		// - Rule name
		// - OR
		// - Open paren
		// - Close paren
		case RULE_TOKEN_CHAR_LITERAL:
			literal := t.(*mdGrammarRuleCharLiteral)
			rule = &mdLiteralRule{literal.Value}
			i += 1
			// i pointing to next token
		case RULE_TOKEN_TOKEN_NAME:
			// TODO: Could also be builtin function
			token := t.(*mdGrammarRuleTokenName)
			rule = &mdTokenRule{token.Name}
			i += 1
			// i pointing to next token
		case RULE_TOKEN_OPEN_BRACKET:
			if i+2 > len(tokens)-1 {
				return returnSingleChildOrParentRule(subrule), false, i, fmt.Errorf("expected rest of group ref, got EOF")
			}
			ruleToken, closeBracketToken := tokens[i+1], tokens[i+2]
			if ruleToken.GetType() != RULE_TOKEN_RULE_NAME || closeBracketToken.GetType() != RULE_TOKEN_CLOSE_BRACKET {
				return returnSingleChildOrParentRule(subrule), false, i, fmt.Errorf("expected rest of group ref, got %v %v", ruleToken, closeBracketToken)
			}
			i += 3
			ruleRef := ruleToken.(*mdGrammarRuleRuleName)
			rule = &mdGroupReferenceRule{ruleRef.Name}
			// i pointing to next token
		case RULE_TOKEN_RULE_NAME:
			ref := t.(*mdGrammarRuleRuleName)
			rule = &mdRefRule{ref.Name}
			next := tokens[i+1]
			if next.GetType() == RULE_TOKEN_OPEN_PAREN {
				// TODO: handle function rule invocation or function rule definition
				// NB: This could also be a subgroup. Need to explicitly check
			} else if next.GetType() == RULE_TOKEN_COLON {
				// end of rule - check exit conditions & return total rule
				goto endOfRule
			}
			// else, just keep going
			i += 1
			// i pointing to next token
		case RULE_TOKEN_OPEN_PAREN:
			var groupName string
			groupName, i = tryParseGroupDefinition(i+1, tokens)
			rule, i, err = parseGrammarRule(i, tokens, nestedLevel+1)
			if err != nil {
				return returnSingleChildOrParentRule(subrule), false, i, err
			}
			if groupName != "" {
				rule = &mdGroupDefinitionRule{groupName, rule}
			}
			// only possibility here is RULE_TOKEN_CLOSE_PAREN
			// i pointing to next token after close paren
		case RULE_TOKEN_CLOSE_PAREN:
			if nestedLevel <= 0 {
				return subrule, false, i, fmt.Errorf("unexpected token - got closed paren without matching open paren")
			}
			return returnSingleChildOrParentRule(subrule), false, i + 1, nil
		case RULE_TOKEN_OR:
			return returnSingleChildOrParentRule(subrule), true, i + 1, nil
		default:
			return nil, false, i, fmt.Errorf("unexpected token: %v", t)
		}

		// i += 1
		var modRule mdGrammarRule
		modRule, i, err = tryParseTermModifiers(rule, i, tokens)
		if err != nil {
			return nil, false, i, err
		}

		subrule.terms = append(subrule.terms, modRule)
	}

endOfRule:

	parsedRule := returnSingleChildOrParentRule(subrule)
	if nestedLevel > 0 {
		return parsedRule, false, i, fmt.Errorf("unexpected end of rules - missing %d closing parentheses", nestedLevel)
	}
	return parsedRule, false, i, nil
}

// TODO: Standarize where i is pointing to on exit - final token, or next token?

func returnSingleChildOrParentRule(rule *mdProductRule) mdGrammarRule {
	if len(rule.terms) == 1 {
		return rule.terms[0]
	}
	return rule
}

func tryParseGroupDefinition(i int, tokens []mdGrammarRuleToken) (string, int) {
	if i+3 > len(tokens)-1 {
		return "", i
	}

	first, second, third, fourth := tokens[i], tokens[i+1], tokens[i+2], tokens[i+3]
	if first.GetType() != RULE_TOKEN_OPEN_BRACKET ||
		second.GetType() != RULE_TOKEN_RULE_NAME ||
		third.GetType() != RULE_TOKEN_CLOSE_BRACKET ||
		fourth.GetType() != RULE_TOKEN_COLON {
		return "", i
	}

	ruleName := second.(*mdGrammarRuleRuleName)
	return ruleName.Name, i + 4
}

// Parse modifiers following a valid term, e.g. ?, *, +, {1,3}, etc.
// If nothing matches then just return the same rule at the same index
func tryParseTermModifiers(rule mdGrammarRule, i int, tokens []mdGrammarRuleToken) (mdGrammarRule, int, error) {
	if i > len(tokens)-1 {
		return rule, i, nil
	}

	t := tokens[i]
	switch t.GetType() {
	// Valid tokens here:
	// - ?
	// - *
	// - +
	// - {n,m}
	case RULE_TOKEN_ATMOSTONE:
		return &mdAtMostOneRule{rule}, i + 1, nil
	case RULE_TOKEN_ZEROPLUS:
		return &mdZeroPlusRule{rule}, i + 1, nil
	case RULE_TOKEN_ONEPLUS:
		return &mdOnePlusRule{rule}, i + 1, nil
	case RULE_TOKEN_OPEN_BRACE:
		return parseCustomRepeat(rule, i+1, tokens)
	default:
		return rule, i, nil
	}
}

// Parse invocation block, e.g. (1, len(<INDENT>))
func parseFunctionRuleInvocation(i int, tokens []mdGrammarRuleToken) (mdGrammarRule, int, error) {
	return nil, i, nil
}

// Parse repeat pattern indicator, e.g. {1,3}
func parseCustomRepeat(rule mdGrammarRule, i int, tokens []mdGrammarRuleToken) (mdGrammarRule, int, error) {
	if i+3 > len(tokens)-1 {
		return rule, i, fmt.Errorf("unexpected EOF while attempting to parse custom repeat block")
	}

	fromToken, commaToken, toToken, closeToken := tokens[i], tokens[i+1], tokens[i+2], tokens[i+3]
	if fromToken.GetType() != RULE_TOKEN_NUMBER_LITERAL ||
		commaToken.GetType() != RULE_TOKEN_COMMA ||
		toToken.GetType() != RULE_TOKEN_NUMBER_LITERAL ||
		closeToken.GetType() != RULE_TOKEN_CLOSE_BRACE {
		return rule, i, fmt.Errorf("invalid custom repeat block")
	}

	from := fromToken.(*mdGrammarRuleNumberLiteral).Value
	to := toToken.(*mdGrammarRuleNumberLiteral).Value
	return &mdCustomRepeatRule{rule, from, to}, i + 4, nil
}
