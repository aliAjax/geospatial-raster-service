package geometry

import (
	"encoding/json"
	"fmt"
	"math"
)

type Point struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}
type Ring []Point
type Polygon struct {
	Rings []Ring `json:"coordinates"`
}
type Geometry struct {
	Type        string          `json:"type"`
	Coordinates json.RawMessage `json:"coordinates"`
}
type Validation struct {
	Valid       bool     `json:"valid"`
	Errors      []string `json:"errors,omitempty"`
	VertexCount int      `json:"vertexCount"`
}

func ParseGeoJSON(raw []byte, maxVertices int) (Polygon, Validation, error) {
	var g Geometry
	if err := json.Unmarshal(raw, &g); err != nil {
		return Polygon{}, Validation{}, err
	}
	if g.Type != "Polygon" {
		return Polygon{}, Validation{Errors: []string{"only Polygon supported"}}, nil
	}
	var coords [][][]float64
	if err := json.Unmarshal(g.Coordinates, &coords); err != nil {
		return Polygon{}, Validation{}, err
	}
	if len(coords) == 0 {
		return Polygon{}, Validation{Errors: []string{"empty polygon"}}, nil
	}
	p := Polygon{}
	count := 0
	for _, r := range coords {
		ring := Ring{}
		for _, v := range r {
			if len(v) < 2 {
				return p, Validation{Errors: []string{"coordinate requires x,y"}}, nil
			}
			if math.IsNaN(v[0]) || math.IsNaN(v[1]) || math.IsInf(v[0], 0) || math.IsInf(v[1], 0) {
				return p, Validation{Errors: []string{"non-finite coordinate"}}, nil
			}
			ring = append(ring, Point{v[0], v[1]})
			count++
			if count > maxVertices {
				return p, Validation{Errors: []string{"vertex limit exceeded"}, VertexCount: count}, nil
			}
		}
		p.Rings = append(p.Rings, ring)
	}
	v := Validate(p)
	v.VertexCount = count
	return p, v, nil
}
func Validate(p Polygon) Validation {
	v := Validation{Valid: true}
	if len(p.Rings) == 0 {
		v.Valid = false
		v.Errors = append(v.Errors, "polygon has no rings")
		return v
	}
	for i, r := range p.Rings {
		if len(r) < 4 {
			v.Valid = false
			v.Errors = append(v.Errors, fmt.Sprintf("ring %d has fewer than four vertices", i))
			continue
		}
		if r[0] != r[len(r)-1] {
			v.Valid = false
			v.Errors = append(v.Errors, fmt.Sprintf("ring %d is not closed", i))
		}
		if math.Abs(area(r)) < 1e-14 {
			v.Valid = false
			v.Errors = append(v.Errors, fmt.Sprintf("ring %d has zero area", i))
		}
	}
	return v
}
func area(r Ring) float64 {
	a := 0.0
	for i := 0; i < len(r)-1; i++ {
		a += r[i].X*r[i+1].Y - r[i+1].X*r[i].Y
	}
	return a / 2
}
func Contains(p Polygon, q Point) bool {
	inside := false
	if len(p.Rings) == 0 {
		return false
	}
	r := p.Rings[0]
	for i := 0; i < len(r); i++ {
		j := (i + len(r) - 1) % len(r)
		if (r[i].Y > q.Y) != (r[j].Y > q.Y) && q.X < (r[j].X-r[i].X)*(q.Y-r[i].Y)/(r[j].Y-r[i].Y)+r[i].X {
			inside = !inside
		}
	}
	return inside
}
