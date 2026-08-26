package geometry

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseWKT(input string, maxVertices int) (Polygon, Validation, error) {
	s := strings.TrimSpace(input)
	upper := strings.ToUpper(s)
	if !strings.HasPrefix(upper, "POLYGON") {
		return Polygon{}, Validation{Errors: []string{"WKT type must be POLYGON"}}, nil
	}
	start := strings.Index(s, "(")
	end := strings.LastIndex(s, ")")
	if start < 0 || end <= start {
		return Polygon{}, Validation{}, fmt.Errorf("malformed WKT")
	}
	body := s[start+1 : end]
	ringsRaw := strings.Split(body, "),(")
	p := Polygon{}
	count := 0
	for _, rr := range ringsRaw {
		rr = strings.Trim(rr, " ()")
		parts := strings.Split(rr, ",")
		ring := Ring{}
		for _, part := range parts {
			xy := strings.Fields(strings.TrimSpace(part))
			if len(xy) != 2 {
				return p, Validation{}, fmt.Errorf("invalid coordinate")
			}
			x, e1 := strconv.ParseFloat(xy[0], 64)
			y, e2 := strconv.ParseFloat(xy[1], 64)
			if e1 != nil || e2 != nil {
				return p, Validation{}, fmt.Errorf("invalid coordinate number")
			}
			ring = append(ring, Point{X: x, Y: y})
			count++
			if count > maxVertices {
				return p, Validation{Errors: []string{"vertex limit exceeded"}}, nil
			}
		}
		p.Rings = append(p.Rings, ring)
	}
	v := Validate(p)
	v.VertexCount = count
	return p, v, nil
}
