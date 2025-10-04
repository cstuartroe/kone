package phon

import (
	"fmt"
	"strings"
)

type Consonant string

const (
	M Consonant = "m"
	N Consonant = "n"

	P Consonant = "p"
	T Consonant = "t"
	K Consonant = "k"

	V Consonant = "v"
	L Consonant = "l"

	S Consonant = "s"
	H Consonant = "h"
)

type Vowel string

const (
	A Vowel = "a"
	E Vowel = "e"
	I Vowel = "i"
	O Vowel = "o"
)

type Syllable struct {
	C Consonant
	V Vowel
}

func Romanize(sylls []Syllable) string {
	out := ""
	for _, syll := range sylls {
		out += string(syll.C) + string(syll.V)
	}
	return out
}

const consonants = "mlnptkvsh"
const vowels = "aeio"

func IsC(c byte) bool {
	return strings.ContainsRune(consonants, rune(c))
}

func IsV(v byte) bool {
	return strings.ContainsRune(vowels, rune(v))
}

func CastC(c byte) Consonant {
	if !IsC(c) {
		panic(fmt.Sprintf("Invalid consonant %q", c))
	}
	return Consonant(c)
}

func CastV(v byte) Vowel {
	if !IsV(v) {
		panic(fmt.Sprintf("Invalid vowel %q", v))
	}
	return Vowel(v)
}
