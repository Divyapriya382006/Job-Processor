package tests

import (
	"testing"

	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
)

func TestRepositorySaveAndGet(t *testing.T) {
	repo := job.NewRepository()

	j := job.Job{
		ID:     "job-1",
		Type:   "email",
		Status: job.Pending,
	}

	if err := repo.Save(j); err != nil {
		t.Fatal(err)
	}

	fetched, err := repo.GetByID("job-1")

	if err != nil {
		t.Fatal(err)
	}

	if fetched.Status != job.Pending {
		t.Errorf("expected PENDING, got %s", fetched.Status)
	}
}

func TestRepositoryDuplicateJob(t *testing.T) {
	repo := job.NewRepository()

	j := job.Job{
		ID:     "job-1",
		Type:   "email",
		Status: job.Pending,
	}

	if err := repo.Save(j); err != nil {
		t.Fatal(err)
	}

	err := repo.Save(j)

	if err != job.ErrJobAlreadyExists {
		t.Error("expected duplicate job error")
	}
}

func TestRepositoryMissingJob(t *testing.T) {
	repo := job.NewRepository()

	_, err := repo.GetByID("missing")

	if err != job.ErrJobNotFound {
		t.Error("expected job not found error")
	}
}
