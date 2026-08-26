package job

import (
	"example.com/georaster/internal/domain/raster"
	"fmt"
	"time"
)

type Status string

const (
	Planned   Status = "planned"
	Running   Status = "running"
	Succeeded Status = "succeeded"
	Failed    Status = "failed"
	Cancelled Status = "cancelled"
)

type Type string

const (
	Reproject Type = "reproject"
	Crop      Type = "crop"
	Mosaic    Type = "mosaic"
	Pyramid   Type = "pyramid"
	Summary   Type = "summary"
)

type Job struct {
	ID        raster.JobID     `json:"id"`
	DatasetID raster.DatasetID `json:"datasetId"`
	Type      Type             `json:"type"`
	SrcCRS    string           `json:"srcCrs,omitempty"`
	DstCRS    string           `json:"dstCrs,omitempty"`
	Status    Status           `json:"status"`
	Progress  float64          `json:"progress"`
	Attempt   int              `json:"attempt"`
	Error     string           `json:"error,omitempty"`
	CreatedAt time.Time        `json:"createdAt"`
	UpdatedAt time.Time        `json:"updatedAt"`
	Version   int64            `json:"version"`
}

func (j Job) Validate() error {
	if j.ID == "" || j.DatasetID == "" {
		return fmt.Errorf("job identity required")
	}
	if j.Type == "" {
		return fmt.Errorf("job type required")
	}
	return nil
}
var allowedTransitions = map[Status]map[Status]struct{}{
	Planned:  {Running: {}, Cancelled: {}},
	Running:  {Succeeded: {}, Failed: {}, Cancelled: {}},
	Succeeded: {},
	Failed:   {},
	Cancelled: {},
}

func (j *Job) Transition(s Status) error {
	if _, ok := allowedTransitions[j.Status][s]; !ok {
		return fmt.Errorf("invalid transition %s -> %s", j.Status, s)
	}
	j.Status = s
	j.UpdatedAt = time.Now().UTC()
	return nil
}

type Recipe struct {
	ID             string  `json:"id"`
	Type           Type    `json:"type"`
	SourceCRS      string  `json:"sourceCrs,omitempty"`
	TargetCRS      string  `json:"targetCrs,omitempty"`
	Resolution     float64 `json:"resolution,omitempty"`
	MaxMemoryBytes uint64  `json:"maxMemoryBytes"`
}
type Checkpoint struct {
	JobID     raster.JobID `json:"jobId"`
	Chunk     int          `json:"chunk"`
	Total     int          `json:"total"`
	Digest    string       `json:"digest"`
	UpdatedAt time.Time    `json:"updatedAt"`
}
