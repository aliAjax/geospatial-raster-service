package application

import (
	"context"
	"example.com/georaster/internal/domain/crs"
	"example.com/georaster/internal/domain/geometry"
	"example.com/georaster/internal/domain/job"
	"example.com/georaster/internal/domain/raster"
	"example.com/georaster/internal/objectstore"
	"example.com/georaster/internal/repository"
	"example.com/georaster/pkg/hashing"
	"fmt"
	"io"
	"time"
)

type Service struct {
	Datasets  repository.DatasetRepository
	Jobs      repository.JobRepository
	Artifacts repository.ArtifactRepository
	Objects   *objectstore.Store
	JobsQueue chan raster.JobID
}

func New(d repository.DatasetRepository, j repository.JobRepository, a repository.ArtifactRepository, o *objectstore.Store) *Service {
	return &Service{Datasets: d, Jobs: j, Artifacts: a, Objects: o, JobsQueue: make(chan raster.JobID, 100)}
}
func (s *Service) CreateDataset(ctx context.Context, d raster.Dataset) error {
	if d.CreatedAt.IsZero() {
		d.CreatedAt = time.Now().UTC()
	}
	if d.ContentDigest == "" {
		d.ContentDigest = hashing.Bytes([]byte(d.ObjectKey))
	}
	return s.Datasets.Create(ctx, d)
}
func (s *Service) Inspect(ctx context.Context, key string) (raster.InspectResult, error) {
	b, err := s.Objects.Get(ctx, key)
	if err != nil {
		return raster.InspectResult{}, err
	}
	info, err := raster.ParseTIFF(b, 512<<20)
	if err != nil {
		return raster.InspectResult{}, err
	}
	d := raster.Dataset{ID: raster.DatasetID(hashing.Bytes(b)[:16]), Name: key, ObjectKey: key, ContentDigest: hashing.Bytes(b), Width: info.Width, Height: info.Height, TileWidth: info.TileWidth, TileHeight: info.TileHeight, CRS: "EPSG:4326", Bands: []raster.Band{{Index: 1, DataType: "uint8"}}, CreatedAt: time.Now().UTC()}
	return raster.InspectResult{Dataset: d, Format: "image/tiff", BigTIFF: info.BigTIFF}, nil
}
func (s *Service) CreateJob(ctx context.Context, j job.Job) error {
	if j.CreatedAt.IsZero() {
		j.CreatedAt = time.Now().UTC()
	}
	j.Status = job.Planned
	return s.Jobs.Create(ctx, j)
}
func (s *Service) StartJob(ctx context.Context, id raster.JobID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	j, err := s.Jobs.Get(ctx, id)
	if err != nil {
		return err
	}
	if err = j.Transition(job.Running); err != nil {
		return err
	}
	if err = s.Jobs.Update(ctx, j); err != nil {
		return err
	}
	select {
	case s.JobsQueue <- id:
		return nil
	case <-ctx.Done():
		revert, _ := s.Jobs.Get(ctx, id)
		if revert.Status == job.Running {
			revert.Status = job.Planned
			_ = s.Jobs.Update(ctx, revert)
		}
		return ctx.Err()
	}
}
func (s *Service) CancelJob(ctx context.Context, id raster.JobID) error {
	j, err := s.Jobs.Get(ctx, id)
	if err != nil {
		return err
	}
	if err = j.Transition(job.Cancelled); err != nil {
		return err
	}
	return s.Jobs.Update(ctx, j)
}
func (s *Service) Project(src, dst string, x, y float64) (crs.Result, error) {
	return crs.Transform(src, dst, crs.Point{X: x, Y: y})
}
func (s *Service) ValidateGeometry(raw []byte) (geometry.Validation, error) {
	_, v, err := geometry.ParseGeoJSON(raw, 100000)
	return v, err
}
func (s *Service) ReadObject(ctx context.Context, key string) (io.Reader, error) {
	b, err := s.Objects.Get(ctx, key)
	if err != nil {
		return nil, err
	}
	return io.NopCloser(bytesReader(b)), nil
}

type byteReader struct {
	b []byte
	i int
}

func (r *byteReader) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}
func bytesReader(b []byte) *byteReader { return &byteReader{b: b} }
func (s *Service) EnsureDataset(ctx context.Context, id raster.DatasetID) (raster.Dataset, error) {
	d, err := s.Datasets.Get(ctx, id)
	if err != nil {
		return d, err
	}
	if err = d.Validate(); err != nil {
		return d, fmt.Errorf("stored dataset invalid: %w", err)
	}
	return d, nil
}
