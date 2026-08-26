package job

import "testing"

func TestTransitionRejectsRunningToPlanned(t *testing.T) {
	j := Job{ID: "job-2", DatasetID: "ds-2", Type: Crop, Status: Running}
	if err := j.Transition(Planned); err == nil {
		t.Fatal("expected error when regressing running job back to planned")
	}
}

func TestJobValidateRejectsUnknownType(t *testing.T) {
	j := Job{ID: "job-3", DatasetID: "ds-3", Type: Type("warp")}
	if err := j.Validate(); err == nil {
		t.Fatal("expected error for unknown job type")
	}
}
