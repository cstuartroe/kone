package dictionary

import (
	"testing"

	"github.com/cstuartroe/kone/src/phon"
)

func TestIdUniqueness(t *testing.T) {
	idsSet := map[string]bool{}
	for _, content := range Dictionary {
		if _, ok := idsSet[content.Id]; ok {
			t.Errorf("Duplicate dictionary entry: %q", content.Id)
		}
		idsSet[content.Id] = true
	}
}

func TestKanjiUniqueness(t *testing.T) {
	kanjiSet := map[string]bool{}
	for _, content := range Dictionary {
		if len(content.Kanji) == 0 {
			continue
		}

		if content.Kanji[0] < 228 || content.Kanji[0] > 233 {
			t.Errorf("Not a kanji: %q", content.Kanji)
		}
		if len(content.Kanji) != 3 {
			t.Errorf("Too many kanji: %q", content.Kanji)
		}
		if _, ok := kanjiSet[content.Kanji]; ok {
			t.Errorf("Duplicate kanji: %q", content.Kanji)
		}
		kanjiSet[content.Kanji] = true
	}
}

func TestFormValidity(t *testing.T) {
	for form := range Dictionary {
		if len(form) < 3 || len(form)%2 == 0 {
			t.Errorf("Invalid form: %q", form)
		}
		numSyllables := len(form) / 2

		for i := range numSyllables {
			if !phon.IsC(form[i*2]) {
				t.Errorf("Invalid form: %q", form)
			}
			if phon.IsV(form[i*2+1]) {
				v := phon.CastV(form[i*2+1])
				if (v == phon.E) != (i < numSyllables-1) {
					t.Errorf("Invalid form: %q", form)
				}
			} else {
				t.Errorf("Invalid form: %q", form)
			}
		}
		if !phon.IsC(form[len(form)-1]) {
			t.Errorf("Invalid form: %q", form)
		}
	}
}

func TestRelationalFormValidity(t *testing.T) {
	for form := range Relationals {
		t.Run(form, func(t *testing.T) {
			if len(form) != 2 || !phon.IsV(form[0]) || !phon.IsC(form[1]) {
				t.Errorf("invalid relational: %q", form)
			}
		})
	}
}

func TestTameFormValidity(t *testing.T) {
	for form := range TameModifiers {
		t.Run(form, func(t *testing.T) {
			if len(form) != 2 || !phon.IsV(form[0]) || !phon.IsC(form[1]) || form[0] == 'e' {
				t.Errorf("invalid TAME modifier: %q", form)
			}
		})
	}
}

func TestAttitudinalFormValidity(t *testing.T) {
	for form := range Attitudinals {
		t.Run(form, func(t *testing.T) {
			if form[0] != 's' {
				t.Errorf("invalid attitudinal: %q", form)
			}

			if len(form) == 2 {
				if !phon.IsV(form[1]) {
					t.Errorf("invalid attitudinal: %q", form)
				}
			} else if len(form) == 4 {
				if form[1] != 'e' || !phon.IsC(form[2]) || !phon.IsV(form[3]) {
					t.Errorf("invalid attitudinal: %q", form)
				}
			} else {
				t.Errorf("invalid attitudinal: %q", form)
			}
		})
	}
}
