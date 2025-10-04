package transcribe

import (
	"github.com/cstuartroe/kone/src/ast"
	"github.com/cstuartroe/kone/src/dictionary"
)

var ReverseDictionary = map[string]string{}
var ReverseCaseConsonants = map[ast.Case]string{}
var ReverseNounClassConsonants = map[ast.NounClass]string{}
var ReverseRelationals = map[ast.Relation]string{}
var ReverseTameModifiers = map[ast.TameModifier]string{}
var ReverseAttitudinals = map[ast.Attitudinal]string{}
var ReverseSpecials = map[ast.SpecialType]string{}
var ReverseCoordinations = map[ast.NounCoordination]string{}

var DefinitenessVowels = map[bool]string{
	true:  "e",
	false: "a",
}

var TenseAspectVowels = map[ast.TenseAspect]string{
	ast.ImperfectiveNonPast: "a",
	ast.ImperfectivePast:    "o",
	ast.Perfective:          "e",
}

func init() {
	for form, content := range dictionary.Dictionary {
		ReverseDictionary[content.Id] = form
	}
	for consonant, nc := range dictionary.CaseConsonants {
		ReverseCaseConsonants[nc] = string(consonant)
	}
	for consonant, nc := range dictionary.NounClassConsonants {
		ReverseNounClassConsonants[nc] = string(consonant)
	}
	for form, rel := range dictionary.Relationals {
		ReverseRelationals[rel] = form
	}
	for form, mod := range dictionary.TameModifiers {
		ReverseTameModifiers[mod] = form
	}
	for form, att := range dictionary.Attitudinals {
		ReverseAttitudinals[att] = form
	}
	for form, spec := range dictionary.Specials {
		ReverseSpecials[spec] = form
	}
	for form, coord := range dictionary.Coordinators {
		ReverseCoordinations[coord] = form
	}
}
