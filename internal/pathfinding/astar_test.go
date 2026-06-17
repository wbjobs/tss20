package pathfinding

import (
	"testing"

	"tss20/internal/hexgrid"
)

func TestAStarBasic(t *testing.T) {
	grid := hexgrid.NewHexGrid(5, 5)
	pf := NewPathFinder(grid)

	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 3, R: 3}

	result := pf.FindPath(start, goal, 10)
	if !result.Success {
		t.Fatal("Expected path to be found")
	}

	if len(result.Path) < 2 {
		t.Fatalf("Expected path length >= 2, got %d", len(result.Path))
	}

	if result.Path[0] != start {
		t.Errorf("Expected first node to be start, got %v", result.Path[0])
	}

	if result.Path[len(result.Path)-1] != goal {
		t.Errorf("Expected last node to be goal, got %v", result.Path[len(result.Path)-1])
	}
}

func TestAStarNoPath(t *testing.T) {
	grid := hexgrid.NewHexGrid(5, 5)
	pf := NewPathFinder(grid)

	grid.SetTerrain(hexgrid.HexCoord{Q: 1, R: 0}, hexgrid.TerrainWater)
	grid.SetTerrain(hexgrid.HexCoord{Q: 0, R: 1}, hexgrid.TerrainWater)
	grid.SetTerrain(hexgrid.HexCoord{Q: 1, R: 1}, hexgrid.TerrainWater)

	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 3, R: 3}

	result := pf.FindPath(start, goal, 10)
	if result.Success {
		t.Fatal("Expected no path to be found")
	}
}

func TestFindReachableCells(t *testing.T) {
	grid := hexgrid.NewHexGrid(5, 5)
	pf := NewPathFinder(grid)

	start := hexgrid.HexCoord{Q: 2, R: 2}
	reachable := pf.FindReachableCells(start, 3)

	if len(reachable) < 7 {
		t.Errorf("Expected at least 7 reachable cells, got %d", len(reachable))
	}

	if cost, ok := reachable[start]; !ok || cost != 0 {
		t.Errorf("Expected start cell to be reachable with cost 0, got %v", cost)
	}
}

func TestAStarWithTerrainCost(t *testing.T) {
	grid := hexgrid.NewHexGrid(5, 5)
	pf := NewPathFinder(grid)

	grid.SetTerrain(hexgrid.HexCoord{Q: 1, R: 1}, hexgrid.TerrainForest)
	grid.SetTerrain(hexgrid.HexCoord{Q: 2, R: 1}, hexgrid.TerrainForest)

	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 3, R: 1}

	result := pf.FindPath(start, goal, 10)
	if !result.Success {
		t.Fatal("Expected path to be found")
	}

	t.Logf("Path: %v, Cost: %d", result.Path, result.TotalCost)
}
