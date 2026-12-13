package tests

import (
	"testing"

	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
)

func TestCreateJob(t *testing.T) {
	repo := job.NewRepository()
	manager := job.NewManager(repo)

	j, err := manager.CreateJob("email", "Welcome email")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if j.Status != job.Pending {
		t.Errorf("expected PENDING, got %s", j.Status)
	}

	if j.ID == "" {
		t.Error("expected job ID to be generated")
	}
}

func TestCreateJobWithoutType(t *testing.T) {
	repo := job.NewRepository()
	manager := job.NewManager(repo)

	_, err := manager.CreateJob("", "Welcome email")

	if err == nil {
		t.Error("expected error for empty job type")
	}
}

func TestGetJob(t *testing.T) {
	repo := job.NewRepository()
	manager := job.NewManager(repo)

	created, err := manager.CreateJob("email", "Test")

	if err != nil {
		t.Fatal(err)
	}

	fetched, err := manager.GetJob(created.ID)

	if err != nil {
		t.Fatal(err)
	}

	if fetched.ID != created.ID {
		t.Errorf("expected ID %s, got %s", created.ID, fetched.ID)
	}
}
