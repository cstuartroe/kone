package parser

import (
	"fmt"
	"strings"

	"github.com/cstuartroe/kone/src/ast"
	"github.com/cstuartroe/kone/src/dictionary"
	"github.com/cstuartroe/kone/src/phon"
)

const allLetters = "abcdefghijklmnopqrstuvwxyz"

var errUnexpectedEOF = fmt.Errorf("unexpected EOF")

func parsePhon(s string) ([]phon.Syllable, error) {
	out := []phon.Syllable{}
	var c phon.Consonant
	for _, r := range s {
		ch := strings.ToLower(string(r))[0]
		isLetter := strings.ContainsRune(allLetters, rune(ch))

		if c == "" {
			if phon.IsC(ch) {
				c = phon.CastC(ch)
			} else if phon.IsV(ch) {
				out = append(out, phon.Syllable{
					C: phon.H,
					V: phon.CastV(ch),
				})
			} else if isLetter {
				return nil, fmt.Errorf("invalid letter: %q", r)
			}
		} else {
			if phon.IsV(ch) {
				out = append(out, phon.Syllable{
					C: c,
					V: phon.CastV(ch),
				})
				c = ""
			} else if isLetter {
				return nil, fmt.Errorf("expected vowel")
			}
		}
	}

	if c != "" {
		return nil, fmt.Errorf("expected vowel")
	}

	return out, nil
}

type parser struct {
	sylls []phon.Syllable
	i     int
}

func (p *parser) eof() bool {
	return p.i >= len(p.sylls)
}

func (p *parser) curr() phon.Syllable {
	return p.sylls[p.i]
}

func (p *parser) grabText() ([]ast.Sentence, error) {
	var out []ast.Sentence

	for !p.eof() {
		sent, err := p.grabSentence()
		if err != nil {
			return nil, err
		}
		out = append(out, sent)
	}

	return out, nil
}

func (p *parser) grabSentence() (ast.Sentence, error) {
	var out ast.Sentence
	var err error

	out.Clause, err = p.grabClause()
	if err != nil {
		return out, err
	}

	for !p.eof() && p.curr().C == phon.S {
		if p.curr().V == phon.I {
			p.i++
			fa, err := p.grabVerbalArg()
			if err != nil {
				return out, nil
			}
			out.FocusArgs = append(out.FocusArgs, fa)
		} else {
			out.Attitudinal, err = p.grabAttitudinal()
			return out, err
		}
	}

	return out, nil
}

func (p *parser) grabClause() (ast.Clause, error) {
	var out ast.Clause
	var err error

	for {
		if p.eof() {
			return out, errUnexpectedEOF
		}

		if p.curr().C == phon.S {
			out.TameModifiers, err = p.grabTameModifiers()
			if err != nil {
				return out, err
			}

			out.Verbs, out.TenseAspect, err = p.grabVerbs()
			return out, err
		}

		arg, err := p.grabVerbalArg()
		if err != nil {
			return out, err
		}
		out.Args = append(out.Args, arg)
	}
}

func (p *parser) grabVerbalArg() (ast.VerbalArgument, error) {
	var out ast.VerbalArgument
	var err error

	out.NP, err = p.grabNounPhrase()
	if err != nil {
		return out, err
	}

	if p.eof() {
		return out, errUnexpectedEOF
	}

	c, ok := dictionary.CaseConsonants[p.curr().C]
	if !ok {
		return out, fmt.Errorf("unknown case consonant: %q", p.curr().C)
	}
	out.Case = c

	switch p.curr().V {
	case phon.A:
		out.Definite = false
	case phon.E:
		out.Definite = true
	default:
		return out, fmt.Errorf("invalid definiteness: %q", p.curr().V)
	}

	p.i++

	return out, nil
}

func (p *parser) grabNounPhrase() (ast.NounPhrase, error) {
	var out ast.NounPhrase

	if p.eof() {
		return out, errUnexpectedEOF
	}
	nc, ok := dictionary.NounClassConsonants[p.sylls[p.i].C]
	if !ok {
		return out, fmt.Errorf("invalid noun class consonant: %q", p.sylls[p.i].C)
	}

	if nc == ast.Relational {
		syll1 := p.curr()
		p.i++
		if p.eof() {
			return out, errUnexpectedEOF
		}
		syll2 := p.curr()

		relationalString := string(syll1.V) + string(syll2.C)
		rel, ok := dictionary.Relationals[relationalString]
		if !ok {
			return out, fmt.Errorf("invalid relation: %q", relationalString)
		}
		out.Head = ast.RelationalNounHead{
			Relation: rel,
		}
	} else {
		out.Head = ast.SimpleNounHead{
			Nclass: ast.SimpleNounClass(nc),
		}
	}

	var firstModifierContracted bool
	switch v := p.curr().V; v {
	case phon.A:
		out.Number = ast.Singular
		firstModifierContracted = false
	case phon.O:
		out.Number = ast.Plural
		firstModifierContracted = false
	case phon.E:
		out.Number = ast.Singular
		firstModifierContracted = true
	case phon.I:
		out.Number = ast.Plural
		firstModifierContracted = true
	default:
		return out, fmt.Errorf("invalid vowel: %q", v)
	}
	p.i++

	if firstModifierContracted {
		verbs, ta, err := p.grabVerbs()
		if err != nil {
			return out, err
		}
		out.Modifiers = append(out.Modifiers, ast.RelativeClause{
			HeadCase: ast.Patient,
			Clause: ast.Clause{
				Verbs:       verbs,
				TenseAspect: ta,
			},
		})
	}

	for form, coordinator := range dictionary.Coordinators {
		numSylls := (len(form) + 1) / 2
		if p.i+numSylls > len(p.sylls) {
			continue
		}

		s := phon.Romanize(p.sylls[p.i : p.i+numSylls])
		if len(s) != len(form)+1 {
			panic("???")
		}
		match, v := s[0:len(form)], s[len(form)]
		if match != form {
			continue
		}

		var def bool
		switch phon.CastV(v) {
		case phon.A:
			def = false
		case phon.E:
			def = true
		default:
			continue
		}
		p.i += numSylls

		np, err := p.grabNounPhrase()
		if err != nil {
			return out, err
		}
		coordinationHead := &np
		for coordinationHead.Coordinated != nil {
			coordinationHead = &coordinationHead.Coordinated.NP
		}
		coordinationHead.Coordinated = &ast.CoordinatedNoun{
			NP:       out,
			CType:    coordinator,
			Definite: def,
		}
		return np, nil
	}

	for !p.eof() && (p.curr().V == phon.I || p.curr().V == phon.O) {
		mod, err := p.grabNounModifier()
		if err != nil {
			return out, err
		}
		out.Modifiers = append(out.Modifiers, mod)
	}

	return out, nil
}

func (p *parser) grabNounModifier() (ast.NounModifier, error) {
	if p.eof() {
		return nil, errUnexpectedEOF
	}

	syll := phon.Romanize([]phon.Syllable{p.curr()})

	switch syll {
	case "si":
		p.i++

		var pn ast.ProperName

		for {
			if p.eof() {
				return nil, errUnexpectedEOF
			}

			if p.curr().V == phon.E {
				pn.Final = p.curr().C
				p.i++
				break
			} else {
				pn.Syllables = append(pn.Syllables, p.curr())
				p.i++
			}
		}

		return pn, nil
	case "so":
		p.i++
		specialSyll := phon.Romanize([]phon.Syllable{p.curr()})
		st, ok := dictionary.Specials[specialSyll]
		if !ok {
			return nil, fmt.Errorf("undefined special %q", specialSyll)
		}
		p.i++
		return ast.Special{SpecialType: st}, nil
	case "ni":
		p.i++
		arg, err := p.grabVerbalArg()
		if err != nil {
			return nil, err
		}
		return ast.PostpositiveOblique{
			Arg: arg,
		}, nil
	case "no":
		// TODO: numbers
	default:
		if p.curr().V == phon.I || p.curr().V == phon.O {
			return p.grabRelativeClause()
		}
	}

	return nil, fmt.Errorf("fallthrough in grabNounModifier")
}

func (p *parser) grabRelativeClause() (ast.RelativeClause, error) {
	var out ast.RelativeClause

	if p.eof() {
		return out, errUnexpectedEOF
	}

	var headCase ast.Case
	var clause ast.Clause
	var err error

	headCase, ok := dictionary.CaseConsonants[p.curr().C]
	if !ok {
		return out, fmt.Errorf("invalid case consonant %q", p.curr().C)
	}

	if p.curr().V == phon.I {
		p.i++
		clause.Verbs, clause.TenseAspect, err = p.grabVerbs()
		if err != nil {
			return out, err
		}
	} else if p.curr().V == phon.O {
		p.i++
		clause, err = p.grabClause()
		if err != nil {
			return out, err
		}
	} else {
		return out, fmt.Errorf("invalid start to relative clause")
	}

	return ast.RelativeClause{
		HeadCase: headCase,
		Clause:   clause,
	}, nil
}

func (p *parser) grabTameModifiers() ([]ast.TameModifier, error) {
	if p.eof() {
		return nil, errUnexpectedEOF
	}

	if p.curr().C != phon.S {
		return nil, fmt.Errorf("invalid start to TAME")
	}

	var out []ast.TameModifier

	for {
		if p.curr().V == phon.E {
			p.i++
			return out, nil
		}

		v := p.curr().V
		p.i++
		if p.eof() {
			return nil, errUnexpectedEOF
		}
		c := p.curr().C

		modStr := string(v) + string(c)

		mod, ok := dictionary.TameModifiers[modStr]
		if !ok {
			return nil, fmt.Errorf("undefined tame modifier: %q", modStr)
		}

		out = append(out, mod)
	}
}

func (p *parser) grabVerbs() ([]ast.Content, ast.TenseAspect, error) {
	var verbs []ast.Content

	for {
		verbStr := ""
		for {
			if p.eof() {
				return nil, "", errUnexpectedEOF
			}

			verbStr += string(p.curr().C) + string(p.curr().V)

			if p.curr().V != phon.E {
				break
			} else {
				p.i++
			}
		}

		p.i++
		if p.eof() {
			return nil, "", errUnexpectedEOF
		}
		verbStr += string(p.curr().C)

		verb, ok := dictionary.Dictionary[verbStr]
		if !ok {
			return nil, "", fmt.Errorf("undefined verb: %q", verbStr)
		}
		verbs = append(verbs, verb)

		taVow := p.curr().V
		p.i++

		switch taVow {
		case phon.A:
			return verbs, ast.ImperfectiveNonPast, nil
		case phon.O:
			return verbs, ast.ImperfectivePast, nil
		case phon.E:
			return verbs, ast.Perfective, nil
		case phon.I:
			// do nothing, keep chaining verbs
		default:
			panic("Unknown vowel")
		}
	}
}

func (p *parser) grabAttitudinal() (ast.Attitudinal, error) {
	if p.eof() {
		return "", errUnexpectedEOF
	}

	if p.curr().V == phon.I {
		return "", fmt.Errorf("invalid attitudinal")
	}

	sylls := []phon.Syllable{p.curr()}
	if p.curr().V == phon.E {
		p.i++
		if p.eof() {
			return "", errUnexpectedEOF
		}
		sylls = append(sylls, p.curr())
	}
	p.i++

	attStr := phon.Romanize(sylls)
	att, ok := dictionary.Attitudinals[attStr]
	if !ok {
		return "", fmt.Errorf("undefined attitudinal: %q", attStr)
	}

	return att, nil
}

func ParseText(s string) ([]ast.Sentence, error) {
	sylls, err := parsePhon(s)
	if err != nil {
		return nil, err
	}

	parser := parser{sylls, 0}

	return parser.grabText()
}

func ParseNP(s string) (ast.NounPhrase, error) {
	sylls, err := parsePhon(s)
	if err != nil {
		return ast.NounPhrase{}, err
	}

	parser := parser{sylls, 0}

	return parser.grabNounPhrase()
}

type ParseResultType int

const (
	UndefinedParseResultType ParseResultType = iota
	NounPhraseResult
	TextResult
)

type ParseResult struct {
	ResultType ParseResultType
	NounPhrase ast.NounPhrase
	Text       []ast.Sentence
}

func Parse(s string) (ParseResult, error) {
	sylls, err := parsePhon(s)
	if err != nil {
		return ParseResult{}, err
	}

	parser := parser{sylls, 0}

	// Text-initial s is parsed as the start of a TAME word, so the text does not start with a noun phrase
	if sylls[0].C != phon.S {
		np, err := parser.grabNounPhrase()
		if err != nil {
			return ParseResult{}, err
		}

		if parser.eof() {
			return ParseResult{
				ResultType: NounPhraseResult,
				NounPhrase: np,
			}, nil
		}
	}

	parser.i = 0

	sentences, err := parser.grabText()
	if err != nil {
		return ParseResult{}, err
	}

	return ParseResult{
		ResultType: TextResult,
		Text:       sentences,
	}, nil
}

func (pr ParseResult) Result() interface{} {
	switch pr.ResultType {
	case NounPhraseResult:
		return pr.NounPhrase
	case TextResult:
		return pr.Text
	default:
		panic("Unknown result type")
	}
}
