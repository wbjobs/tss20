package components

type UnitTemplate struct {
	Name            string
	UnitType        string
	MaxHP           int
	AttackPower     int
	MinAttackRange  int
	MaxAttackRange  int
	AttackType      int
	Movement        int
	Attribute       int
	Defense         int
	MagicDefense    int
	Speed           int
	Luck            int
}

var DefaultUnitTemplates = map[string]*UnitTemplate{
	"warrior": {
		Name:           "战士",
		UnitType:       "warrior",
		MaxHP:          100,
		AttackPower:    25,
		MinAttackRange: 1,
		MaxAttackRange: 1,
		AttackType:     int(AttackTypeMelee),
		Movement:       3,
		Attribute:      int(AttributeEarth),
		Defense:        15,
		MagicDefense:   8,
		Speed:          8,
		Luck:           10,
	},
	"archer": {
		Name:           "弓箭手",
		UnitType:       "archer",
		MaxHP:          70,
		AttackPower:    30,
		MinAttackRange: 2,
		MaxAttackRange: 4,
		AttackType:     int(AttackTypeRanged),
		Movement:       3,
		Attribute:      int(AttributeWind),
		Defense:        8,
		MagicDefense:   5,
		Speed:          12,
		Luck:           15,
	},
	"mage": {
		Name:           "法师",
		UnitType:       "mage",
		MaxHP:          60,
		AttackPower:    35,
		MinAttackRange: 2,
		MaxAttackRange: 3,
		AttackType:     int(AttackTypeMagic),
		Movement:       2,
		Attribute:      int(AttributeFire),
		Defense:        5,
		MagicDefense:   15,
		Speed:          9,
		Luck:           12,
	},
	"knight": {
		Name:           "骑士",
		UnitType:       "knight",
		MaxHP:          120,
		AttackPower:    28,
		MinAttackRange: 1,
		MaxAttackRange: 1,
		AttackType:     int(AttackTypeMelee),
		Movement:       4,
		Attribute:      int(AttributeWater),
		Defense:        20,
		MagicDefense:   10,
		Speed:          10,
		Luck:           8,
	},
	"healer": {
		Name:           "治疗师",
		UnitType:       "healer",
		MaxHP:          65,
		AttackPower:    15,
		MinAttackRange: 1,
		MaxAttackRange: 2,
		AttackType:     int(AttackTypeMagic),
		Movement:       3,
		Attribute:      int(AttributeLight),
		Defense:        6,
		MagicDefense:   18,
		Speed:          11,
		Luck:           20,
	},
}

func GetUnitTemplate(unitType string) *UnitTemplate {
	if tpl, ok := DefaultUnitTemplates[unitType]; ok {
		return tpl
	}
	return DefaultUnitTemplates["warrior"]
}
