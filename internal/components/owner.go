package components

import "tss20/internal/ecs"

type OwnerComponent struct {
	PlayerID string
	UnitName string
	UnitType string
}

func (c *OwnerComponent) Type() ecs.ComponentType {
	return ecs.ComponentTypeOwner
}

func NewOwnerComponent(playerID, unitName, unitType string) *OwnerComponent {
	return &OwnerComponent{
		PlayerID: playerID,
		UnitName: unitName,
		UnitType: unitType,
	}
}
