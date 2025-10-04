package transcribe

import (
	"fmt"

	"github.com/cstuartroe/kone/src/ast"
	"github.com/cstuartroe/kone/src/parser"
	"github.com/cstuartroe/kone/src/phon"
)

var kanaTable = map[string]struct {
	hira string
	kata string
}{
	"ha": {"あ", "ア"},
	"hi": {"い", "イ"},
	"he": {"え", "エ"},
	"ho": {"お", "オ"},

	"ka": {"か", "カ"},
	"ki": {"き", "キ"},
	"ke": {"け", "ケ"},
	"ko": {"こ", "コ"},

	"sa": {"さ", "サ"},
	"si": {"し", "シ"},
	"se": {"せ", "セ"},
	"so": {"そ", "ソ"},

	"ta": {"た", "タ"},
	"ti": {"ち", "チ"},
	"te": {"て", "テ"},
	"to": {"と", "ト"},

	"na": {"な", "ナ"},
	"ni": {"に", "ニ"},
	"ne": {"ね", "ネ"},
	"no": {"の", "ノ"},

	"pa": {"は", "ハ"},
	"pi": {"ひ", "ヒ"},
	"pe": {"へ", "ヘ"},
	"po": {"ほ", "ホ"},

	"ma": {"ま", "マ"},
	"mi": {"み", "ミ"},
	"me": {"め", "メ"},
	"mo": {"も", "モ"},

	"la": {"ら", "ラ"},
	"li": {"り", "リ"},
	"le": {"れ", "レ"},
	"lo": {"ろ", "ロ"},

	"va": {"わ", "ワ"},
	"vi": {"ゐ", "ヰ"},
	"ve": {"ゑ", "ヱ"},
	"vo": {"を", "ヲ"},
}

func rom2kana(rom string, kata bool) string {
	err := fmt.Errorf("invalid rom: %q", rom)

	if len(rom)%2 != 0 {
		panic(err)
	}

	out := ""
	for i := 0; i < len(rom); i += 2 {
		syll := rom[i : i+2]
		kana, ok := kanaTable[syll]
		if !ok {
			panic(err)
		}
		if kata {
			out += kana.kata
		} else {
			out += kana.hira
		}
	}

	return out
}

func JTranscribeParseResult(pr parser.ParseResult) string {
	switch pr.ResultType {
	case parser.NounPhraseResult:
		return JTranscribeNounPhrase(pr.NounPhrase)
	case parser.TextResult:
		return JTranscribeSentences(pr.Text)
	default:
		panic("Unknown result type")
	}
}

func JTranscribeSentences(sentences []ast.Sentence) string {
	out := ""
	for _, sent := range sentences {
		out += jTranscribeSentence(sent)
	}
	return out
}

func jTranscribeSentence(sentence ast.Sentence) string {
	out := jTranscribeClause(sentence.Clause)

	for _, arg := range sentence.FocusArgs {
		out += jTranscribeVerbalArgument(arg)
	}

	if sentence.Attitudinal != "" {
		out += rom2kana(ReverseAttitudinals[sentence.Attitudinal], false)
	}

	out += "。"

	return out
}

func jTranscribeClause(clause ast.Clause) string {
	out := ""

	for _, arg := range clause.Args {
		out += jTranscribeVerbalArgument(arg)
	}

	tameRom := "s"
	for _, mod := range clause.TameModifiers {
		tameRom += ReverseTameModifiers[mod]
	}
	tameRom += "e"
	out += rom2kana(tameRom, false)

	out += jTranscribeVerbs(clause.Verbs, clause.TenseAspect)

	return out
}

func jTranscribeVerbalArgument(arg ast.VerbalArgument) string {
	out := JTranscribeNounPhrase(arg.NP)

	out += rom2kana(ReverseCaseConsonants[arg.Case]+DefinitenessVowels[arg.Definite], false)

	return out
}

func JTranscribeNounPhrase(np ast.NounPhrase) string {
	out := ""

	if np.Coordinated != nil {
		out += JTranscribeNounPhrase(np.Coordinated.NP)
		out += rom2kana(ReverseCoordinations[np.Coordinated.CType]+DefinitenessVowels[np.Coordinated.Definite], false)
	}

	nhStr, contractFirstRelative := transcribeNounHead(np)
	out += rom2kana(nhStr, false)

	if contractFirstRelative {
		rc := np.Modifiers[0].(ast.RelativeClause)
		out += jTranscribeVerbs(rc.Clause.Verbs, rc.Clause.TenseAspect)
	}

	for i, nm := range np.Modifiers {
		if i == 0 && contractFirstRelative {
			continue
		}

		out += jTranscribeNounModifier(nm)
	}

	return out
}

func jTranscribeVerbs(verbs []ast.Content, ta ast.TenseAspect) string {
	out := ""

	for i, verb := range verbs {
		form := ReverseDictionary[verb.Id]
		if len(verb.Kanji) > 0 {
			out += verb.Kanji
		} else {
			out += rom2kana(form[:len(form)-1], false)
		}
		lastSyll := form[len(form)-1:]

		if i < len(verbs)-1 {
			lastSyll += "i"
		} else {
			lastSyll += TenseAspectVowels[ta]
		}

		out += rom2kana(lastSyll, false)
	}

	return out
}

func jTranscribeNounModifier(nm ast.NounModifier) string {
	switch p := nm.(type) {
	case ast.ProperName:
		name := phon.Romanize(p.Syllables) + string(p.Final) + "e"
		return rom2kana("si", false) + rom2kana(name, true)
	case ast.Special:
		return rom2kana("so"+ReverseSpecials[p.SpecialType], false)
	case ast.PostpositiveOblique:
		return rom2kana("ni", false) + jTranscribeVerbalArgument(p.Arg)
	case ast.Numeral:
		// TODO
	case ast.RelativeClause:
		return jTranscribeRelativeClause(p)
	}

	panic("transcribeNounModifier fallthrough")
}

func jTranscribeRelativeClause(rc ast.RelativeClause) string {
	out := ""
	caseCons := ReverseCaseConsonants[rc.HeadCase]

	if len(rc.Clause.Args) == 0 && len(rc.Clause.TameModifiers) == 0 {
		out += rom2kana(caseCons+"i", false)
	} else {
		out += rom2kana(caseCons+"o", false)

		for _, arg := range rc.Clause.Args {
			out += jTranscribeVerbalArgument(arg)
		}

		modStr := "s"
		for _, mod := range rc.Clause.TameModifiers {
			modStr += ReverseTameModifiers[mod]
		}
		modStr += "e"
		out += rom2kana(modStr, false)
	}

	out += jTranscribeVerbs(rc.Clause.Verbs, rc.Clause.TenseAspect)

	return out
}
