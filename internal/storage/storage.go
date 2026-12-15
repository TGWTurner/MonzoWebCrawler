package storage

import (
	"sync"

	"github.com/TGWTurner/MonzoWebCrawler/internal/utils"
)

type Storage struct {
	store map[string]struct{}
	// Safe to read at the same time, only need to lock when writing
	mutex sync.RWMutex
}

func MakeStorage() *Storage {
	return &Storage{
		store: make(map[string]struct{}),
	}
}

func (s *Storage) Store(url string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.store[url] = utils.Flag
}

func (s *Storage) Exists(url string) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	_, exists := s.store[url]
	return exists
}

func (s *Storage) RetrieveAll() map[string]struct{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.store
}
