package dictionary

import (
	"github.com/cstuartroe/kone/src/ast"
	"github.com/cstuartroe/kone/src/phon"
)

func cont(id string, kanji string) ast.Content {
	return ast.Content{
		Id:    id,
		Kanji: kanji,
	}
}

var Dictionary = map[string]ast.Content{
	"nih": cont("exist", "有"),
	"man": cont("eat", "食"),
	"lan": cont("learn", "学"),
	"vit": cont("see", "見"),
	"loh": cont("flow", "流"),
	"son": cont("shine", "光"),
	"lot": cont("fight", "争"),
	"tah": cont("carry", "帯"),
	"sap": cont("know", "知"),
	"tal": cont("speak", "話"),
	"lit": cont("read", "読"),
	"siv": cont("die", "死"),
	"vah": cont("go", "行"),
	"pil": cont("buy", "買"),

	"tan": cont("male", "男"),
	"mol": cont("female", "女"),
	"kik": cont("small", "小"),
	"hal": cont("tall", "高"),
	"hat": cont("hot", "熱"),
	"lih": cont("strong", "力"),
	"mit": cont("sweet", "甘"),
	"mah": cont("good", "好"),
	"nil": cont("blue", "藍"),
	"sav": cont("green", "緑"),
	"piv": cont("yellow", "黄"),
	"hon": cont("red", "紅"),
	"pot": cont("white", "白"),
	"kal": cont("black", "黒"),

	"vas": cont("water", "水"),
	"lak": cont("milk", "乳"),
	"von": cont("air", "気"),
	"til": cont("cloth", "布"),
	"hom": cont("human", "人"),
	"mam": cont("parent", "親"),
	"kot": cont("dog", "犬"),
	"mav": cont("cat", "猫"),
	"pal": cont("plant", "植"),
	"kas": cont("house", "屋"),
	"tip": cont("type", "型"),
	"pan": cont("carb", "飯"),
	"tap": cont("book", "書"),

	"hepal": cont("apple", "檎"),
	"menok": cont("mango", "芒"),
	"sekol": cont("chocolate", ""),
	"kehav": cont("coffee", ""),
	"tehah": cont("tea", "茶"),
}

var CaseConsonants = map[phon.Consonant]ast.Case{
	phon.H: ast.Patient,
	phon.V: ast.Agent,

	phon.K: ast.AllativeExperiencer,
	phon.T: ast.Locative,
	phon.P: ast.AblativeContrastive,

	phon.S: ast.GenitiveDative,
	phon.M: ast.GerundComparative,
	phon.L: ast.CauseeInstrumental,
}

var NounClassConsonants = map[phon.Consonant]ast.NounClass{
	phon.M: ast.NounClass(ast.FirstPerson),
	phon.T: ast.NounClass(ast.SecondPerson),
	phon.N: ast.NounClass(ast.Animate),
	phon.L: ast.NounClass(ast.SemiAnimate),
	phon.K: ast.NounClass(ast.InanimateCountable),
	phon.V: ast.NounClass(ast.Uncountable),
	phon.P: ast.Relational,
	phon.H: ast.NounClass(ast.Time),
}

var Relationals = map[string]ast.Relation{
	"it": ast.RTop,
	"at": ast.RVMiddle,
	"ot": ast.RBottom,

	"in": ast.RFront,
	"an": ast.RGeneric,
	"on": ast.RBack,

	"il": ast.RLeft,
	"al": ast.RHCenter,
	"ol": ast.RRight,

	"ip": ast.RSurface,
	"ap": ast.RInterior,
	"op": ast.RCore,

	"ik": ast.RVicinity,
	"ak": ast.RFar,
	"ok": ast.ROpposite,

	"im": ast.RNorth,
	"om": ast.RSouth,
	"am": ast.RWest,
	"em": ast.REast,
}

var TameModifiers = map[string]ast.TameModifier{
	"al": ast.TNegative,
	"ak": ast.TPotential,
	"av": ast.TWant,
	"ap": ast.TOptative,
	"at": ast.TTry,

	"os": ast.THearsayEvidential,
	"om": ast.TDeductionEvidential,

	"iv": ast.TProspective,
	"ik": ast.TInchoative,
	"it": ast.TProgressive,
	"ip": ast.TCessative,
	"im": ast.TGnomic,
	"ih": ast.TRepetitive,
	"il": ast.TDiminutive,
	"is": ast.TContinuative,
	"in": ast.TAgain,
}

var Attitudinals = map[string]ast.Attitudinal{
	"sa":   ast.AssertiveAtt,
	"so":   ast.InterrogativeAtt,
	"seti": ast.ThenAtt,
	"sepa": ast.HortativeAtt,
	"seko": ast.ThereforeAtt,
}

var Specials = map[string]ast.SpecialType{
	"vi": ast.SNegative,
	"ke": ast.SWhich,
	"si": ast.SThis,
	"lo": ast.SOnly,
}

var Coordinators = map[string]ast.NounCoordination{
	"n":   ast.AndC,
	"son": ast.OrC,
}

var DigitConsonants = map[phon.Consonant]int64{
	phon.K: 1,
	phon.N: 2,
	phon.S: 3,
	phon.M: 4,
	phon.T: 5,
	phon.V: 6,
	phon.H: 7,
	phon.L: 8,
	phon.P: 9,
}

var PowerConsonants = map[phon.Consonant]int64{
	phon.K: 1,
	phon.N: 2,
	phon.S: 3,
	phon.M: 6,
	phon.T: 12,
	phon.V: 24,
	phon.H: 48,
	phon.L: 96,
	phon.P: 192,
}
