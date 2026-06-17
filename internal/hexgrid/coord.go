package hexgrid

import "math"

type HexCoord struct {
	Q int
	R int
}

func (h HexCoord) S() int {
	return -h.Q - h.R
}

func (h HexCoord) Add(other HexCoord) HexCoord {
	return HexCoord{Q: h.Q + other.Q, R: h.R + other.R}
}

func (h HexCoord) Sub(other HexCoord) HexCoord {
	return HexCoord{Q: h.Q - other.Q, R: h.R - other.R}
}

func (h HexCoord) Mul(k int) HexCoord {
	return HexCoord{Q: h.Q * k, R: h.R * k}
}

func (h HexCoord) Length() int {
	return (int(math.Abs(float64(h.Q))) + int(math.Abs(float64(h.R))) + int(math.Abs(float64(h.S())))) / 2
}

func (h HexCoord) Distance(other HexCoord) int {
	return h.Sub(other).Length()
}

var hexDirections = []HexCoord{
	{1, 0}, {1, -1}, {0, -1},
	{-1, 0}, {-1, 1}, {0, 1},
}

func (h HexCoord) Neighbor(direction int) HexCoord {
	return h.Add(hexDirections[direction%6])
}

func (h HexCoord) Neighbors() []HexCoord {
	neighbors := make([]HexCoord, 6)
	for i := 0; i < 6; i++ {
		neighbors[i] = h.Neighbor(i)
	}
	return neighbors
}

func (h HexCoord) Ring(radius int) []HexCoord {
	if radius == 0 {
		return []HexCoord{h}
	}
	var results []HexCoord
	hex := h.Add(HexCoord{-radius, radius}.Mul(1))
	for i := 0; i < 6; i++ {
		for j := 0; j < radius; j++ {
			results = append(results, hex)
			hex = hex.Neighbor(i)
		}
	}
	return results
}

func (h HexCoord) Spiral(maxRadius int) []HexCoord {
	var results []HexCoord
	results = append(results, h)
	for radius := 1; radius <= maxRadius; radius++ {
		results = append(results, h.Ring(radius)...)
	}
	return results
}

func (h HexCoord) Line(to HexCoord) []HexCoord {
	distance := h.Distance(to)
	if distance == 0 {
		return []HexCoord{h}
	}
	var results []HexCoord
	for i := 0; i <= distance; i++ {
		t := float64(i) / float64(distance)
		results = append(results, hexLerp(h, to, t))
	}
	return results
}

func hexLerp(a, b HexCoord, t float64) HexCoord {
	return HexCoord{
		Q: int(round(float64(a.Q) + (float64(b.Q)-float64(a.Q))*t)),
		R: int(round(float64(a.R) + (float64(b.R)-float64(a.R))*t)),
	}
}

func round(x float64) float64 {
	return math.Floor(x + 0.5)
}

func (h HexCoord) ToPixel(size float64) (float64, float64) {
	x := size * (math.Sqrt(3)*float64(h.Q) + math.Sqrt(3)/2*float64(h.R))
	y := size * (3.0 / 2 * float64(h.R))
	return x, y
}

func (h HexCoord) Equals(other HexCoord) bool {
	return h.Q == other.Q && h.R == other.R
}

func (h HexCoord) Hash() int {
	return h.Q*100000 + h.R
}
