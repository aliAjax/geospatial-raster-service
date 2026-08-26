package application

import (
	"context"
	"example.com/georaster/internal/domain/job"
	"example.com/georaster/internal/domain/raster"
)

func (s *Service) Plan(ctx context.Context, id raster.DatasetID, r job.Recipe) (job.Plan, error) {
	d, e := s.Datasets.Get(ctx, id)
	if e != nil {
		return job.Plan{}, e
	}
	return job.PlanRecipe(d, r)
}
