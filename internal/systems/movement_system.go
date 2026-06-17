package systems

import (
	"tss20/internal/components"
	"tss20/internal/ecs"
	"tss20/internal/hexgrid"
	"tss20/internal/pathfinding"
)

type MovementSystem struct {
	*ecs.BaseSystem
	Grid       *hexgrid.HexGrid
	PathFinder *pathfinding.OptimizedPathFinder
}

func NewMovementSystem(grid *hexgrid.HexGrid) *MovementSystem {
	config := pathfinding.DefaultConfig
	return &MovementSystem{
		BaseSystem: ecs.NewBaseSystem(
			ecs.ComponentTypePosition,
			ecs.ComponentTypeMovement,
			ecs.ComponentTypeOwner,
			ecs.ComponentTypeStatus,
		),
		Grid:       grid,
		PathFinder: pathfinding.NewOptimizedPathFinder(grid, config),
	}
}

func NewMovementSystemWithConfig(grid *hexgrid.HexGrid, config pathfinding.PathFinderConfig) *MovementSystem {
	return &MovementSystem{
		BaseSystem: ecs.NewBaseSystem(
			ecs.ComponentTypePosition,
			ecs.ComponentTypeMovement,
			ecs.ComponentTypeOwner,
			ecs.ComponentTypeStatus,
		),
		Grid:       grid,
		PathFinder: pathfinding.NewOptimizedPathFinder(grid, config),
	}
}

func (s *MovementSystem) Name() string {
	return "MovementSystem"
}

func (s *MovementSystem) Update(world *ecs.World, dt float64) {
}

func (s *MovementSystem) ValidateMove(world *ecs.World, entityID ecs.EntityID, target hexgrid.HexCoord, playerID string) (*MoveEventPayload, bool) {
	entity, ok := world.GetEntity(entityID)
	if !ok {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "实体不存在",
		}, false
	}

	ownerComp, ok := entity.GetComponent(ecs.ComponentTypeOwner)
	if !ok {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "单位没有所有者信息",
		}, false
	}
	owner := ownerComp.(*components.OwnerComponent)
	if owner.PlayerID != playerID {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "不能操作敌方单位",
		}, false
	}

	statusComp, ok := entity.GetComponent(ecs.ComponentTypeStatus)
	if ok {
		status := statusComp.(*components.StatusComponent)
		if status.IsStunned() {
			return &MoveEventPayload{
				EntityID: entityID,
				Success:  false,
				Reason:   "单位被眩晕，无法移动",
			}, false
		}
	}

	posComp, ok := entity.GetComponent(ecs.ComponentTypePosition)
	if !ok {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "单位没有位置组件",
		}, false
	}
	pos := posComp.(*components.PositionComponent)

	moveComp, ok := entity.GetComponent(ecs.ComponentTypeMovement)
	if !ok {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "单位没有移动组件",
		}, false
	}
	move := moveComp.(*components.MovementComponent)

	if move.HasMoved {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "本回合已移动",
		}, false
	}

	if pos.Coord.Equals(target) {
		return &MoveEventPayload{
			EntityID: entityID,
			From:     pos.Coord,
			To:       target,
			Success:  true,
			MoveCost: 0,
		}, true
	}

	if !s.Grid.IsValidCoord(target) {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "目标位置超出地图",
		}, false
	}

	if !s.Grid.IsPassable(target) {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "目标位置不可通行",
		}, false
	}

	result := s.PathFinder.FindPath(pos.Coord, target, move.CurrentMovePoint)
	if !result.Success {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "无法找到到达目标的路径",
		}, false
	}

	if result.TotalCost > move.CurrentMovePoint {
		return &MoveEventPayload{
			EntityID: entityID,
			Success:  false,
			Reason:   "移动力不足",
		}, false
	}

	return &MoveEventPayload{
		EntityID: entityID,
		PlayerID: playerID,
		From:     pos.Coord,
		To:       target,
		Path:     result.Path,
		MoveCost: result.TotalCost,
		Success:  true,
	}, true
}

func (s *MovementSystem) ExecuteMove(world *ecs.World, payload *MoveEventPayload) {
	entity, ok := world.GetEntity(payload.EntityID)
	if !ok {
		return
	}

	s.Grid.ClearOccupied(payload.From)

	posComp, _ := entity.GetComponent(ecs.ComponentTypePosition)
	pos := posComp.(*components.PositionComponent)
	pos.Coord = payload.To

	s.Grid.SetOccupied(payload.To, uint64(payload.EntityID))

	moveComp, _ := entity.GetComponent(ecs.ComponentTypeMovement)
	move := moveComp.(*components.MovementComponent)
	move.ConsumeMovePoint(payload.MoveCost)

	world.PublishEvent(ecs.Event{
		Type:    ecs.EventTypeUnitMoved,
		Payload: payload,
	})
}

func (s *MovementSystem) GetReachableCells(world *ecs.World, entityID ecs.EntityID, playerID string) (map[hexgrid.HexCoord]int, bool) {
	entity, ok := world.GetEntity(entityID)
	if !ok {
		return nil, false
	}

	ownerComp, ok := entity.GetComponent(ecs.ComponentTypeOwner)
	if !ok {
		return nil, false
	}
	owner := ownerComp.(*components.OwnerComponent)
	if owner.PlayerID != playerID {
		return nil, false
	}

	posComp, ok := entity.GetComponent(ecs.ComponentTypePosition)
	if !ok {
		return nil, false
	}
	pos := posComp.(*components.PositionComponent)

	moveComp, ok := entity.GetComponent(ecs.ComponentTypeMovement)
	if !ok {
		return nil, false
	}
	move := moveComp.(*components.MovementComponent)

	if move.HasMoved {
		return map[hexgrid.HexCoord]int{pos.Coord: 0}, true
	}

	return s.PathFinder.FindReachableCells(pos.Coord, move.CurrentMovePoint), true
}
