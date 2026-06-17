package components

import (
	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
)

type PositionComponent struct {
	Coord hexgrid.HexCoord
}

func (c *PositionComponent) Type() ecs.ComponentType {
	return ecs.ComponentTypePosition
}

func NewPositionComponent(coord hexgrid.HexCoord) *PositionComponent {
	return &PositionComponent{Coord: coord}
}
