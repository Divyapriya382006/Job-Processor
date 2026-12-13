package worker

import (
	"context"
	"errors"
	"fmt"
	"time"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
)

var JobTypeNotSupportedError = errors.New("job type not supported")

func Process(ctx context.Context, j job.Job)error{
	select{
	case <-time.After(2*time.Second):
		switch j.Type{
			case "email","report","notification":
				return nil
			default:
				return JobTypeNotSupportedError
		}

	case <-ctx.Done():
		return ctx.Err()
	}
}