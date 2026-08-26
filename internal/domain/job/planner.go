package job

import (
	"example.com/georaster/internal/domain/raster"
	"fmt"
	"hash/fnv"
	"sort"
)

type Plan struct {
	Job            Job      `json:"job"`
	Chunks         []Chunk  `json:"chunks"`
	EstimatedBytes uint64   `json:"estimatedBytes"`
	Warnings       []string `json:"warnings,omitempty"`
}
type Chunk struct {
	Index  int           `json:"index"`
	Window raster.Window `json:"window"`
	Order  int           `json:"order"`
}

func PlanRecipe(d raster.Dataset, r Recipe) (Plan, error) {
	if err := d.Validate(); err != nil {
		return Plan{}, err
	}
	if err := r.Validate(); err != nil {
		return Plan{}, err
	}
	if r.MaxMemoryBytes == 0 {
		r.MaxMemoryBytes = 256 << 20
	}
	bytes := d.Width * d.Height * uint64(len(d.Bands)) * 2
	chunkPixels := r.MaxMemoryBytes / 2
	if chunkPixels < 1<<16 {
		chunkPixels = 1 << 16
	}
	cols := int((d.Width + uint64(chunkPixels) - 1) / uint64(chunkPixels))
	if cols < 1 {
		cols = 1
	}
	rows := int((d.Height + uint64(chunkPixels) - 1) / uint64(chunkPixels))
	if rows < 1 {
		rows = 1
	}
	chunks := []Chunk{}
	idx := 0
	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			minx := uint64(x) * d.Width / uint64(cols)
			maxx := uint64(x+1) * d.Width / uint64(cols)
			miny := uint64(y) * d.Height / uint64(rows)
			maxy := uint64(y+1) * d.Height / uint64(rows)
			chunks = append(chunks, Chunk{Index: idx, Window: raster.Window{MinX: minx, MinY: miny, MaxX: maxx, MaxY: maxy}, Order: idx})
			idx++
		}
	}
	sort.Slice(chunks, func(i, j int) bool { return chunks[i].Order < chunks[j].Order })
	return Plan{Chunks: chunks, EstimatedBytes: bytes, Warnings: []string{fmt.Sprintf("planned %d bounded chunks", len(chunks))}}, nil
}
func DeterministicID(d raster.DatasetID, r Recipe) string {
	h := fnv.New64a()
	_, _ = h.Write([]byte(d))
	_, _ = h.Write([]byte(r.ID))
	return fmt.Sprintf("job-%x", h.Sum64())
}
