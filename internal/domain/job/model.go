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
	if !j.Type.Valid() {
		return fmt.Errorf("unsupported job type: %q", j.Type)
	}
	return nil
}

// CanTransitionTo reports whether a transition from the job's current status
// to target is permitted by the state machine. Same-status updates (e.g.
// progress writes that leave the status unchanged) are always allowed.
func (j Job) CanTransitionTo(target Status) bool {
	if j.Status == target {
		return true
	}
	for _, s := range validNext(j.Status) {
		if s == target {
			return true
		}
	}
	return false
}

// validNext returns the statuses reachable from s in one step.
func validNext(s Status) []Status {
	switch s {
	case Planned:
		return []Status{Running, Cancelled}
	case Running:
		return []Status{Succeeded, Failed, Cancelled}
	default:
		return nil
	}
}

// Transition moves the job to s, enforcing the state machine. Terminal
// statuses (Succeeded, Failed, Cancelled) and backwards/arbitrary jumps are
// rejected. Callers that persist via Update must route status changes here so
// the repository's own guard sees a legal transition.
func (j *Job) Transition(s Status) error {
	if !j.CanTransitionTo(s) {
		return fmt.Errorf("invalid status transition: %s -> %s", j.Status, s)
	}
	if j.Status == s {
		return nil
	}
	j.Status = s
	j.UpdatedAt = time.Now().UTC()
	return nil
}

func (s Status) Valid() bool {
	switch s {
	case Planned, Running, Succeeded, Failed, Cancelled:
		return true
	}
	return false
}

func (t Type) Valid() bool {
	switch t {
	case Reproject, Crop, Mosaic, Pyramid, Summary:
		return true
	}
	return false
}

// ApplyUpdate merges a candidate updated Job onto the receiver, enforcing the
// state machine against the persisted prior state. It is the single sanctioned
// path for mutating a stored job's status, so that repository Update callers
// cannot resurrect a terminal job or jump statuses arbitrarily.
func (j *Job) ApplyUpdate(next Job) error {
	if j.ID != next.ID {
		return fmt.Errorf("job id mismatch on update")
	}
	if next.Status != j.Status {
		if err := j.Transition(next.Status); err != nil {
			return err
		}
	}
	j.Progress = next.Progress
	j.Attempt = next.Attempt
	j.Error = next.Error
	if !next.UpdatedAt.IsZero() {
		j.UpdatedAt = next.UpdatedAt
	} else {
		j.UpdatedAt = time.Now().UTC()
	}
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

// Validate checks that a recipe carries the identity and type required to
// produce a plan. Recipes missing an ID or naming an unsupported type are
// rejected so that PlanRecipe cannot silently plan a malformed recipe.
func (r Recipe) Validate() error {
	if r.ID == "" {
		return fmt.Errorf("recipe id required")
	}
	if !r.Type.Valid() {
		return fmt.Errorf("unsupported recipe type: %q", r.Type)
	}
	return nil
}
type Checkpoint struct {
	JobID     raster.JobID `json:"jobId"`
	Chunk     int          `json:"chunk"`
	Total     int          `json:"total"`
	Digest    string       `json:"digest"`
	UpdatedAt time.Time    `json:"updatedAt"`
}
