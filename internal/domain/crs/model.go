package crs

import (
	"fmt"
	"math"
)

type Definition struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	AxisOrder   string `json:"axisOrder"`
	Units       string `json:"units"`
	Description string `json:"description"`
}

var Registry = map[string]Definition{"EPSG:4326": {Code: "EPSG:4326", Name: "WGS 84", AxisOrder: "lon,lat", Units: "degree"}, "EPSG:3857": {Code: "EPSG:3857", Name: "WGS 84 / Web Mercator", AxisOrder: "x,y", Units: "metre"}}

func UTM(code int) Definition {
	return Definition{Code: fmt.Sprintf("EPSG:%d", code), Name: "WGS 84 / UTM", AxisOrder: "easting,northing", Units: "metre"}
}
func Validate(c string) error {
	if _, ok := Registry[c]; ok {
		return nil
	}
	var n int
	if _, err := fmt.Sscanf(c, "EPSG:%d", &n); err == nil && n >= 32601 && n <= 32660 {
		return nil
	}
	return fmt.Errorf("unsupported CRS %s", c)
}
func ClampLatitude(lat float64) float64 { return math.Max(-89.999999, math.Min(89.999999, lat)) }

// ClampLatitudeUTM bounds latitude to the valid UTM range. UTM is defined for
// latitudes roughly -80..84 on N/S datums; beyond that the projection is
// undefined and would produce nonsensical eastings/northings.
func ClampLatitudeUTM(lat float64) float64 {
	return math.Max(-80.0, math.Min(84.0, lat))
}
