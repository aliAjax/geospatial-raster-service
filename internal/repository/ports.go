package repository

import (
	"context"
	"errors"
	"example.com/georaster/internal/domain/job"
	"example.com/georaster/internal/domain/raster"
)

// ErrJobNotFound is returned when a job lookup finds no record.
// Callers should detect it via errors.Is, not string matching.
var ErrJobNotFound = errors.New("job not found")

type DatasetRepository interface {
	Create(context.Context, raster.Dataset) error
	Get(context.Context, raster.DatasetID) (raster.Dataset, error)
	List(context.Context, int, string) ([]raster.Dataset, string, error)
}
type JobRepository interface {
	Create(context.Context, job.Job) error
	Get(context.Context, raster.JobID) (job.Job, error)
	Update(context.Context, job.Job) error
	List(context.Context, int, string) ([]job.Job, string, error)
}
type ArtifactRepository interface {
	Put(context.Context, raster.Artifact) error
	ListArtifacts(context.Context, raster.JobID) ([]raster.Artifact, error)
}
