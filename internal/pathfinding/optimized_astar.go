package pathfinding

import (
	"container/heap"
	"sync"

	"tss20/internal/hexgrid"
)

type PathFinderConfig struct {
	HeuristicWeight float64
	UseJPS          bool
	CacheEnabled    bool
	CacheSize       int
}

var DefaultConfig = PathFinderConfig{
	HeuristicWeight: 1.3,
	UseJPS:          false,
	CacheEnabled:    true,
	CacheSize:       1000,
}

type pathCacheEntry struct {
	start  hexgrid.HexCoord
	goal   hexgrid.HexCoord
	result PathResult
}

type PathCache struct {
	mu      sync.RWMutex
	entries []pathCacheEntry
	maxSize int
}

func NewPathCache(maxSize int) *PathCache {
	return &PathCache{
		entries: make([]pathCacheEntry, 0, maxSize),
		maxSize: maxSize,
	}
}

func (c *PathCache) Get(start, goal hexgrid.HexCoord) (PathResult, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	key := start.Hash()*100000 + goal.Hash()
	for _, entry := range c.entries {
		if entry.start.Hash()*100000+entry.goal.Hash() == key {
			return entry.result, true
		}
	}
	return PathResult{}, false
}

func (c *PathCache) Put(start, goal hexgrid.HexCoord, result PathResult) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.entries) >= c.maxSize {
		c.entries = c.entries[1:]
	}
	c.entries = append(c.entries, pathCacheEntry{
		start:  start,
		goal:   goal,
		result: result,
	})
}

func (c *PathCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries = c.entries[:0]
}

type OptimizedPathFinder struct {
	grid   *hexgrid.HexGrid
	config PathFinderConfig
	cache  *PathCache
}

func NewOptimizedPathFinder(grid *hexgrid.HexGrid, config PathFinderConfig) *OptimizedPathFinder {
	pf := &OptimizedPathFinder{
		grid:   grid,
		config: config,
	}
	if config.CacheEnabled {
		pf.cache = NewPathCache(config.CacheSize)
	}
	return pf
}

func (pf *OptimizedPathFinder) FindPath(start, goal hexgrid.HexCoord, maxMoveCost int) PathResult {
	if start.Equals(goal) {
		return PathResult{
			Path:      []hexgrid.HexCoord{start},
			TotalCost: 0,
			Success:   true,
		}
	}

	if pf.config.CacheEnabled && pf.cache != nil {
		if result, ok := pf.cache.Get(start, goal); ok {
			if result.TotalCost <= maxMoveCost {
				return result
			}
		}
	}

	var result PathResult
	if pf.config.UseJPS {
		result = pf.jpsFindPath(start, goal, maxMoveCost)
	} else {
		result = pf.weightedAStar(start, goal, maxMoveCost)
	}

	if pf.config.CacheEnabled && pf.cache != nil && result.Success {
		pf.cache.Put(start, goal, result)
	}

	return result
}

func (pf *OptimizedPathFinder) weightedAStar(start, goal hexgrid.HexCoord, maxMoveCost int) PathResult {
	frontier := make(PriorityQueue, 0)
	heap.Init(&frontier)
	heap.Push(&frontier, &Node{Coord: start, Cost: 0, Priority: 0})

	cameFrom := make(map[int]*Node)
	costSoFar := make(map[int]int)
	cameFrom[start.Hash()] = nil
	costSoFar[start.Hash()] = 0

	for frontier.Len() > 0 {
		current := heap.Pop(&frontier).(*Node)

		if current.Coord.Equals(goal) {
			return pf.reconstructPath(cameFrom, start, goal)
		}

		neighbors := pf.grid.GetPassableNeighbors(current.Coord)
		for _, next := range neighbors {
			moveCost := pf.grid.GetMoveCost(next)
			newCost := costSoFar[current.Coord.Hash()] + moveCost

			if newCost > maxMoveCost {
				continue
			}

			nextHash := next.Hash()
			if oldCost, ok := costSoFar[nextHash]; !ok || newCost < oldCost {
				costSoFar[nextHash] = newCost
				priority := float64(newCost) + pf.config.HeuristicWeight*float64(pf.heuristic(next, goal))
				heap.Push(&frontier, &Node{
					Coord:    next,
					Cost:     newCost,
					Priority: int(priority),
					Parent:   current,
				})
				cameFrom[nextHash] = current
			}
		}
	}

	return PathResult{
		Path:      nil,
		TotalCost: 0,
		Success:   false,
	}
}

func (pf *OptimizedPathFinder) heuristic(a, b hexgrid.HexCoord) int {
	return pf.grid.GetDistance(a, b)
}

func (pf *OptimizedPathFinder) reconstructPath(cameFrom map[int]*Node, start, goal hexgrid.HexCoord) PathResult {
	path := []hexgrid.HexCoord{}
	current := cameFrom[goal.Hash()]
	totalCost := 0

	for current != nil {
		path = append([]hexgrid.HexCoord{current.Coord}, path...)
		totalCost += pf.grid.GetMoveCost(current.Coord)
		current = current.Parent
	}

	path = append(path, goal)
	totalCost += pf.grid.GetMoveCost(goal)

	return PathResult{
		Path:      path,
		TotalCost: totalCost,
		Success:   true,
	}
}

func (pf *OptimizedPathFinder) FindReachableCells(start hexgrid.HexCoord, maxMoveCost int) map[hexgrid.HexCoord]int {
	reachable := make(map[hexgrid.HexCoord]int)
	reachable[start] = 0

	frontier := make(PriorityQueue, 0)
	heap.Init(&frontier)
	heap.Push(&frontier, &Node{Coord: start, Cost: 0, Priority: 0})

	costSoFar := make(map[int]int)
	costSoFar[start.Hash()] = 0

	for frontier.Len() > 0 {
		current := heap.Pop(&frontier).(*Node)

		neighbors := pf.grid.GetPassableNeighbors(current.Coord)
		for _, next := range neighbors {
			moveCost := pf.grid.GetMoveCost(next)
			newCost := costSoFar[current.Coord.Hash()] + moveCost

			if newCost > maxMoveCost {
				continue
			}

			nextHash := next.Hash()
			if oldCost, ok := costSoFar[nextHash]; !ok || newCost < oldCost {
				costSoFar[nextHash] = newCost
				reachable[next] = newCost
				priority := float64(newCost) * pf.config.HeuristicWeight
				heap.Push(&frontier, &Node{
					Coord:    next,
					Cost:     newCost,
					Priority: int(priority),
				})
			}
		}
	}

	return reachable
}

func (pf *OptimizedPathFinder) ClearCache() {
	if pf.cache != nil {
		pf.cache.Clear()
	}
}
