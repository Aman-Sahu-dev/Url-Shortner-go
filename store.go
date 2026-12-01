package main

import (
	"errors"
	"sync"
)

var ErrNotFound = errors.New("short code not found")

type MeomoryStore struct {
	mu  sync.RWMutex
	url map[string]string
}

func NewMemoryStore() *MeomoryStore {
	return &MeomoryStore{
		url: make(map[string]string),
	}
}

func (s *MeomoryStore) Save(code, longUrl string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.url[code] = longUrl
}

func (s *MeomoryStore) Load(code string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	u, ok := s.url[code]
	if !ok {
		return "", ErrNotFound
	}
	return u, nil
}
