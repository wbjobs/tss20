package hexgrid

type TerrainType int

const (
	TerrainPlain TerrainType = iota
	TerrainForest
	TerrainMountain
	TerrainWater
	TerrainRoad
	TerrainCastle
)

type Terrain struct {
	Type              TerrainType
	Name              string
	MoveCost          int
	DefenseBonus      int
	EvasionBonus      float64
	AttackBonus       int
	Passable          bool
	DamageReduction   float64
}

var terrainDefinitions = map[TerrainType]Terrain{
	TerrainPlain: {
		Type:            TerrainPlain,
		Name:            "平原",
		MoveCost:        1,
		DefenseBonus:    0,
		EvasionBonus:    0.0,
		AttackBonus:     0,
		Passable:        true,
		DamageReduction: 0.0,
	},
	TerrainForest: {
		Type:            TerrainForest,
		Name:            "森林",
		MoveCost:        2,
		DefenseBonus:    2,
		EvasionBonus:    0.2,
		AttackBonus:     0,
		Passable:        true,
		DamageReduction: 0.1,
	},
	TerrainMountain: {
		Type:            TerrainMountain,
		Name:            "山地",
		MoveCost:        3,
		DefenseBonus:    4,
		EvasionBonus:    0.1,
		AttackBonus:     2,
		Passable:        true,
		DamageReduction: 0.2,
	},
	TerrainWater: {
		Type:            TerrainWater,
		Name:            "水域",
		MoveCost:        999,
		DefenseBonus:    0,
		EvasionBonus:    0.0,
		AttackBonus:     0,
		Passable:        false,
		DamageReduction: 0.0,
	},
	TerrainRoad: {
		Type:            TerrainRoad,
		Name:            "道路",
		MoveCost:        1,
		DefenseBonus:    -1,
		EvasionBonus:    -0.1,
		AttackBonus:     0,
		Passable:        true,
		DamageReduction: 0.0,
	},
	TerrainCastle: {
		Type:            TerrainCastle,
		Name:            "城堡",
		MoveCost:        1,
		DefenseBonus:    5,
		EvasionBonus:    0.3,
		AttackBonus:     3,
		Passable:        true,
		DamageReduction: 0.3,
	},
}

func GetTerrain(t TerrainType) Terrain {
	if terrain, ok := terrainDefinitions[t]; ok {
		return terrain
	}
	return terrainDefinitions[TerrainPlain]
}

func (t Terrain) IsPassable() bool {
	return t.Passable
}

func (t Terrain) GetMoveCost() int {
	return t.MoveCost
}
