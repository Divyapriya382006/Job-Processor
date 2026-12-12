package job

import(
	"errors"
	"sync"
)

var ErrJobAlreadyExists=errors.New("job already exists")
var JobNotFound=errors.New("job not found")

type Repository struct {
    mu   sync.RWMutex
    jobs map[string]Job
}

func NewRepository() *Repository{
	return &Repository{
		jobs:make(map[string]Job)
	}
}

func(r *Repository)Save(j Job)error{
	r.mu.Lock()
	defer r.mu.Unlock()

	if _,exists:=r.jobs[j.ID];exists{
		return ErrJobAlreadyExists
	}

	r.jobs[j.ID]=j
	return nil
}

func (r *Repository)RetriveByID(id string) (Job,error){
	r.mu.RLock()
	defer r.mu.RUnlock()

	j,exists:=r.jobs[id]
	if !exists{
		return Job{},JobNotFound
	}
	return j,nil
}

func (r *Repository)Update(j Job)error{
	r.mu.Lock()
	defer r.mu.Unlock()

	if _,exists:=r.jobs[j.ID];!exists{
		return JobNotFound
	}

	r.jobs[j.ID]=j

	return nil
}

func (r *Repository)RetrieveAll()[]Job{
	r.mu.RLock()
	defer r.mu.RUnlock()

	jobs:=make([]Job,0,len(r.jobs))
	for _,j:=range r.jobs{
		jobs=append(jobs,j)
	}
	return jobs
}