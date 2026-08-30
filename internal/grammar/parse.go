package grammar

import (
	"fmt"
	"strings"

	"mrshanahan.com/notes-indexer/internal/util"
)

/*
 * Grammar rule values
 */

type MDGrammarValueType int

const (
	VALUE_GROUP_REF MDGrammarValueType = iota
	VALUE_FUNCTION_CALL
	VALUE_CHAR_LITERAL
	VALUE_NUMBER_LITERAL
	VALUE_TOKEN_LITERAL
)

type MDGrammarValue interface {
	GetType() MDGrammarValueType
}

type MDGroupRefValue struct {
	name string
}

func (v *MDGroupRefValue) GetType() MDGrammarValueType { return VALUE_GROUP_REF }

func (v *MDGroupRefValue) String() string { return fmt.Sprintf("GROUP(%s)", v.name) }

type MDFunctionCallValue struct {
	name string
	args []MDGrammarValue
}

func (v *MDFunctionCallValue) GetType() MDGrammarValueType { return VALUE_FUNCTION_CALL }

func (v *MDFunctionCallValue) String() string {
	argStrs := util.Map(v.args, func(u MDGrammarValue) string { return fmt.Sprintf("%v", u) })
	return fmt.Sprintf("%s(%s)", v.name, strings.Join(argStrs, ", "))
}

type MDCharLiteralValue struct {
	value string
}

func (v *MDCharLiteralValue) GetType() MDGrammarValueType { return VALUE_CHAR_LITERAL }

func (v *MDCharLiteralValue) String() string { return fmt.Sprintf("\"%s\"", v.value) }

type MDNumberLiteralValue struct {
	value int
}

func (v *MDNumberLiteralValue) GetType() MDGrammarValueType { return VALUE_NUMBER_LITERAL }

func (v *MDNumberLiteralValue) String() string { return fmt.Sprintf("%d", v.value) }

type MDTokenLiteralValue struct {
	name string
}

func (v *MDTokenLiteralValue) GetType() MDGrammarValueType { return VALUE_TOKEN_LITERAL }

func (v *MDTokenLiteralValue) String() string { return fmt.Sprintf("%s", v.name) }

/*
 * Grammar rule definitions
 */

type MDGrammarRuleDef struct {
	Params []string
	Rule   MDGrammarRule
	IsRoot bool
}

/*
 * Grammar rules
 */

type MDGrammarRuleType int

const (
	RULE_TOKEN MDGrammarRuleType = iota
	RULE_REF
	RULE_FUNC_REF
	RULE_ATMOSTONE
	RULE_UNION
	RULE_PRODUCT
	RULE_ZEROPLUS
	RULE_ONEPLUS
	RULE_LITERAL
	RULE_CUSTOMREPEAT
	RULE_DEFINITION
	RULE_FUNC_DEFINITION
	RULE_GROUP_REFERENCE
	RULE_GROUP_DEFINITION
	RULE_REF_INVOCATION
	RULE_INDETERMINATE
)

var mdGrammarRuleTypeNames map[MDGrammarRuleType]string = map[MDGrammarRuleType]string{
	RULE_TOKEN:            "TOKEN",
	RULE_REF:              "RULE",
	RULE_FUNC_REF:         "FUNC",
	RULE_ATMOSTONE:        "OPTIONS",
	RULE_UNION:            "UNION",
	RULE_PRODUCT:          "PRODUCT",
	RULE_ZEROPLUS:         "ZERO_PLUS",
	RULE_ONEPLUS:          "ONE_PLUS",
	RULE_LITERAL:          "LITERAL",
	RULE_CUSTOMREPEAT:     "CUSTOM_REPEAT",
	RULE_DEFINITION:       "DEFINITION",
	RULE_FUNC_DEFINITION:  "FUNC_DEFINITION",
	RULE_GROUP_REFERENCE:  "GROUP",
	RULE_GROUP_DEFINITION: "GROUPDEF",
	RULE_INDETERMINATE:    "INDEFINITE",
}

func (t MDGrammarRuleType) String() string {
	return mdGrammarRuleTypeNames[t]
}

type MDGrammarRule interface {
	GetType() MDGrammarRuleType
	GetParent() MDGrammarRule
	Visit(f func(MDGrammarRule))
	SetParent(node MDGrammarRule)
}

type MDGrammar struct {
	Rules map[string]MDGrammarRule
	Root  string
}

type MDTokenRule struct {
	TokenType string
	Parent    MDGrammarRule
}

func (r *MDTokenRule) GetType() MDGrammarRuleType { return RULE_TOKEN }

func (r *MDTokenRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDTokenRule) Visit(f func(MDGrammarRule)) { f(r) }

func (r *MDTokenRule) SetParent(node MDGrammarRule) { r.Parent = node }

func (r *MDTokenRule) String() string { return fmt.Sprintf("TOKEN(%v)", r.TokenType) }

type MDRefRule struct {
	Name   string
	Parent MDGrammarRule
}

func (r *MDRefRule) GetType() MDGrammarRuleType { return RULE_REF }

func (r *MDRefRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDRefRule) Visit(f func(MDGrammarRule)) { f(r) }

func (r *MDRefRule) SetParent(node MDGrammarRule) { r.Parent = node }

func (r *MDRefRule) String() string { return fmt.Sprintf("RULE(%v)", r.Name) }

type MDFuncRefRule struct {
	Name   string
	Args   []MDGrammarValue
	Parent MDGrammarRule
}

func (r *MDFuncRefRule) GetType() MDGrammarRuleType { return RULE_FUNC_REF }

func (r *MDFuncRefRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDFuncRefRule) Visit(f func(MDGrammarRule)) { f(r) }

func (r *MDFuncRefRule) SetParent(node MDGrammarRule) { r.Parent = node }

func (r *MDFuncRefRule) String() string {
	paramStrs := util.Map(r.Args, func(p MDGrammarValue) string { return fmt.Sprintf("%v", p) })
	return fmt.Sprintf("%s(%s)", r.Name, strings.Join(paramStrs, ", "))
}

type MDAtMostOneRule struct {
	Term   MDGrammarRule
	Parent MDGrammarRule
}

func (r *MDAtMostOneRule) GetType() MDGrammarRuleType { return RULE_ATMOSTONE }

func (r *MDAtMostOneRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDAtMostOneRule) Visit(f func(MDGrammarRule)) {
	f(r)
	r.Term.Visit(f)
}

func (r *MDAtMostOneRule) SetParent(node MDGrammarRule) {
	r.Parent = node
	r.Term.SetParent(r)
}

func (r *MDAtMostOneRule) String() string { return fmt.Sprintf("(%v)?", r.Term) }

type MDUnionRule struct {
	Terms  []MDGrammarRule
	Parent MDGrammarRule
}

func (r *MDUnionRule) GetType() MDGrammarRuleType { return RULE_UNION }

func (r *MDUnionRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDUnionRule) Visit(f func(MDGrammarRule)) {
	f(r)
	for _, t := range r.Terms {
		t.Visit(f)
	}
}

func (r *MDUnionRule) SetParent(node MDGrammarRule) {
	r.Parent = node
	for _, t := range r.Terms {
		t.SetParent(r)
	}
}

func (r *MDUnionRule) String() string {
	strTerms := util.Map(r.Terms, func(t MDGrammarRule) string { return fmt.Sprintf("%v", t) })
	return fmt.Sprintf("(%s)", strings.Join(strTerms, " | "))
}

type MDProductRule struct {
	Terms  []MDGrammarRule
	Parent MDGrammarRule
}

func (r *MDProductRule) GetType() MDGrammarRuleType { return RULE_PRODUCT }

func (r *MDProductRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDProductRule) Visit(f func(MDGrammarRule)) {
	f(r)
	for _, t := range r.Terms {
		t.Visit(f)
	}
}

func (r *MDProductRule) SetParent(node MDGrammarRule) {
	r.Parent = node
	for _, t := range r.Terms {
		t.SetParent(r)
	}
}

func (r *MDProductRule) String() string {
	strTerms := util.Map(r.Terms, func(t MDGrammarRule) string { return fmt.Sprintf("%v", t) })
	return fmt.Sprintf("PROD(%s)", strings.Join(strTerms, " "))
}

type MDZeroPlusRule struct {
	Term   MDGrammarRule
	Parent MDGrammarRule
}

func (r *MDZeroPlusRule) GetType() MDGrammarRuleType { return RULE_ZEROPLUS }

func (r *MDZeroPlusRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDZeroPlusRule) Visit(f func(MDGrammarRule)) {
	f(r)
	r.Term.Visit(f)
}

func (r *MDZeroPlusRule) SetParent(node MDGrammarRule) {
	r.Parent = node
	r.Term.SetParent(r)
}

func (r *MDZeroPlusRule) String() string {
	return fmt.Sprintf("(%v)*", r.Term)
}

type MDOnePlusRule struct {
	Term   MDGrammarRule
	Parent MDGrammarRule
}

func (r *MDOnePlusRule) GetType() MDGrammarRuleType { return RULE_ONEPLUS }

func (r *MDOnePlusRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDOnePlusRule) Visit(f func(MDGrammarRule)) {
	f(r)
	r.Term.Visit(f)
}

func (r *MDOnePlusRule) SetParent(node MDGrammarRule) {
	r.Parent = node
	r.Term.SetParent(r)
}

func (r *MDOnePlusRule) String() string {
	return fmt.Sprintf("(%v)+", r.Term)
}

type MDCustomRepeatRule struct {
	Term   MDGrammarRule
	From   int
	To     int
	Parent MDGrammarRule
}

func (r *MDCustomRepeatRule) GetType() MDGrammarRuleType { return RULE_CUSTOMREPEAT }

func (r *MDCustomRepeatRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDCustomRepeatRule) Visit(f func(MDGrammarRule)) {
	f(r)
	r.Term.Visit(f)
}

func (r *MDCustomRepeatRule) SetParent(node MDGrammarRule) {
	r.Parent = node
	r.Term.SetParent(r)
}

func (r *MDCustomRepeatRule) String() string {
	return fmt.Sprintf("(%v){%d,%d}", r.Term, r.From, r.To)
}

type MDLiteralRule struct {
	Value  string
	Parent MDGrammarRule
}

func (r *MDLiteralRule) GetType() MDGrammarRuleType { return RULE_LITERAL }

func (r *MDLiteralRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDLiteralRule) Visit(f func(MDGrammarRule)) { f(r) }

func (r *MDLiteralRule) SetParent(node MDGrammarRule) { r.Parent = node }

func (r *MDLiteralRule) String() string { return fmt.Sprintf("'%s'", r.Value) }

type MDDefinition struct {
	Name   string
	Rule   MDGrammarRule
	IsRoot bool
}

func (r *MDDefinition) GetType() MDGrammarRuleType { return RULE_DEFINITION }

// Definitions have no parents in the syntax tree; "root" only refers to if it is an
// entrypoint to the language
func (r *MDDefinition) GetParent() MDGrammarRule { return nil }

func (r *MDDefinition) Visit(f func(MDGrammarRule)) {
	f(r)
	r.Rule.Visit(f)
}

func (r *MDDefinition) SetParent(node MDGrammarRule) {
	r.Rule.SetParent(r)
}

func (r *MDDefinition) String() string { return fmt.Sprintf("DEFN(%s): %v", r.Name, r.Rule) }

type MDGroupReferenceRule struct {
	Name   string
	Parent MDGrammarRule
}

func (r *MDGroupReferenceRule) GetType() MDGrammarRuleType { return RULE_GROUP_REFERENCE }

func (r *MDGroupReferenceRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDGroupReferenceRule) Visit(f func(MDGrammarRule)) { f(r) }

func (r *MDGroupReferenceRule) SetParent(node MDGrammarRule) { r.Parent = node }

func (r *MDGroupReferenceRule) String() string { return fmt.Sprintf("<%s>)", r.Name) }

type MDGroupDefinitionRule struct {
	Name   string
	Rule   MDGrammarRule
	Parent MDGrammarRule
}

func (r *MDGroupDefinitionRule) GetType() MDGrammarRuleType { return RULE_GROUP_DEFINITION }

func (r *MDGroupDefinitionRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDGroupDefinitionRule) Visit(f func(MDGrammarRule)) {
	f(r)
	r.Rule.Visit(f)
}

func (r *MDGroupDefinitionRule) SetParent(node MDGrammarRule) {
	r.Parent = node
	r.Rule.SetParent(r)
}

func (r *MDGroupDefinitionRule) String() string { return fmt.Sprintf("(<%s>:%v)", r.Name, r.Rule) }

type MDFuncDefinition struct {
	Name   string
	Params []string
	Rule   MDGrammarRule
}

func (r *MDFuncDefinition) GetType() MDGrammarRuleType { return RULE_FUNC_DEFINITION }

// See MDDefinition.GetParent()
func (r *MDFuncDefinition) GetParent() MDGrammarRule { return nil }

func (r *MDFuncDefinition) Visit(f func(MDGrammarRule)) {
	f(r)
	r.Rule.Visit(f)
}

func (r *MDFuncDefinition) SetParent(node MDGrammarRule) {
	r.Rule.SetParent(r)
}

func (r *MDFuncDefinition) String() string {
	return fmt.Sprintf("FUNC_DEFN(%s %s): %v", r.Name, strings.Join(r.Params, ", "), r.Rule)
}

type MDIndeterminateRuleType int

const (
	INDETERMINATE_FUNC_REF_OR_SUBGROUP MDIndeterminateRuleType = iota
)

type MDIndeterminateRule struct {
	Typ    MDIndeterminateRuleType
	Rules  []MDGrammarRule
	Parent MDGrammarRule
}

func (r *MDIndeterminateRule) GetType() MDGrammarRuleType { return RULE_INDETERMINATE }

func (r *MDIndeterminateRule) GetParent() MDGrammarRule { return r.Parent }

func (r *MDIndeterminateRule) Visit(f func(MDGrammarRule)) {
	f(r)
	for _, subr := range r.Rules {
		subr.Visit(f)
	}
}

func (r *MDIndeterminateRule) SetParent(node MDGrammarRule) {
	r.Parent = node
	for _, subr := range r.Rules {
		subr.SetParent(r)
	}
}

func (r *MDIndeterminateRule) String() string {
	switch r.Typ {
	case INDETERMINATE_FUNC_REF_OR_SUBGROUP:
		rulesStrs := util.Map(r.Rules, func(r MDGrammarRule) string { return fmt.Sprintf("%v", r) })
		return fmt.Sprintf("INDETERMINATE[FUNC_REF_OR_SUBGROUP](%s)", strings.Join(rulesStrs, ", "))
	default:
		return ""
	}
}

/*
 * Error definitions
 */

func formatFullSpan(span []int) string {
	return fmt.Sprintf("%d:%d-%d", span[0]+1, span[1]+1, span[2]+1)
}

func formatStartSpan(span []int) string {
	return fmt.Sprintf("%d:%d", span[0]+1, span[1]+1)
}

func formatEndSpan(span []int) string {
	return fmt.Sprintf("%d:%d", span[0]+1, span[2]+1)
}

func formatMultiSpan(from, to []int) string {
	if from[0] != to[0] {
		return fmt.Sprintf("%s-%s", formatStartSpan(from), formatEndSpan(to))
	}
	return formatFullSpan([]int{from[0], from[1], to[2]})
}

type UnexpectedTokenError struct {
	got  mdGrammarRuleToken
	want string
}

func (e *UnexpectedTokenError) Error() string {
	return fmt.Sprintf("unexpected token - want %s, got %v (%s)", e.want, e.got.GetType(), formatFullSpan(e.got.GetSpan()))
}

type UnexpectedTokensError struct {
	got  []mdGrammarRuleToken
	want string
}

func (e *UnexpectedTokensError) Error() string {
	if len(e.got) == 0 {
		return fmt.Sprintf("unexpected tokens - want %s", e.want)
	}

	gotStr := strings.Join(util.Map(e.got, func(t mdGrammarRuleToken) string { return fmt.Sprintf("%v", t) }), " ")
	minToken := *util.MinBy(e.got, func(x, y mdGrammarRuleToken) int {
		xspan, yspan := x.GetSpan(), y.GetSpan()
		if xspan[0] != yspan[0] {
			return xspan[0] - yspan[0]
		}
		return xspan[1] - yspan[1]
	})
	maxToken := *util.MaxBy(e.got, func(x, y mdGrammarRuleToken) int {
		xspan, yspan := x.GetSpan(), y.GetSpan()
		if xspan[0] != yspan[0] {
			return xspan[0] - yspan[0]
		}
		return xspan[2] - yspan[2]
	})
	return fmt.Sprintf("unexpected tokens - want %s, got %v (%s)", e.want, gotStr, formatMultiSpan(minToken.GetSpan(), maxToken.GetSpan()))
}

type UnexpectedEndOfInputError struct {
	msg string
}

func (e *UnexpectedEndOfInputError) Error() string {
	return fmt.Sprintf("unexpected end of input - %s", e.msg)
}

/*
 * Functions
 */

func ParseGrammarRules(rules string) (map[string]MDGrammarRuleDef, error) {
	var err error
	tokens, err := tokenize(rules)
	if err != nil {
		return nil, fmt.Errorf("failed to tokenize: %w", err)
	}

	// fmt.Printf("tokens: ")
	// for i, t := range tokens {
	// fmt.Printf("%d:%v ", i, t)
	// }
	// fmt.Println()

	ruleMap := map[string]MDGrammarRuleDef{}

	// TODO: Change i & foundRoot into parsing context
	i := 0
	var rule MDGrammarRule
	foundRoot := false
	// fmt.Println("starting parsing")
	rule, i, foundRoot, err = parseRuleDefinition(i, tokens, foundRoot)
	// fmt.Printf("parsed: rule=%v, i=%d, err=%v\n", rule, i, err)
	for err == nil && i <= len(tokens)-1 {
		// fmt.Println("starting next parse")
		if err = setRuleDefinition(ruleMap, rule); err != nil {
			return ruleMap, err
		}
		rule, i, foundRoot, err = parseRuleDefinition(i, tokens, foundRoot)
		// fmt.Printf("parsed: rule=%v, i=%d, err=%v\n", rule, i, err)
	}

	// fmt.Printf("parsing complete: err=%v\n", err)

	if err != nil {
		return ruleMap, fmt.Errorf("failed to parse rule definition: %w", err)
	}

	err = setRuleDefinition(ruleMap, rule)

	for _, def := range ruleMap {
		def.Rule.SetParent(nil)
	}
	return ruleMap, err
}

func setRuleDefinition(ruleMap map[string]MDGrammarRuleDef, def MDGrammarRule) error {
	if def.GetType() == RULE_DEFINITION {
		ruleDef := def.(*MDDefinition)
		ruleMap[ruleDef.Name] = MDGrammarRuleDef{
			[]string{},
			ruleDef.Rule,
			ruleDef.IsRoot,
		}
	} else if def.GetType() == RULE_FUNC_DEFINITION {
		funcRuleDef := def.(*MDFuncDefinition)
		ruleMap[funcRuleDef.Name] = MDGrammarRuleDef{
			funcRuleDef.Params,
			funcRuleDef.Rule,
			false,
		}
	} else {
		return fmt.Errorf("invalid rule definition type: %v", def.GetType())
	}

	return nil
}

// Where are numeric literals valid?
// - Function rule invocation
// - Pattern range indicator

func parseRuleDefinition(i int, tokens []mdGrammarRuleToken, foundRoot bool) (MDGrammarRule, int, bool, error) {
	if i+1 >= len(tokens)-1 {
		return nil, i, foundRoot, &UnexpectedEndOfInputError{"not enough tokens remaining to consume rule definition"}
	}

	fst, snd := tokens[i], tokens[i+1]
	if fst.GetType() != RULE_TOKEN_RULE_NAME {
		return nil, i, foundRoot, &UnexpectedTokenError{fst, "rule definition name"}
	}

	ruleDefName := fst.(*mdGrammarRuleRuleName).Name
	// fmt.Printf("parsing rule definition: %s\n", ruleDefName)
	if snd.GetType() == RULE_TOKEN_COLON {
		// normal rule definition
		var rule MDGrammarRule
		var err error
		// fmt.Printf("normal rule definition: parsing at %d\n", i+2)
		rule, i, err = parseGrammarRule(i+2, tokens, 0)
		if err != nil {
			return nil, i + 2, foundRoot, fmt.Errorf("could not parse rule defined by definition %s: %w", ruleDefName, err)
		}
		// fmt.Println("completed parsing normal rule definition")
		isRoot := false
		if !foundRoot {
			isRoot = true
			foundRoot = true
		}
		return &MDDefinition{ruleDefName, rule, isRoot}, i, foundRoot, nil
	} else if snd.GetType() == RULE_TOKEN_OPEN_PAREN {
		// function rule definition
		// fmt.Println("function rule definition")
		var params []string
		var rule MDGrammarRule
		var err error
		params, i, err = parseFuncRuleDefinitionParams(i+1, tokens)
		if err != nil {
			return nil, i, foundRoot, fmt.Errorf("could not parse arguments for function rule definition %s: %w", ruleDefName, err)
		}
		if tokens[i].GetType() != RULE_TOKEN_COLON {
			return nil, i, foundRoot, &UnexpectedTokenError{tokens[i], "colon"}
		}

		rule, i, err = parseGrammarRule(i+1, tokens, 0)
		if err != nil {
			paramsStr := strings.Join(params, ", ")
			return nil, i + 1, foundRoot, fmt.Errorf("could not parse rule defined by definition %s (%s): %w", ruleDefName, paramsStr, err)
		}
		// fmt.Println("completed parsing function rule definition")
		return &MDFuncDefinition{ruleDefName, params, rule}, i, foundRoot, nil
	} else {
		// error
		return nil, i + 1, foundRoot, &UnexpectedTokenError{snd, "colon or parameter list"}
	}
}

// exit condition: on successful parse, i should be pointing to colon, e.g.:
//
//	SOME_FUNC(a, b, c):
//					  ^i
func parseFuncRuleDefinitionParams(i int, tokens []mdGrammarRuleToken) ([]string, int, error) {
	// fmt.Printf("enter parseFuncRuleDefinitionParams: i=%d, len(tokens)=%d\n", i, len(tokens))
	if i+2 > len(tokens)-1 { // open paren, >= 1 arg, close paren
		return nil, i, &UnexpectedEndOfInputError{"not enough tokens to parse function rule definition params"}
	}

	if tokens[i].GetType() != RULE_TOKEN_OPEN_PAREN {
		return nil, i, &UnexpectedTokenError{tokens[i], "beginning of function rule definition params"}
	}

	params := []string{}
	i += 1

	continueProcessing := true
	for i+1 <= len(tokens)-1 && continueProcessing {
		first, second := tokens[i], tokens[i+1]
		// fmt.Printf("processing parameter tokens: first=%v, second=%v\n", first, second)
		if first.GetType() != RULE_TOKEN_TOKEN_NAME {
			return nil, i, &UnexpectedTokenError{first, "function rule definition param"}
		}

		param := first.(*mdGrammarRuleTokenName).Name
		params = append(params, param)
		if second.GetType() == RULE_TOKEN_CLOSE_PAREN {
			continueProcessing = false
		} else if second.GetType() == RULE_TOKEN_COMMA {
			i += 2
		} else {
			return nil, i + 1, &UnexpectedTokenError{second, "comma after function rule definition param"}
		}
	}

	// i always pointing to last valid parameter

	if i+1 > len(tokens)-1 {
		return nil, i, &UnexpectedEndOfInputError{"not enough tokens for function rule definition body"}
	}

	// fmt.Printf("exit parseFuncRuleDefinitionParams: params=%v, i=%d\n", params, i+2)
	return params, i + 2, nil
}

func tryParseFuncRuleDefinition(i int, tokens []mdGrammarRuleToken) bool {
	// fmt.Printf("enter tryParseFuncRuleDefinition: i=%d\n", i)
	_, i, err := parseFuncRuleDefinitionParams(i, tokens)
	if err != nil {
		return false
	}
	return i+1 < len(tokens) && tokens[i].GetType() == RULE_TOKEN_COLON
}

func parseGrammarRule(i int, tokens []mdGrammarRuleToken, nestedLevel int) (MDGrammarRule, int, error) {
	// fmt.Printf("enter parseGrammarRule: i=%d, nestedLevel=%d\n", i, nestedLevel)
	rule, continueProcessing, i, err := parseGrammarSubRule(i, tokens, nestedLevel)
	if err != nil || i > len(tokens)-1 {
		return rule, i, err
	}

	if continueProcessing {
		// Sub-group completed due to hitting top-level OR - send it back in until no more ORs
		unionsubrule := &MDUnionRule{[]MDGrammarRule{rule}, nil}
		for continueProcessing && i <= len(tokens)-1 {
			rule, continueProcessing, i, err = parseGrammarSubRule(i, tokens, nestedLevel)
			if err != nil {
				// fmt.Printf("error parseGrammarRule: i=%d, err=%v\n", i, err)
				return nil, i, err
			}
			unionsubrule.Terms = append(unionsubrule.Terms, rule)
		}
		rule = unionsubrule
	}

	// fmt.Printf("exit parseGrammarRule: rule=%v, i=%d\n", rule, i)
	return rule, i, nil
}

// This function will pass back up in a few scenarios:
// - No more tokens
// - Next tokens indicate a new rule definition (error if nestedLevel > 0)
// - Next token is an OR
// - Next token is a close paren (error if nestedLevel = 0)
func parseGrammarSubRule(i int, tokens []mdGrammarRuleToken, nestedLevel int) (MDGrammarRule, bool, int, error) {
	// TODO: Named groups
	// fmt.Printf("enter parseGrammarSubRule: i=%d, nestedLevel=%d\n", i, nestedLevel)
	subrule := &MDProductRule{[]MDGrammarRule{}, nil}
	var rule MDGrammarRule
	var err error

	for i <= len(tokens)-1 {
		t := tokens[i]
		// fmt.Printf("looking at token: t=%v, type=%v, i=%d\n", t, t.GetType(), i)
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
			rule = &MDLiteralRule{literal.Value, nil}
			i += 1
			// i pointing to next token
		case RULE_TOKEN_TOKEN_NAME:
			// TODO: Could also be builtin function
			token := t.(*mdGrammarRuleTokenName)
			rule = &MDTokenRule{token.Name, nil}
			i += 1
			// i pointing to next token
		case RULE_TOKEN_OPEN_BRACKET:
			if i+2 > len(tokens)-1 {
				// fmt.Printf("error parseGrammarSubRule: i=%d, err=%v\n", i, &unexpectedEndOfInputError{"not enough tokens for rest of group reference"})
				return returnSingleChildOrParentRule(subrule), false, i, &UnexpectedEndOfInputError{"not enough tokens for rest of group reference"}
			}
			ruleToken, closeBracketToken := tokens[i+1], tokens[i+2]
			if ruleToken.GetType() != RULE_TOKEN_RULE_NAME {
				// fmt.Printf("error parseGrammarSubRule: i=%d, err=%v\n", i, &unexpectedTokenError{ruleToken, "group reference name"})
				return returnSingleChildOrParentRule(subrule), false, i, &UnexpectedTokenError{ruleToken, "group reference name"}
			}
			if closeBracketToken.GetType() != RULE_TOKEN_CLOSE_BRACKET {
				// fmt.Printf("error parseGrammarSubRule: i=%d, err=%v\n", i, &unexpectedTokenError{closeBracketToken, "end of group reference"})
				return returnSingleChildOrParentRule(subrule), false, i, &UnexpectedTokenError{closeBracketToken, "end of group reference"}
			}
			i += 3
			ruleRef := ruleToken.(*mdGrammarRuleRuleName)
			rule = &MDGroupReferenceRule{ruleRef.Name, nil}
			// i pointing to next token
		case RULE_TOKEN_RULE_NAME:
			ref := t.(*mdGrammarRuleRuleName)
			if i+1 <= len(tokens)-1 && tryParseFuncRuleDefinition(i+1, tokens) {
				// func rule definition start
				goto endOfRule
			} else if i+1 <= len(tokens)-1 && tokens[i+1].GetType() == RULE_TOKEN_OPEN_PAREN {
				oldi := i + 1
				var funcRefRule *MDFuncRefRule
				funcRefRule, i = tryParseFuncRef(i, tokens)
				if funcRefRule != nil {
					if len(funcRefRule.Args) == 1 {
						// if a function parameters list of 1, could also be a single-item subgroup.
						// E.g.: FUNC(arg1) vs. RULE (token)
						subgroupRule, i2, err := parseGrammarRule(oldi+1, tokens, nestedLevel+1)
						if err != nil {
							// fmt.Printf("error parseGrammarSubRule: oldi=%d, err=%v\n", oldi, fmt.Errorf("failed to optionally parse subgroup: %w", err))
							return returnSingleChildOrParentRule(subrule), false, oldi, fmt.Errorf("failed to optionally parse subgroup: %w", err)
						}
						if i != i2 {
							// fmt.Printf("error parseGrammarSubRule: oldi=%d, err=%v\n", oldi, fmt.Errorf("parse mismatch - func args parsed to %d, subgroup parsed to %d", i, i2))
							return returnSingleChildOrParentRule(subrule), false, oldi, fmt.Errorf("parse mismatch - func args parsed to %d, subgroup parsed to %d", i, i2)
						}
						rule = &MDIndeterminateRule{
							INDETERMINATE_FUNC_REF_OR_SUBGROUP,
							[]MDGrammarRule{
								funcRefRule,
								&MDRefRule{ref.Name, nil},
								subgroupRule,
							},
							nil,
						}
					} else {
						rule = funcRefRule
					}
				} else {
					rule = &MDRefRule{ref.Name, nil}
					i += 1
				}
				// i pointing in the various cases:
				// - resolved just func ref: pointing to token after )
				// - resolved func ref & subgroup: pointing to token after ) in both cases (enforced)
				// - neither: pointing to (
			} else {
				if i+1 <= len(tokens)-1 && tokens[i+1].GetType() == RULE_TOKEN_COLON {
					// end of rule - check exit conditions & return total rule
					goto endOfRule
				}

				rule = &MDRefRule{ref.Name, nil}
				i += 1
			}
			// i pointing to next token
		case RULE_TOKEN_OPEN_PAREN:
			var groupName string
			groupName, i = tryParseGroupDefinition(i+1, tokens)
			rule, i, err = parseGrammarRule(i, tokens, nestedLevel+1)
			if err != nil {
				// fmt.Printf("error parseGrammarSubRule: i=%d, err=%v\n", i, err)
				return returnSingleChildOrParentRule(subrule), false, i, err
			}
			if groupName != "" {
				rule = &MDGroupDefinitionRule{groupName, rule, nil}
			}
			// only possibility here is RULE_TOKEN_CLOSE_PAREN
			// i pointing to next token after close paren
		case RULE_TOKEN_CLOSE_PAREN:
			if nestedLevel <= 0 {
				// fmt.Printf("error parseGrammarSubRule: i=%d, err=%v\n", i, fmt.Errorf("unexpected token - got closed paren without matching open paren (%s)", formatFullSpan(t.GetSpan())))
				return subrule, false, i, fmt.Errorf("unexpected token - got closed paren without matching open paren (%s)", formatFullSpan(t.GetSpan()))
			}
			// fmt.Printf("exit parseGrammarSubRule: rule=%v, continueProcessing=%t, i=%d\n", returnSingleChildOrParentRule(subrule), false, i+1)
			return returnSingleChildOrParentRule(subrule), false, i + 1, nil
		case RULE_TOKEN_OR:
			// fmt.Printf("exit parseGrammarSubRule: rule=%v, continueProcessing=%t, i=%d\n", returnSingleChildOrParentRule(subrule), true, i+1)
			return returnSingleChildOrParentRule(subrule), true, i + 1, nil
		default:
			// fmt.Printf("error parseGrammarSubRule: i=%d, err=%v\n", i, fmt.Errorf("unexpected token - %v (%s)", t, formatFullSpan(t.GetSpan())))
			return nil, false, i, fmt.Errorf("unexpected token - %v (%s)", t, formatFullSpan(t.GetSpan()))
		}

		// i += 1
		var modRule MDGrammarRule
		modRule, i, err = tryParseTermModifiers(rule, i, tokens)
		// fmt.Printf("parsing term modifiers: modRule=%v, i=%d, err=%v\n", modRule, i, err)
		if err != nil {
			// fmt.Printf("error parseGrammarSubRule: i=%d, err=%v\n", i, err)
			return nil, false, i, err
		}

		subrule.Terms = append(subrule.Terms, modRule)
	}

endOfRule:

	parsedRule := returnSingleChildOrParentRule(subrule)
	if nestedLevel > 0 {
		// fmt.Printf("error parseGrammarSubRule: i=%d, err=%v\n", i, fmt.Errorf("unexpected end of rules - missing %d closing parentheses (%s)", nestedLevel, formatFullSpan(tokens[i].GetSpan())))
		return parsedRule, false, i, fmt.Errorf("unexpected end of rules - missing %d closing parentheses (%s)", nestedLevel, formatFullSpan(tokens[i].GetSpan()))
	}
	// fmt.Printf("exit parseGrammarSubRule: rule=%v, continueProcessing=%t, i=%d\n", parsedRule, false, i)
	return parsedRule, false, i, nil
}

// TODO: Standarize where i is pointing to on exit - final token, or next token?

func returnSingleChildOrParentRule(rule *MDProductRule) MDGrammarRule {
	if len(rule.Terms) == 1 {
		return rule.Terms[0]
	}
	return rule
}

func tryParseFuncRef(i int, tokens []mdGrammarRuleToken) (*MDFuncRefRule, int) {
	origi := i
	if i+3 > len(tokens)-1 {
		// Smallest invocation requires 4 tokens: name, open/close paren, and arg
		return nil, origi
	}
	nameRule := tokens[i]

	if nameRule.GetType() != RULE_TOKEN_RULE_NAME {
		return nil, origi
	}

	var args []MDGrammarValue
	var err error
	args, i, err = parseFunctionCallArgs(i+1, tokens)

	if err != nil {
		return nil, origi
	}

	name := nameRule.(*mdGrammarRuleRuleName).Name
	return &MDFuncRefRule{name, args, nil}, i
}

func parseBuiltinFunctionCall(i int, tokens []mdGrammarRuleToken) (*MDFunctionCallValue, int, error) {
	origi := i
	if i+4 > len(tokens)-1 {
		// Smallest invocation requires 4 tokens: name, open/close paren, and arg
		return nil, origi, &UnexpectedEndOfInputError{"not enough tokens to parse builtin function call"}
	}
	nameRule := tokens[i]

	if nameRule.GetType() != RULE_TOKEN_TOKEN_NAME {
		return nil, origi, &UnexpectedTokenError{nameRule, "builtin function name"}
	}

	var args []MDGrammarValue
	var err error
	args, i, err = parseFunctionCallArgs(i+1, tokens)

	if err != nil {
		return nil, origi, err
	}

	name := nameRule.(*mdGrammarRuleTokenName).Name
	return &MDFunctionCallValue{name, args}, i, nil
}

func parseFunctionCallArgs(i int, tokens []mdGrammarRuleToken) ([]MDGrammarValue, int, error) {
	if i+2 > len(tokens)-1 { // open paren, >= 1 arg, close paren
		return nil, i, &UnexpectedEndOfInputError{"not enough tokens to parse function call args"}
	}

	if tokens[i].GetType() != RULE_TOKEN_OPEN_PAREN {
		return nil, i, &UnexpectedTokenError{tokens[i], "beginning of function call args"}
	}

	origi := i
	values := []MDGrammarValue{}
	var value MDGrammarValue
	var err error
	value, i, err = parseGrammarValue(i+1, tokens)
	for i < len(tokens)-1 && // we're using < rather than <= b/c we want to parse a comma and another value
		err == nil &&
		tokens[i].GetType() == RULE_TOKEN_COMMA {
		values = append(values, value)
		value, i, err = parseGrammarValue(i+1, tokens)
	}

	if err != nil {
		return nil, origi, fmt.Errorf("failed to parse function call argument: %w", err)
	}

	if i > len(tokens)-1 || tokens[i].GetType() != RULE_TOKEN_CLOSE_PAREN {
		return nil, origi, fmt.Errorf("failed to parse function call arguments - no closing parenthesis")
	}

	values = append(values, value)
	return values, i + 1, nil
}

func parseGrammarValue(i int, tokens []mdGrammarRuleToken) (MDGrammarValue, int, error) {
	if i > len(tokens)-1 {
		return nil, i, &UnexpectedEndOfInputError{"not enough tokens to parse grammar value"}
	}
	next := tokens[i]
	switch next.GetType() {
	case RULE_TOKEN_OPEN_BRACKET:
		if i+2 > len(tokens)-1 {
			return nil, i, &UnexpectedEndOfInputError{"not enough tokens to parse rest of group reference"}
		}
		groupRef, closeBracket := tokens[i+1], tokens[i+2]
		if groupRef.GetType() != RULE_TOKEN_RULE_NAME {
			return nil, i, &UnexpectedTokenError{groupRef, "group reference name"}
		}
		if closeBracket.GetType() != RULE_TOKEN_CLOSE_BRACKET {
			return nil, i, &UnexpectedTokenError{groupRef, "group reference closing bracket"}
		}
		groupRefName := groupRef.(*mdGrammarRuleRuleName).Name
		return &MDGroupRefValue{groupRefName}, i + 3, nil
	case RULE_TOKEN_CHAR_LITERAL:
		chr := next.(*mdGrammarRuleCharLiteral)
		return &MDCharLiteralValue{chr.Value}, i + 1, nil
	case RULE_TOKEN_NUMBER_LITERAL:
		num := next.(*mdGrammarRuleNumberLiteral)
		return &MDNumberLiteralValue{num.Value}, i + 1, nil
	case RULE_TOKEN_TOKEN_NAME:
		// builtin function call OR just token
		if i+1 <= len(tokens)-1 && tokens[i+1].GetType() == RULE_TOKEN_OPEN_PAREN {
			return parseBuiltinFunctionCall(i, tokens)
		}
		tok := next.(*mdGrammarRuleTokenName)
		return &MDTokenLiteralValue{tok.Name}, i + 1, nil
	default:
		return nil, i, &UnexpectedTokenError{next, "valid value token"}
	}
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
func tryParseTermModifiers(rule MDGrammarRule, i int, tokens []mdGrammarRuleToken) (MDGrammarRule, int, error) {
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
		return &MDAtMostOneRule{rule, nil}, i + 1, nil
	case RULE_TOKEN_ZEROPLUS:
		return &MDZeroPlusRule{rule, nil}, i + 1, nil
	case RULE_TOKEN_ONEPLUS:
		return &MDOnePlusRule{rule, nil}, i + 1, nil
	case RULE_TOKEN_OPEN_BRACE:
		return parseCustomRepeat(rule, i+1, tokens)
	default:
		return rule, i, nil
	}
}

// Parse repeat pattern indicator, e.g. {1,3}
func parseCustomRepeat(rule MDGrammarRule, i int, tokens []mdGrammarRuleToken) (MDGrammarRule, int, error) {
	if i+3 > len(tokens)-1 {
		return rule, i, &UnexpectedEndOfInputError{"not enough tokens to parse custom repeat block"}
	}

	fromToken, commaToken, toToken, closeToken := tokens[i], tokens[i+1], tokens[i+2], tokens[i+3]
	if fromToken.GetType() != RULE_TOKEN_NUMBER_LITERAL ||
		commaToken.GetType() != RULE_TOKEN_COMMA ||
		toToken.GetType() != RULE_TOKEN_NUMBER_LITERAL ||
		closeToken.GetType() != RULE_TOKEN_CLOSE_BRACE {
		return rule, i, &UnexpectedTokensError{[]mdGrammarRuleToken{tokens[i-1], fromToken, commaToken, toToken, closeToken}, "custom repeat block (\"{n,m}\")"}
	}

	from := fromToken.(*mdGrammarRuleNumberLiteral).Value
	to := toToken.(*mdGrammarRuleNumberLiteral).Value
	return &MDCustomRepeatRule{rule, from, to, nil}, i + 4, nil
}
