package components

import "tss20/internal/ecs"

type UnitAttribute int

const (
	AttributeEarth UnitAttribute = iota
	AttributeWater
	AttributeFire
	AttributeWind
	AttributeLight
	AttributeDark
)

type AttributeComponent struct {
	Attribute    UnitAttribute
	Defense      int
	MagicDefense int
	Speed        int
	Luck         int
}

func (c *AttributeComponent) Type() ecs.ComponentType {
	return ecs.ComponentTypeAttribute
}

func NewAttributeComponent(attr UnitAttribute, defense, magicDefense, speed, luck int) *AttributeComponent {
	return &AttributeComponent{
		Attribute:    attr,
		Defense:      defense,
		MagicDefense: magicDefense,
		Speed:        speed,
		Luck:         luck,
	}
}

var attributeAdvantage = map[UnitAttribute]UnitAttribute{
	AttributeEarth:  AttributeWater,
	AttributeWater:  AttributeFire,
	AttributeFire:   AttributeWind,
	AttributeWind:   AttributeEarth,
	AttributeLight:  AttributeDark,
	AttributeDark:   AttributeLight,
}

func GetAttributeMultiplier(attacker, defender UnitAttribute) float64 {
	if attributeAdvantage[attacker] == defender {
		return 1.5
	}
	if attributeAdvantage[defender] == attacker {
		return 0.75
	}
	return 1.0
}

func (a UnitAttribute) String() string {
	switch a {
	case AttributeEarth:
		return "土"
	case AttributeWater:
		return "水"
	case AttributeFire:
		return "火"
	case AttributeWind:
		return "风"
	case AttributeLight:
		return "光"
	case AttributeDark:
		return "暗"
	default:
		return "无"
	}
}
