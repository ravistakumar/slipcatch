// Package shapes has small geometry helpers. It imports nothing, so it builds offline at once.
package shapes

type Point struct {
	X, Y int
}

type Rect struct {
	Min, Max Point
}

func (r Rect) Area() int {
	return (r.Max.X - r.Min.X) * (r.Max.Y - r.Min.Y)
}

func Corners(r Rect) []Point {
	return []Point{{r.Min.X, r.Min.Y}, {r.Max.X, r.Min.Y}, {r.Max.X, r.Max.Y}, {r.Min.X, r.Max.Y}}
}

var names = map[string]Rect{
	"unit":  {Max: Point{1, 1}},
	"wide":  {Max: Point{4, 1}},
	"house": {Min: Point{-2, 0}, Max: Point{2, 3}},
}

func Named(name string) (Rect, bool) {
	r, ok := names[name]
	return r, ok
}
