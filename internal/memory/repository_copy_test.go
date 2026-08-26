package memory

import (
	"context"
	"sync"
	"testing"

	"example.com/georaster/internal/domain/raster"
)

func ds() raster.Dataset {
	return raster.Dataset{ID: "ds-1", Name: "demo", ObjectKey: "demo.tif", Width: 64, Height: 64, TileWidth: 16, TileHeight: 16, Bands: []raster.Band{{Index: 1, DataType: "uint8"}}}
}

func TestGetReturnsIndependentBands(t *testing.T) {
	s := NewStore()
	ctx := context.Background()
	if err := s.Create(ctx, ds()); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Get(ctx, "ds-1")
	got.Bands[0].Index = 999
	got2, _ := s.Get(ctx, "ds-1")
	if got2.Bands[0].Index != 1 {
		t.Fatalf("expected index 1, got %d", got2.Bands[0].Index)
	}
}

func TestListReturnsIndependentBands(t *testing.T) {
	s := NewStore()
	ctx := context.Background()
	if err := s.Create(ctx, ds()); err != nil {
		t.Fatal(err)
	}
	items, _, _ := s.List(ctx, 10, "")
	items[0].Bands[0].Index = 999
	items2, _, _ := s.List(ctx, 10, "")
	if items2[0].Bands[0].Index != 1 {
		t.Fatalf("expected index 1, got %d", items2[0].Bands[0].Index)
	}
}

func TestCreateStoresIndependentBands(t *testing.T) {
	s := NewStore()
	ctx := context.Background()
	d := ds()
	if err := s.Create(ctx, d); err != nil {
		t.Fatal(err)
	}
	d.Bands[0].Index = 999
	got, _ := s.Get(ctx, "ds-1")
	if got.Bands[0].Index != 1 {
		t.Fatalf("expected index 1, got %d", got.Bands[0].Index)
	}
}

func TestConcurrentReadIsolation(t *testing.T) {
	s := NewStore()
	ctx := context.Background()
	if err := s.Create(ctx, ds()); err != nil {
		t.Fatal(err)
	}
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 200; i++ {
			got, _ := s.Get(ctx, "ds-1")
			got.Bands[0].Index = 999
		}
	}()
	go func() {
		defer wg.Done()
		<-start
		for i := 0; i < 200; i++ {
			got, _ := s.Get(ctx, "ds-1")
			if got.Bands[0].Index != 1 {
				t.Errorf("data race leaked index %d", got.Bands[0].Index)
				return
			}
		}
	}()
	close(start)
	wg.Wait()
}
