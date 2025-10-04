package transcribe

import (
	"slices"
	"strings"

	"github.com/cstuartroe/kone/src/ast"
	"github.com/cstuartroe/kone/src/parser"
	"github.com/cstuartroe/kone/src/phon"
)

var continuationAttitudinals = []ast.Attitudinal{
	ast.ThenAtt,
	ast.ThereforeAtt,
}

func TranscribeParseResult(pr parser.ParseResult) string {
	switch pr.ResultType {
	case parser.NounPhraseResult:
		return TranscribeNounPhrase(pr.NounPhrase)
	case parser.TextResult:
		return TranscribeSentences(pr.Text)
	default:
		panic("Unknown result type")
	}
}

func TranscribeSentences(sentences []ast.Sentence) string {
	out := ""
	for i, sent := range sentences {
		if i > 0 {
			out += " "
		}
		out += transcribeSentence(sent)
	}
	return out
}

func transcribeSentence(sentence ast.Sentence) string {
	out := transcribeClause(sentence.Clause)

	for _, arg := range sentence.FocusArgs {
		out += " si " + transcribeVerbalArgument(arg)
	}

	if sentence.Attitudinal != "" {
		out += " " + ReverseAttitudinals[sentence.Attitudinal]
	}
	if sentence.Attitudinal == ast.InterrogativeAtt {
		out += "?"
	} else if slices.Contains(continuationAttitudinals, sentence.Attitudinal) {
		// pass
	} else {
		out += "."
	}

	return out
}

func transcribeClause(clause ast.Clause) string {
	out := ""

	for _, arg := range clause.Args {
		out += transcribeVerbalArgument(arg) + " "
	}

	out += "s"
	for _, mod := range clause.TameModifiers {
		out += ReverseTameModifiers[mod]
	}
	out += "e "

	out += transcribeVerbs(clause.Verbs, clause.TenseAspect)

	return out
}

func transcribeVerbalArgument(arg ast.VerbalArgument) string {
	return TranscribeNounPhrase(arg.NP) + " " + ReverseCaseConsonants[arg.Case] + DefinitenessVowels[arg.Definite]
}

func transcribeNounHead(np ast.NounPhrase) (string, bool) {
	out := ""

	out += ReverseNounClassConsonants[np.Head.Class()]
	switch p := np.Head.(type) {
	case ast.RelationalNounHead:
		out += ReverseRelationals[p.Relation]
	}

	contractFirstRelative := false
	if len(np.Modifiers) > 0 {
		switch p := np.Modifiers[0].(type) {
		case ast.RelativeClause:
			contractFirstRelative = p.HeadCase == ast.Patient && len(p.Clause.Args) == 0 && len(p.Clause.TameModifiers) == 0
		}
	}

	switch np.Number {
	case ast.Singular:
		if contractFirstRelative {
			out += "e"
		} else {
			out += "a"
		}
	case ast.Plural:
		if contractFirstRelative {
			out += "i"
		} else {
			out += "o"
		}
	}

	return out, contractFirstRelative
}

func TranscribeNounPhrase(np ast.NounPhrase) string {
	out := ""

	if np.Coordinated != nil {
		out += TranscribeNounPhrase(np.Coordinated.NP)
		out += " "
		out += ReverseCoordinations[np.Coordinated.CType]
		out += DefinitenessVowels[np.Coordinated.Definite]
		out += " "
	}

	nhStr, contractFirstRelative := transcribeNounHead(np)
	out += nhStr

	if contractFirstRelative {
		rc := np.Modifiers[0].(ast.RelativeClause)
		out += " " + transcribeVerbs(rc.Clause.Verbs, rc.Clause.TenseAspect)
	}

	for i, nm := range np.Modifiers {
		if i == 0 && contractFirstRelative {
			continue
		}

		out += " " + transcribeNounModifier(nm)
	}

	return out
}

func transcribeVerbs(verbs []ast.Content, ta ast.TenseAspect) string {
	out := ""

	for i, verb := range verbs {
		out += ReverseDictionary[verb.Id]
		if i == len(verbs)-1 {
			out += TenseAspectVowels[ta]
		} else {
			out += "i "
		}
	}

	return out
}

func transcribeNounModifier(nm ast.NounModifier) string {
	switch p := nm.(type) {
	case ast.ProperName:
		name := phon.Romanize(p.Syllables) + string(p.Final) + "e"
		return "si " + strings.ToUpper(name[0:1]) + name[1:]
	case ast.Special:
		return "so" + ReverseSpecials[p.SpecialType]
	case ast.PostpositiveOblique:
		return "ni " + transcribeVerbalArgument(p.Arg)
	case ast.Numeral:
		// TODO
	case ast.RelativeClause:
		return transcribeRelativeClause(p)
	}

	panic("transcribeNounModifier fallthrough")
}

func transcribeRelativeClause(rc ast.RelativeClause) string {
	out := ReverseCaseConsonants[rc.HeadCase]

	if len(rc.Clause.Args) == 0 && len(rc.Clause.TameModifiers) == 0 {
		out += "i "
	} else {
		out += "o"

		for _, arg := range rc.Clause.Args {
			out += " " + transcribeVerbalArgument(arg)
		}

		out += " s"
		for _, mod := range rc.Clause.TameModifiers {
			out += ReverseTameModifiers[mod]
		}
		out += "e "
	}

	out += transcribeVerbs(rc.Clause.Verbs, rc.Clause.TenseAspect)

	return out
}
