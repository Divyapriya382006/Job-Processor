package queue

import(
	"context"
	"github.com/Divyapriya382006/concurrent-job-processor/internal/job"
)

type Queue struct{
	jobs chan job.Job
}

func(q *Queue)NewQueue(capacity int) *Queue{
	return &Queue{
		jobs:make(chan job.Job,capacity),
	}
}

func(q *Queue)Enqueue(ctx context.Context,j job.Job)error{
	select{
    case q.jobs<-j:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func(q *Queue)Dequeue(ctx context.Context)(job.Job,error){
	select{
	case j:=<q.jobs:
		return j,nil
	case <-ctx.Done():
		return job.Job{},ctx.Err()
	}
}

func(q *Queue)Close(){
	close(q.jobs)
}