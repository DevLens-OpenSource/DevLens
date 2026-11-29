package main

import (
	"sync"
)

// ReportStore persists generated reports.
type ReportStore interface {
	Save(r *Report) error
	Get(id string) (*Report, bool)
}

// MemoryReportStore is an in-memory implementation.
type MemoryReportStore struct {
	mu      sync.Mutex
	reports map[string]*Report
}

func NewMemoryReportStore() *MemoryReportStore {
	return &MemoryReportStore{reports: make(map[string]*Report)}
}

func (s *MemoryReportStore) Save(r *Report) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reports[r.ID] = r
	return nil
}

func (s *MemoryReportStore) Get(id string) (*Report, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	r, ok := s.reports[id]
	return r, ok
}
