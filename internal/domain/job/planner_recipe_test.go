package job

import (
	"testing"

	"example.com/georaster/internal/domain/raster"
)

func validDataset() raster.Dataset {
	return raster.Dataset{ID: "ds-1", Name: "demo", ObjectKey: "demo.tif", Width: 64, Height: 64, TileWidth: 16, TileHeight: 16, Bands: []raster.Band{{Index: 1, DataType: "uint8"}}}
}

func TestPlanRecipeRejectsUnsupportedType(t *testing.T) {
	d := validDataset()
	_, err := PlanRecipe(d, Recipe{ID: "r1", Type: Type("warp")})
	if err == nil {
		t.Fatal("expected error for unsupported recipe type")
	}
}

func TestPlanRecipeRejectsMissingID(t *testing.T) {
	d := validDataset()
	_, err := PlanRecipe(d, Recipe{Type: Summary})
	if err == nil {
		t.Fatal("expected error for missing recipe id")
	}
}
