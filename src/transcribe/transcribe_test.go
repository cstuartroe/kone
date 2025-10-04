package transcribe

import (
	"testing"

	"github.com/cstuartroe/kone/src/parser"
)

func TestTranscriptionIdempotence(t *testing.T) {
	testcases := []string{
		"ma ve se lana sa.",
		"ma ne na ve sale mana.",
		"ne mola vo le hepala he se mana",
		"ne mola vi lana ve le hepala he se mana.",
		"ne homa sovi",
		"ne homi mola",
		"ne mola ne ne tana",
		"ne mola sone ne tana",
		"ke sekola",
		"ta ne ma ne na",
	}

	for _, tc := range testcases {
		t.Run(tc, func(t *testing.T) {
			text, err := parser.Parse(tc)
			if err != nil {
				t.Fatal(err)
			}

			transcription := TranscribeParseResult(text)

			if transcription != tc {
				t.Errorf("Mismatching transcriptions: got = %q, want = %q", transcription, tc)
			}
		})
	}
}

func TestNormalization(t *testing.T) {
	testcases := []struct {
		source string
		normal string
	}{
		{
			"maveselanasa",
			"ma ve se lana sa.",
		},
		{
			"na hi mola",
			"ne mola",
		},
		{
			"na ho se mola",
			"ne mola",
		},
		{
			"na si alie",
			"na si Halihe",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.source, func(t *testing.T) {
			text, err := parser.Parse(tc.source)
			if err != nil {
				t.Error(err)
			}

			transcription := TranscribeParseResult(text)

			if transcription != tc.normal {
				t.Errorf("Mismatching transcriptions: got = %q, want = %q", transcription, tc.normal)
			}
		})
	}
}

func TestJapanese(t *testing.T) {
	testcases := []struct {
		source   string
		japanese string
	}{
		{
			"ma ne na ve sale mana.",
			"まねなゑされ食な。",
		},
		{
			"na si alie he sale hala.",
			"なしアリエえされ高ら。",
		},
		{
			"poka ni ma se",
			"ほかにませ",
		},
		{
			"ne mola sone ne tana",
			"ね女らそねね男な",
		},
		{
			"ta se le pani miti sekola he se maha.",
			"たせれ飯に甘ちせこらえせ好あ。",
		},
		{
			"ka si tihase",
			"かしチアセ",
		},
	}

	for _, tc := range testcases {
		t.Run(tc.source, func(t *testing.T) {
			text, err := parser.Parse(tc.source)
			if err != nil {
				t.Error(err)
			}

			japanese := JTranscribeParseResult(text)

			if japanese != tc.japanese {
				t.Errorf("Mismatching Japanese: got = %q, want = %q", japanese, tc.japanese)
			}
		})
	}
}
