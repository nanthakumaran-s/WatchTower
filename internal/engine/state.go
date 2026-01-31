package engine

import (
	"sync"
	"time"
)

type WindowState struct {
	mu      sync.Mutex
	buckets map[string][]time.Time
}

func NewWindowState() *WindowState {
	return &WindowState{
		buckets: make(map[string][]time.Time),
	}
}

func (s *WindowState) Record(key string, ts time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.buckets[key] = append(s.buckets[key], ts)
}

func (s *WindowState) CountInWindow(key string, window time.Duration, now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()

	times, ok := s.buckets[key]
	if !ok {
		return 0
	}

	cutoff := now.Add(-window)
	count := 0

	var newTimes []time.Time
	for _, t := range times {
		if t.After(cutoff) || t.Equal(cutoff) {
			count++
			newTimes = append(newTimes, t)
		}
	}
	s.buckets[key] = newTimes
	return count
}
