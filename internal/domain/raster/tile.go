package raster

import (
	"context"
	"fmt"
)

type TileReader interface {
	ReadTile(context.Context, DatasetID, uint32, uint32, uint32) ([]byte, error)
}
type TileWriter interface {
	WriteTile(context.Context, DatasetID, Tile, []byte) error
}

func ValidateWindow(w Window, d Dataset) error {
	if w.MinX >= w.MaxX || w.MinY >= w.MaxY || w.MaxX > d.Width || w.MaxY > d.Height {
		return fmt.Errorf("invalid window")
	}
	return nil
}
func TileBounds(z, x, y uint32) (Window, error) {
	if z > 30 {
		return Window{}, fmt.Errorf("zoom exceeds limit")
	}
	n := uint64(1) << z
	if uint64(x) >= n || uint64(y) >= n {
		return Window{}, fmt.Errorf("tile coordinate out of range")
	}
	size := uint64(1) << uint(30-z)
	return Window{MinX: uint64(x) * size, MinY: uint64(y) * size, MaxX: uint64(x+1) * size, MaxY: uint64(y+1) * size}, nil
}
