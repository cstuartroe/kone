package ast

import "github.com/cstuartroe/kone/src/phon"

type NounClass string
type SimpleNounClass NounClass

const (
	UndefinedPerson    NounClass       = ""
	FirstPerson        SimpleNounClass = "1st"
	SecondPerson       SimpleNounClass = "2nd"
	Animate            SimpleNounClass = "animate"
	SemiAnimate        SimpleNounClass = "semi-animate"
	InanimateCountable SimpleNounClass = "inanimate countable"
	Uncountable        SimpleNounClass = "uncountable"
	Relational         NounClass       = "relational"
	Time               SimpleNounClass = "time"
)

type NounNumber string

const (
	UndefinedNumber NounNumber = ""
	Singular        NounNumber = "singular"
	Plural          NounNumber = "plural"
)

type Relation string

const (
	RUndefined Relation = ""

	RTop     Relation = "top"
	RVMiddle Relation = "vertical middle"
	RBottom  Relation = "bottom"

	RFront   Relation = "front"
	RGeneric Relation = "generic"
	RBack    Relation = "back"

	RLeft    Relation = "left"
	RHCenter Relation = "horizontal center"
	RRight   Relation = "right"

	RSurface  Relation = "surface"
	RInterior Relation = "interior"
	RCore     Relation = "core"

	RVicinity Relation = "vicinity"
	RFar      Relation = "far"
	ROpposite Relation = "opposite"

	RNorth Relation = "north"
	RSouth Relation = "south"
	REast  Relation = "east"
	RWest  Relation = "west"
)

type Case string

const (
	UndefinedCase Case = ""

	Patient Case = "patient"
	Agent   Case = "agent"

	Locative            Case = "locative"
	AllativeExperiencer Case = "allative/experiencer"
	AblativeContrastive Case = "ablative/contrastive"

	GenitiveDative     Case = "genitive/dative"
	GerundComparative  Case = "gerund/comparative"
	CauseeInstrumental Case = "causee/instrumental"
)

type TenseAspect string

const (
	UndefinedTenseAspect TenseAspect = ""
	ImperfectiveNonPast  TenseAspect = "imperfective non-past"
	ImperfectivePast     TenseAspect = "imperfective past"
	Perfective           TenseAspect = "perfective"
)

type TameModifier string

const (
	TUndefined TameModifier = ""

	TNegative  TameModifier = "negative"
	TPotential TameModifier = "potential"
	TWant      TameModifier = "want"
	TOptative  TameModifier = "optative"
	TTry       TameModifier = "try"

	THearsayEvidential   TameModifier = "hearsay evidential"
	TDeductionEvidential TameModifier = "deduction evidential"

	TProspective  TameModifier = "prospective"
	TInchoative   TameModifier = "inchoative"
	TProgressive  TameModifier = "progressive"
	TCessative    TameModifier = "cessative"
	TGnomic       TameModifier = "gnomic"
	TRepetitive   TameModifier = "repetitive"
	TDiminutive   TameModifier = "diminutive"
	TContinuative TameModifier = "continuative"
	TAgain        TameModifier = "again"
)

type SpecialType string

const (
	SUndefined SpecialType = ""
	SNegative  SpecialType = "negative"
	SWhich     SpecialType = "which"
	SThis      SpecialType = "this"
	SOnly      SpecialType = "only"
)

type Attitudinal string

const (
	ZeroAtt          Attitudinal = ""
	InterrogativeAtt Attitudinal = "interrogative"
	AssertiveAtt     Attitudinal = "assertive"
	ThenAtt          Attitudinal = "then"
	HortativeAtt     Attitudinal = "hortative"
	ThereforeAtt     Attitudinal = "therefore"
)

type Content struct {
	Id    string
	Kanji string
}

type NounHead interface {
	Class() NounClass
}

type SimpleNounHead struct {
	Nclass SimpleNounClass
}

func (h SimpleNounHead) Class() NounClass {
	return NounClass(h.Nclass)
}

type RelationalNounHead struct {
	Relation Relation
}

func (h RelationalNounHead) Class() NounClass {
	return Relational
}

type NounCoordination string

const (
	UndefinedC NounCoordination = ""
	// GenitiveM
	AndC = "and"
	OrC  = "or"
)

type NounPhrase struct {
	Coordinated *CoordinatedNoun
	Head        NounHead
	Number      NounNumber
	Modifiers   []NounModifier
}

type CoordinatedNoun struct {
	NP       NounPhrase
	CType    NounCoordination
	Definite bool
}

type VerbalArgument struct {
	NP       NounPhrase
	Case     Case
	Definite bool
}

type NounModifier interface {
	M()
}

func (rc RelativeClause) M()     {}
func (n Numeral) M()             {}
func (pn ProperName) M()         {}
func (s Special) M()             {}
func (o PostpositiveOblique) M() {}

type Clause struct {
	Args          []VerbalArgument
	TameModifiers []TameModifier
	Verbs         []Content
	TenseAspect   TenseAspect
}

type RelativeClause struct {
	HeadCase Case
	Clause   Clause
}

type Numeral struct {
	Integer int64
	Decimal uint64
}

type ProperName struct {
	Syllables []phon.Syllable
	Final     phon.Consonant
}

type Special struct {
	SpecialType SpecialType
}

type PostpositiveOblique struct {
	Arg VerbalArgument
}

type Sentence struct {
	Clause      Clause
	FocusArgs   []VerbalArgument
	Attitudinal Attitudinal
}
