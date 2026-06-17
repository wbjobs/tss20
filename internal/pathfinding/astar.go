package pathfinding

import (
	"container/heap"
	"tss20/internal/hexgrid"
)

type Node struct {
	Coord    hexgrid.HexCoord
	Cost     int
	Priority int
	Parent   *Node
}

type PriorityQueue []*Node

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].Priority < pq[j].Priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *PriorityQueue) Push(x interface{}) {
	node := x.(*Node)
	*pq = append(*pq, node)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	node := old[n-1]
	*pq = old[0 : n-1]
	return node
}

type PathResult struct {
	Path     []hexgrid.HexCoord
	TotalCost int
	Success  bool
}

type PathFinder struct {
	grid *hexgrid.HexGrid
}

func NewPathFinder(grid *hexgrid.HexGrid) *PathFinder {
	return &PathFinder{grid: grid}
}

func (pf *PathFinder) FindPath(start, goal hexgrid.HexCoord, maxMoveCost int) PathResult {
	if start.Equals(goal) {
		return PathResult{
			Path:      []hexgrid.HexCoord{start},
			TotalCost: 0,
			Success:   true,
		}
	}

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
				priority := newCost + pf.heuristic(next, goal)
				heap.Push(&frontier, &Node{
					Coord:    next,
					Cost:     newCost,
					Priority: priority,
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

func (pf *PathFinder) FindReachableCells(start hexgrid.HexCoord, maxMoveCost int) map[hexgrid.HexCoord]int {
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
				priority := newCost
				heap.Push(&frontier, &Node{
					Coord:    next,
					Cost:     newCost,
					Priority: priority,
				})
			}
		}
	}

	return reachable
}

func (pf *PathFinder) heuristic(a, b hexgrid.HexCoord) int {
	return pf.grid.GetDistance(a, b)
}

func (pf *PathFinder) reconstructPath(cameFrom map[int]*Node, start, goal hexgrid.HexCoord) PathResult {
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
