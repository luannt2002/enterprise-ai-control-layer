package ingestion

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/luannt2002/enterprise-ai-control-layer/core/contracts"
)

type JobStatus string

const (
	JobQueued    JobStatus = "queued"
	JobRunning   JobStatus = "running"
	JobCompleted JobStatus = "completed"
	JobFailed    JobStatus = "failed"
)

type Job struct {
	ID          string             `json:"job_id"`
	TenantID    contracts.TenantID `json:"tenant_id"`
	Source      string             `json:"source"`
	Status      JobStatus          `json:"status"`
	DocumentID  string             `json:"document_id,omitempty"`
	TotalChunks int                `json:"total_chunks,omitempty"`
	Error       string             `json:"error,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
	CompletedAt *time.Time         `json:"completed_at,omitempty"`
}

type JobRegistry struct {
	mu      sync.Mutex
	maxJobs int
	seq     atomic.Uint64
	now     func() time.Time
	order   []string
	byID    map[string]Job
	store   JobStore
}

func NewJobRegistry(maxJobs int) *JobRegistry {
	if maxJobs <= 0 {
		maxJobs = 1024
	}
	return &JobRegistry{
		maxJobs: maxJobs,
		now:     func() time.Time { return time.Now().UTC() },
		byID:    make(map[string]Job, min(maxJobs, 64)),
	}
}

func (r *JobRegistry) Create(tenant contracts.TenantID, source string) (Job, error) {
	if r == nil {
		return Job{}, contracts.Errorf(contracts.FaultCode, "ingestion job registry is nil")
	}
	if tenant == "" {
		return Job{}, contracts.Errorf(contracts.FaultPolicy, "ingestion job requires tenant_id")
	}
	id := fmt.Sprintf("job_%d_%d", r.now().UnixNano(), r.seq.Add(1))
	job := Job{
		ID:        id,
		TenantID:  tenant,
		Source:    source,
		Status:    JobQueued,
		CreatedAt: r.now(),
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	for len(r.order) >= r.maxJobs {
		oldest := r.order[0]
		r.order = r.order[1:]
		delete(r.byID, oldest)
	}
	r.order = append(r.order, id)
	r.byID[id] = job
	if r.store != nil {
		_ = r.store.Save(job)
	}
	return job, nil
}

func (r *JobRegistry) MarkRunning(tenant contracts.TenantID, jobID string) (Job, bool) {
	return r.update(tenant, jobID, func(j *Job) {
		if j.Status == JobCompleted || j.Status == JobFailed {
			return
		}
		j.Status = JobRunning
	})
}

func (r *JobRegistry) MarkCompleted(tenant contracts.TenantID, jobID, documentID string, totalChunks int) (Job, bool) {
	return r.update(tenant, jobID, func(j *Job) {
		now := r.now()
		j.Status = JobCompleted
		j.DocumentID = documentID
		j.TotalChunks = totalChunks
		j.Error = ""
		j.CompletedAt = &now
	})
}

func (r *JobRegistry) MarkFailed(tenant contracts.TenantID, jobID, errMsg string) (Job, bool) {
	return r.update(tenant, jobID, func(j *Job) {
		now := r.now()
		j.Status = JobFailed
		j.Error = errMsg
		j.CompletedAt = &now
	})
}

func (r *JobRegistry) Get(tenant contracts.TenantID, jobID string) (Job, bool) {
	if r == nil || tenant == "" || jobID == "" {
		return Job{}, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.byID[jobID]
	if !ok || j.TenantID != tenant {
		return Job{}, false
	}
	return cloneJob(j), true
}

func (r *JobRegistry) List(tenant contracts.TenantID) []Job {
	if r == nil || tenant == "" {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []Job
	for i := len(r.order) - 1; i >= 0; i-- {
		if j, ok := r.byID[r.order[i]]; ok && j.TenantID == tenant {
			out = append(out, cloneJob(j))
		}
	}
	return out
}

func (r *JobRegistry) update(tenant contracts.TenantID, jobID string, fn func(*Job)) (Job, bool) {
	if r == nil || tenant == "" || jobID == "" {
		return Job{}, false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.byID[jobID]
	if !ok || j.TenantID != tenant {
		return Job{}, false
	}
	fn(&j)
	r.byID[jobID] = j
	if r.store != nil {
		_ = r.store.Save(j)
	}
	return cloneJob(j), true
}

func cloneJob(j Job) Job {
	if j.CompletedAt != nil {
		cp := *j.CompletedAt
		j.CompletedAt = &cp
	}
	return j
}
