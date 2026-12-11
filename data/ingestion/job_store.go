package ingestion

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"sync"
)

type JobStore interface {
	Save(job Job) error
	LoadAll() ([]Job, error)
}

type FileJobStore struct {
	mu   sync.Mutex
	path string
	jobs map[string]Job
}

func NewFileJobStore(path string) (*FileJobStore, error) {
	s := &FileJobStore{
		path: path,
		jobs: make(map[string]Job),
	}
	loaded, err := s.LoadAll()
	if err != nil {
		return nil, err
	}
	for _, j := range loaded {
		s.jobs[j.ID] = cloneJob(j)
	}
	return s, nil
}

func (s *FileJobStore) LoadAll() ([]Job, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	if len(raw) == 0 {
		return nil, nil
	}
	var out []Job
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.Before(out[j].CreatedAt)
	})
	return out, nil
}

func (s *FileJobStore) Save(job Job) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.jobs[job.ID] = cloneJob(job)
	all := make([]Job, 0, len(s.jobs))
	for _, j := range s.jobs {
		all = append(all, j)
	}
	sort.Slice(all, func(i, j int) bool {
		return all[i].CreatedAt.Before(all[j].CreatedAt)
	})
	raw, err := json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(s.path)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return err
		}
	}
	tmp, err := os.CreateTemp(dir, ".jobs-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	if err := os.Rename(tmpPath, s.path); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}

func NewPersistentJobRegistry(maxJobs int, store JobStore) (*JobRegistry, error) {
	reg := NewJobRegistry(maxJobs)
	reg.store = store
	if store == nil {
		return reg, nil
	}
	existing, err := store.LoadAll()
	if err != nil {
		return nil, err
	}
	for _, j := range existing {
		for len(reg.order) >= reg.maxJobs {
			oldest := reg.order[0]
			reg.order = reg.order[1:]
			delete(reg.byID, oldest)
		}
		reg.order = append(reg.order, j.ID)
		reg.byID[j.ID] = cloneJob(j)
	}
	return reg, nil
}
