package memory

import (
	"context"
	"example.com/georaster/internal/domain/job"
	"example.com/georaster/internal/domain/raster"
	"fmt"
	"sort"
	"sync"
)

type Store struct {
	mu        sync.RWMutex
	datasets  map[raster.DatasetID]raster.Dataset
	jobs      map[raster.JobID]job.Job
	artifacts map[string]raster.Artifact
}

func NewStore() *Store {
	return &Store{datasets: map[raster.DatasetID]raster.Dataset{}, jobs: map[raster.JobID]job.Job{}, artifacts: map[string]raster.Artifact{}}
}

// cloneDataset deep-copies a Dataset's reference fields (Bands slice, NoData
// pointer) so callers cannot mutate the store's backing storage via aliasing.
func cloneDataset(d raster.Dataset) raster.Dataset {
	d2 := d
	if d.Bands != nil {
		d2.Bands = make([]raster.Band, len(d.Bands))
		for i := range d.Bands {
			b2 := d.Bands[i]
			if d.Bands[i].NoData != nil {
				v := *d.Bands[i].NoData
				b2.NoData = &v
			}
			d2.Bands[i] = b2
		}
	}
	if d.NoData != nil {
		v := *d.NoData
		d2.NoData = &v
	}
	return d2
}
func (s *Store) Create(ctx context.Context, d raster.Dataset) error {
	if err := d.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.datasets[d.ID]; ok {
		return fmt.Errorf("dataset already exists")
	}
	s.datasets[d.ID] = cloneDataset(d)
	return nil
}
func (s *Store) Get(ctx context.Context, id raster.DatasetID) (raster.Dataset, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	d, ok := s.datasets[id]
	if !ok {
		return raster.Dataset{}, raster.ErrDatasetMissing
	}
	return cloneDataset(d), nil
}
func (s *Store) List(ctx context.Context, limit int, cursor string) ([]raster.Dataset, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := make([]raster.Dataset, 0, len(s.datasets))
	for _, d := range s.datasets {
		a = append(a, cloneDataset(d))
	}
	sort.Slice(a, func(i, j int) bool { return a[i].ID < a[j].ID })
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if len(a) > limit {
		return a[:limit], string(a[limit-1].ID), nil
	}
	return a, "", nil
}
func (s *Store) CreateJob(ctx context.Context, j job.Job) error {
	if err := j.Validate(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.jobs[j.ID]; ok {
		return fmt.Errorf("job already exists")
	}
	s.jobs[j.ID] = j
	return nil
}
func (s *Store) GetJob(ctx context.Context, id raster.JobID) (job.Job, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	j, ok := s.jobs[id]
	if !ok {
		return job.Job{}, fmt.Errorf("job not found")
	}
	return j, nil
}
func (s *Store) UpdateJob(ctx context.Context, j job.Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	old, ok := s.jobs[j.ID]
	if !ok {
		return fmt.Errorf("job not found")
	}
	if old.Version != j.Version {
		return fmt.Errorf("optimistic lock conflict")
	}
	j.Version++
	s.jobs[j.ID] = j
	return nil
}
func (s *Store) ListJobs(ctx context.Context, limit int, cursor string) ([]job.Job, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	a := make([]job.Job, 0, len(s.jobs))
	for _, j := range s.jobs {
		a = append(a, j)
	}
	sort.Slice(a, func(i, j int) bool { return a[i].ID < a[j].ID })
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if len(a) > limit {
		return a[:limit], string(a[limit-1].ID), nil
	}
	return a, "", nil
}
func (s *Store) Put(ctx context.Context, a raster.Artifact) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.artifacts[a.ID] = a
	return nil
}
func (s *Store) ListArtifacts(ctx context.Context, id raster.JobID) ([]raster.Artifact, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []raster.Artifact{}
	for _, a := range s.artifacts {
		if a.JobID == id {
			out = append(out, a)
		}
	}
	return out, nil
}

type DatasetRepo struct{ S *Store }

func (r DatasetRepo) Create(c context.Context, d raster.Dataset) error { return r.S.Create(c, d) }
func (r DatasetRepo) Get(c context.Context, id raster.DatasetID) (raster.Dataset, error) {
	return r.S.Get(c, id)
}
func (r DatasetRepo) List(c context.Context, l int, cur string) ([]raster.Dataset, string, error) {
	return r.S.List(c, l, cur)
}

type JobRepo struct{ S *Store }

func (r JobRepo) Create(c context.Context, j job.Job) error               { return r.S.CreateJob(c, j) }
func (r JobRepo) Get(c context.Context, id raster.JobID) (job.Job, error) { return r.S.GetJob(c, id) }
func (r JobRepo) Update(c context.Context, j job.Job) error               { return r.S.UpdateJob(c, j) }
func (r JobRepo) List(c context.Context, l int, cur string) ([]job.Job, string, error) {
	return r.S.ListJobs(c, l, cur)
}

type ArtifactRepo struct{ S *Store }

func (r ArtifactRepo) Put(c context.Context, a raster.Artifact) error { return r.S.Put(c, a) }
func (r ArtifactRepo) ListArtifacts(c context.Context, id raster.JobID) ([]raster.Artifact, error) {
	return r.S.ListArtifacts(c, id)
}
