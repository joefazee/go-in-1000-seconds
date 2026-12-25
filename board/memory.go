package main

import (
	"context"
	"sync"
)

type Memory struct {
	mu      sync.Mutex
	flights map[string]Flight
}

func NewMemory() *Memory {
	return &Memory{flights: map[string]Flight{}}
}

func (m *Memory) Save(ctx context.Context, f Flight) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.flights[f.Code] = f
	return nil
}

func (m *Memory) Find(ctx context.Context, code string) (Flight, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	f, ok := m.flights[code]
	if !ok {
		return Flight{}, ErrNotFound
	}
	return f, nil
}
