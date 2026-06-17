package pathfinding

import (
	"testing"

	"tss20/internal/hexgrid"
)

func setupTestGrid(width, height int, obstacles int) *hexgrid.HexGrid {
	grid := hexgrid.NewHexGrid(width, height)

	for i := 0; i < obstacles; i++ {
		q := (i * 7) % width
		r := (i * 11) % height
		if q > 0 && r > 0 && q < width-1 && r < height-1 {
			grid.SetTerrain(hexgrid.HexCoord{Q: q, R: r}, hexgrid.TerrainWater)
		}
	}

	for i := 0; i < obstacles/2; i++ {
		q := (i*13 + 3) % width
		r := (i*17 + 5) % height
		if q > 0 && r > 0 && q < width-1 && r < height-1 {
			terrain := hexgrid.TerrainType(i % 4)
			if terrain != hexgrid.TerrainWater {
				grid.SetTerrain(hexgrid.HexCoord{Q: q, R: r}, terrain)
			}
		}
	}

	return grid
}

func BenchmarkAStarBasic(b *testing.B) {
	grid := setupTestGrid(20, 20, 30)
	pf := NewPathFinder(grid)

	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 19, R: 19}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pf.FindPath(start, goal, 50)
	}
}

func BenchmarkWeightedAStar(b *testing.B) {
	grid := setupTestGrid(20, 20, 30)
	config := PathFinderConfig{
		HeuristicWeight: 1.5,
		UseJPS:          false,
		CacheEnabled:    false,
	}
	pf := NewOptimizedPathFinder(grid, config)

	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 19, R: 19}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pf.FindPath(start, goal, 50)
	}
}

func BenchmarkAStarWithCache(b *testing.B) {
	grid := setupTestGrid(20, 20, 30)
	config := PathFinderConfig{
		HeuristicWeight: 1.0,
		UseJPS:          false,
		CacheEnabled:    true,
		CacheSize:       1000,
	}
	pf := NewOptimizedPathFinder(grid, config)

	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 19, R: 19}

	pf.FindPath(start, goal, 50)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pf.FindPath(start, goal, 50)
	}
}

func BenchmarkJPSHex(b *testing.B) {
	grid := setupTestGrid(20, 20, 30)
	config := PathFinderConfig{
		HeuristicWeight: 1.0,
		UseJPS:          true,
		CacheEnabled:    false,
	}
	pf := NewOptimizedPathFinder(grid, config)

	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 19, R: 19}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pf.FindPath(start, goal, 50)
	}
}

func BenchmarkAllAlgorithms(b *testing.B) {
	tests := []struct {
		name   string
		config PathFinderConfig
	}{
		{
			name: "BasicAStar",
			config: PathFinderConfig{
				HeuristicWeight: 1.0,
				UseJPS:          false,
				CacheEnabled:    false,
			},
		},
		{
			name: "WeightedAStar_1.2",
			config: PathFinderConfig{
				HeuristicWeight: 1.2,
				UseJPS:          false,
				CacheEnabled:    false,
			},
		},
		{
			name: "WeightedAStar_1.5",
			config: PathFinderConfig{
				HeuristicWeight: 1.5,
				UseJPS:          false,
				CacheEnabled:    false,
			},
		},
		{
			name: "WeightedAStar_2.0",
			config: PathFinderConfig{
				HeuristicWeight: 2.0,
				UseJPS:          false,
				CacheEnabled:    false,
			},
		},
	}

	grid := setupTestGrid(15, 15, 20)
	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 14, R: 14}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			pf := NewOptimizedPathFinder(grid, tt.config)
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				pf.FindPath(start, goal, 40)
			}
		})
	}
}

func TestPathCorrectness(t *testing.T) {
	grid := setupTestGrid(10, 10, 10)

	configs := []struct {
		name   string
		config PathFinderConfig
	}{
		{
			name: "Basic",
			config: PathFinderConfig{
				HeuristicWeight: 1.0,
				UseJPS:          false,
				CacheEnabled:    false,
			},
		},
		{
			name: "Weighted",
			config: PathFinderConfig{
				HeuristicWeight: 1.3,
				UseJPS:          false,
				CacheEnabled:    false,
			},
		},
	}

	start := hexgrid.HexCoord{Q: 0, R: 0}
	goal := hexgrid.HexCoord{Q: 9, R: 9}

	for _, tt := range configs {
		t.Run(tt.name, func(t *testing.T) {
			pf := NewOptimizedPathFinder(grid, tt.config)
			result := pf.FindPath(start, goal, 30)

			if !result.Success {
				t.Fatalf("Expected path to be found")
			}

			if result.Path[0] != start {
				t.Errorf("Expected first node to be start")
			}
			if result.Path[len(result.Path)-1] != goal {
				t.Errorf("Expected last node to be goal")
			}

			for i := 1; i < len(result.Path); i++ {
				dist := result.Path[i].Distance(result.Path[i-1])
				if dist != 1 {
					t.Errorf("Expected adjacent hexes, got distance %d at step %d", dist, i)
				}
			}

			if result.TotalCost <= 0 {
				t.Errorf("Expected positive cost")
			}

			t.Logf("Path length: %d, cost: %d", len(result.Path), result.TotalCost)
		})
	}
}

func BenchmarkReachableCells(b *testing.B) {
	grid := setupTestGrid(15, 15, 20)

	config := PathFinderConfig{
		HeuristicWeight: 1.2,
		UseJPS:          false,
		CacheEnabled:    false,
	}
	pf := NewOptimizedPathFinder(grid, config)

	start := hexgrid.HexCoord{Q: 7, R: 7}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		pf.FindReachableCells(start, 5)
	}
}
