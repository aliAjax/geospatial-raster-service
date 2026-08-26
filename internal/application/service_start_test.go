package application

import (
	"context"
	"testing"

	"example.com/georaster/internal/domain/job"
	"example.com/georaster/internal/memory"
	"example.com/georaster/internal/objectstore"
)

func newStartService() *Service {
	store := memory.NewStore()
	return New(memory.DatasetRepo{S: store}, memory.JobRepo{S: store}, memory.ArtifactRepo{S: store}, objectstore.New())
}

func TestStartJobRejectsNonPlanned(t *testing.T) {
	s := newStartService()
	ctx := context.Background()
	j := job.Job{ID: "job-1", DatasetID: "ds-1", Type: job.Reproject, Status: job.Planned}
	if err := s.Jobs.Create(ctx, j); err != nil {
		t.Fatal(err)
	}
	if err := s.StartJob(ctx, "job-1"); err != nil {
		t.Fatal(err)
	}
	if err := s.StartJob(ctx, "job-1"); err == nil {
		t.Fatal("expected error when starting a running job")
	}
}

func TestStartJobCancelledContextKeepsPlanned(t *testing.T) {
	s := newStartService()
	ctx, cancel := context.WithCancel(context.Background())
	j := job.Job{ID: "job-2", DatasetID: "ds-2", Type: job.Crop, Status: job.Planned}
	if err := s.Jobs.Create(ctx, j); err != nil {
		t.Fatal(err)
	}
	cancel()
	if err := s.StartJob(ctx, "job-2"); err == nil {
		t.Fatal("expected cancelled context error")
	}
	got, err := s.Jobs.Get(context.Background(), "job-2")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != job.Planned {
		t.Fatalf("expected planned after cancelled start, got %s", got.Status)
	}
}
