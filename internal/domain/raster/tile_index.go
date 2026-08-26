package raster

import (
	"fmt"
	"sort"
	"sync"
)

type TileKey struct {
	Dataset DatasetID
	Z, X, Y uint32
}

func (k TileKey) String() string { return fmt.Sprintf("%s/%d/%d/%d", k.Dataset, k.Z, k.X, k.Y) }

type TileIndex struct {
	mu    sync.RWMutex
	items map[TileKey]Tile
}

func NewTileIndex() *TileIndex { return &TileIndex{items: map[TileKey]Tile{}} }
func (i *TileIndex) Put(k TileKey, t Tile) error {
	if k.Dataset == "" {
		return fmt.Errorf("dataset required")
	}
	if k.Z > 30 {
		return fmt.Errorf("zoom out of range")
	}
	i.mu.Lock()
	i.items[k] = t
	i.mu.Unlock()
	return nil
}
func (i *TileIndex) Get(k TileKey) (Tile, bool) {
	i.mu.RLock()
	defer i.mu.RUnlock()
	t, ok := i.items[k]
	return t, ok
}
func (i *TileIndex) Delete(k TileKey) { i.mu.Lock(); delete(i.items, k); i.mu.Unlock() }
func (i *TileIndex) List(d DatasetID, z uint32) []Tile {
	i.mu.RLock()
	defer i.mu.RUnlock()
	out := []Tile{}
	for k, t := range i.items {
		if k.Dataset == d && k.Z == z {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(a, b int) bool { return out[a].Digest < out[b].Digest })
	return out
}
func TileCount(z uint32) uint64 {
	if z > 30 {
		return 0
	}
	return 1 << uint(2*z)
}
