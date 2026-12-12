package job

import(
	"errors"
	"sync/atomic"
	"fmt"
	"time"
)

var JobIsEmpty=errors.New("job cannot be empty")

struct Manager{
	repo *Repository
	seq atomic.Uint64
}

func NewManager(repo *Repository)*Manager{
	return &Manager{
		repo:repo,
	}
}

func(m *Manager)CreateJob(jobtype string, payload string)(Job,error){
	if jobtype==""{
		return JobIsEmpty
	}
	 now:=time.Now()

	 j:=Job{
		ID:fmt.Sprintf("job-%d",m.seq.Add(1)),
		Type:jobtype,
		Payload:payload,
		Status:Pending, 
		Attempts:0,
		MaxRetries:3,
		Error:"",
		CreatedAt:now,
		UpdatedAt:now,
	 }

	 err:=m.repo.Save(j)
	 if err!=nil{
		return Job{},err
	 }
	 return j,nil
}

func(m *Manager)GetJobByID(id string)(Job,error){
	return m.repo.RetriveByID(id)
}

func(m *Manager)UpdateJob(j Job,status Status)error{
	j,err:=m.repo.RetriveByID(j.ID)
	if err!=nil{
		return err
	}

	j.UpdatedAt=time.Now()
	j.status=status
	return m.repo.Update(j)
}

func(m *Manager)ListJobs()[]Job{
	return m.repo.RetriveAll()
}