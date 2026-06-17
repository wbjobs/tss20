package pathfinding

import (
	"container/heap"

	"tss20/internal/hexgrid"
)

type jpsNode struct {
	Coord    hexgrid.HexCoord
	Cost     int
	Priority int
	Parent   *jpsNode
	Dir      int
}

type jpsPriorityQueue []*jpsNode

func (pq jpsPriorityQueue) Len() int { return len(pq) }

func (pq jpsPriorityQueue) Less(i, j int) bool {
	return pq[i].Priority < pq[j].Priority
}

func (pq jpsPriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
}

func (pq *jpsPriorityQueue) Push(x interface{}) {
	node := x.(*jpsNode)
	*pq = append(*pq, node)
}

func (pq *jpsPriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	node := old[n-1]
	*pq = old[0 : n-1]
	return node
}

var hexDirs = []hexgrid.HexCoord{
	{1, 0},
	{1, -1},
	{0, -1},
	{-1, 0},
	{-1, 1},
	{0, 1},
}

type hexJPS struct {
	grid    *hexgrid.HexGrid
	config  PathFinderConfig
	goal    hexgrid.HexCoord
	maxCost int
}

func (j *hexJPS) findPath(start, goal hexgrid.HexCoord, maxCost int) PathResult {
	j.goal = goal
	j.maxCost = maxCost

	if start.Equals(goal) {
		return PathResult{
			Path:      []hexgrid.HexCoord{start},
			TotalCost: 0,
			Success:   true,
		}
	}

	frontier := make(jpsPriorityQueue, 0)
	heap.Init(&frontier)

	startNode := &jpsNode{
		Coord:    start,
		Cost:     0,
		Priority: 0,
		Parent:   nil,
		Dir:      -1,
	}
	heap.Push(&frontier, startNode)

	cameFrom := make(map[int]*jpsNode)
	costSoFar := make(map[int]int)
	cameFrom[start.Hash()] = nil
	costSoFar[start.Hash()] = 0

	for frontier.Len() > 0 {
		current := heap.Pop(&frontier).(*jpsNode)

		if current.Coord.Equals(goal) {
			return j.reconstructJPSPath(cameFrom, start, goal)
		}

		successors := j.findSuccessors(current)
		for _, successor := range successors {
			nextCoord := successor.Coord
			newCost := current.Cost + successor.Cost

			if newCost > maxCost {
				continue
			}

			nextHash := nextCoord.Hash()
			if oldCost, ok := costSoFar[nextHash]; !ok || newCost < oldCost {
				costSoFar[nextHash] = newCost
				priority := float64(newCost) + j.config.HeuristicWeight*float64(j.heuristic(nextCoord, goal))

				node := &jpsNode{
					Coord:    nextCoord,
					Cost:     newCost,
					Priority: int(priority),
					Parent:   current,
					Dir:      successor.Dir,
				}
				heap.Push(&frontier, node)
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

func (j *hexJPS) findSuccessors(node *jpsNode) []*jpsNode {
	var successors []*jpsNode

	if node.Dir == -1 {
		for dir := 0; dir < 6; dir++ {
			if jumpNode, ok := j.jump(node.Coord, dir); ok {
				distance := node.Coord.Distance(jumpNode.Coord)
				cost := j.calculatePathCost(node.Coord, jumpNode.Coord, dir)
				successors = append(successors, &jpsNode{
					Coord: jumpNode.Coord,
					Cost:  cost,
					Dir:   dir,
				})
				_ = distance
			}
		}
	} else {
		dir := node.Dir
		if jumpNode, ok := j.jump(node.Coord, dir); ok {
			cost := j.calculatePathCost(node.Coord, jumpNode.Coord, dir)
			successors = append(successors, &jpsNode{
				Coord: jumpNode.Coord,
				Cost:  cost,
				Dir:   dir,
			})
		}

		for _, forcedDir := range j.getForcedDirections(node.Coord, dir) {
			if jumpNode, ok := j.jump(node.Coord, forcedDir); ok {
				cost := j.calculatePathCost(node.Coord, jumpNode.Coord, forcedDir)
				successors = append(successors, &jpsNode{
					Coord: jumpNode.Coord,
					Cost:  cost,
					Dir:   forcedDir,
				})
			}
		}
	}

	return successors
}

func (j *hexJPS) jump(coord hexgrid.HexCoord, dir int) (*jpsNode, bool) {
	next := coord.Add(hexDirs[dir])

	if !j.grid.IsValidCoord(next) || !j.grid.IsPassable(next) {
		return nil, false
	}

	if next.Equals(j.goal) {
		return &jpsNode{Coord: next}, true
	}

	if j.hasForcedNeighbors(next, dir) {
		return &jpsNode{Coord: next}, true
	}

	return j.jump(next, dir)
}

func (j *hexJPS) hasForcedNeighbors(coord hexgrid.HexCoord, dir int) bool {
	leftDir := (dir + 5) % 6
	rightDir := (dir + 1) % 6

	left := coord.Add(hexDirs[leftDir])
	right := coord.Add(hexDirs[rightDir])

	leftPassable := j.grid.IsValidCoord(left) && j.grid.IsPassable(left)
	rightPassable := j.grid.IsValidCoord(right) && j.grid.IsPassable(right)

	if !leftPassable || !rightPassable {
		return true
	}

	return false
}

func (j *hexJPS) getForcedDirections(coord hexgrid.HexCoord, dir int) []int {
	var forced []int

	diagLeft := (dir + 5) % 6
	diagRight := (dir + 1) % 6

	diagLeftNeighbor := coord.Add(hexDirs[diagLeft])
	if j.grid.IsValidCoord(diagLeftNeighbor) && j.grid.IsPassable(diagLeftNeighbor) {
		sideLeft := (dir + 4) % 6
		sideLeftNeighbor := coord.Add(hexDirs[sideLeft])
		if !j.grid.IsValidCoord(sideLeftNeighbor) || !j.grid.IsPassable(sideLeftNeighbor) {
			forced = append(forced, diagLeft)
		}
	}

	diagRightNeighbor := coord.Add(hexDirs[diagRight])
	if j.grid.IsValidCoord(diagRightNeighbor) && j.grid.IsPassable(diagRightNeighbor) {
		sideRight := (dir + 2) % 6
		sideRightNeighbor := coord.Add(hexDirs[sideRight])
		if !j.grid.IsValidCoord(sideRightNeighbor) || !j.grid.IsPassable(sideRightNeighbor) {
			forced = append(forced, diagRight)
		}
	}

	return forced
}

func (j *hexJPS) calculatePathCost(start, end hexgrid.HexCoord, dir int) int {
	totalCost := 0
	current := start

	for !current.Equals(end) {
		current = current.Add(hexDirs[dir])
		totalCost += j.grid.GetMoveCost(current)
	}

	return totalCost
}

func (j *hexJPS) reconstructJPSPath(cameFrom map[int]*jpsNode, start, goal hexgrid.HexCoord) PathResult {
	path := []hexgrid.HexCoord{}
	current := cameFrom[goal.Hash()]

	var fullPath []hexgrid.HexCoord
	fullPath = append(fullPath, goal)

	prevCoord := goal
	for current != nil {
		dir := -1
		for d := 0; d < 6; d++ {
			step := hexDirs[d]
			test := current.Coord.Add(step)
			if test.Equals(prevCoord) || isOnLine(current.Coord, prevCoord, d) {
				dir = d
				break
			}
		}

		if dir >= 0 {
			walk := prevCoord
			for !walk.Equals(current.Coord) {
				walk = walk.Add(hexDirs[(dir+3)%6])
				if !walk.Equals(current.Coord) {
					fullPath = append([]hexgrid.HexCoord{walk}, fullPath...)
				}
			}
		}

		fullPath = append([]hexgrid.HexCoord{current.Coord}, fullPath...)
		prevCoord = current.Coord
		current = current.Parent
	}

	totalCost := 0
	for i, c := range fullPath {
		if i > 0 {
			totalCost += j.grid.GetMoveCost(c)
		}
	}

	_ = path
	return PathResult{
		Path:      fullPath,
		TotalCost: totalCost,
		Success:   true,
	}
}

func isOnLine(a, b hexgrid.HexCoord, dir int) bool {
	diff := b.Sub(a)
	dirVec := hexDirs[dir]

	if diff.Q == 0 && diff.R == 0 {
		return true
	}

	if dirVec.Q != 0 && diff.Q != 0 {
		ratioQ := float64(diff.Q) / float64(dirVec.Q)
		if ratioQ > 0 {
			if dirVec.R*int(ratioQ) == diff.R {
				return true
			}
		}
	}

	return false
}

func (j *hexJPS) heuristic(a, b hexgrid.HexCoord) int {
	return j.grid.GetDistance(a, b)
}

func (pf *OptimizedPathFinder) jpsFindPath(start, goal hexgrid.HexCoord, maxMoveCost int) PathResult {
	jps := &hexJPS{
		grid:    pf.grid,
		config:  pf.config,
		maxCost: maxMoveCost,
	}
	return jps.findPath(start, goal, maxMoveCost)
}
