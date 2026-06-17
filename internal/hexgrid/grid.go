package hexgrid

import "sync"

type HexCell struct {
	Coord     HexCoord
	Terrain   TerrainType
	Occupied  bool
	UnitID    uint64
}

type HexGrid struct {
	mu      sync.RWMutex
	cells   map[int]*HexCell
	width   int
	height  int
}

func NewHexGrid(width, height int) *HexGrid {
	grid := &HexGrid{
		cells:  make(map[int]*HexCell),
		width:  width,
		height: height,
	}
	grid.initialize()
	return grid
}

func (g *HexGrid) initialize() {
	for q := 0; q < g.width; q++ {
		for r := 0; r < g.height; r++ {
			coord := HexCoord{Q: q, R: r}
			cell := &HexCell{
				Coord:    coord,
				Terrain:  TerrainPlain,
				Occupied: false,
			}
			g.cells[coord.Hash()] = cell
		}
	}
}

func (g *HexGrid) GetCell(coord HexCoord) (*HexCell, bool) {
	g.mu.RLock()
	defer g.mu.RUnlock()
	cell, ok := g.cells[coord.Hash()]
	return cell, ok
}

func (g *HexGrid) SetTerrain(coord HexCoord, terrain TerrainType) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	cell, ok := g.cells[coord.Hash()]
	if !ok {
		return false
	}
	cell.Terrain = terrain
	return true
}

func (g *HexGrid) GetTerrain(coord HexCoord) (Terrain, bool) {
	cell, ok := g.GetCell(coord)
	if !ok {
		return Terrain{}, false
	}
	return GetTerrain(cell.Terrain), true
}

func (g *HexGrid) IsValidCoord(coord HexCoord) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	_, ok := g.cells[coord.Hash()]
	return ok
}

func (g *HexGrid) IsPassable(coord HexCoord) bool {
	terrain, ok := g.GetTerrain(coord)
	if !ok {
		return false
	}
	cell, ok := g.GetCell(coord)
	if !ok {
		return false
	}
	return terrain.IsPassable() && !cell.Occupied
}

func (g *HexGrid) GetMoveCost(coord HexCoord) int {
	terrain, ok := g.GetTerrain(coord)
	if !ok {
		return 999
	}
	return terrain.GetMoveCost()
}

func (g *HexGrid) SetOccupied(coord HexCoord, unitID uint64) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	cell, ok := g.cells[coord.Hash()]
	if !ok {
		return false
	}
	cell.Occupied = true
	cell.UnitID = unitID
	return true
}

func (g *HexGrid) ClearOccupied(coord HexCoord) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	cell, ok := g.cells[coord.Hash()]
	if !ok {
		return false
	}
	cell.Occupied = false
	cell.UnitID = 0
	return true
}

func (g *HexGrid) GetDistance(a, b HexCoord) int {
	return a.Distance(b)
}

func (g *HexGrid) GetNeighbors(coord HexCoord) []HexCoord {
	var neighbors []HexCoord
	for _, n := range coord.Neighbors() {
		if g.IsValidCoord(n) {
			neighbors = append(neighbors, n)
		}
	}
	return neighbors
}

func (g *HexGrid) GetPassableNeighbors(coord HexCoord) []HexCoord {
	var neighbors []HexCoord
	for _, n := range coord.Neighbors() {
		if g.IsValidCoord(n) && g.IsPassable(n) {
			neighbors = append(neighbors, n)
		}
	}
	return neighbors
}

func (g *HexGrid) GetCellsInRange(center HexCoord, maxRange int, minRange int) []HexCoord {
	var results []HexCoord
	for radius := minRange; radius <= maxRange; radius++ {
		ring := center.Ring(radius)
		for _, coord := range ring {
			if g.IsValidCoord(coord) {
				results = append(results, coord)
			}
		}
	}
	return results
}

func (g *HexGrid) Width() int {
	return g.width
}

func (g *HexGrid) Height() int {
	return g.height
}

func (g *HexGrid) AllCells() []*HexCell {
	g.mu.RLock()
	defer g.mu.RUnlock()
	cells := make([]*HexCell, 0, len(g.cells))
	for _, cell := range g.cells {
		cells = append(cells, cell)
	}
	return cells
}
