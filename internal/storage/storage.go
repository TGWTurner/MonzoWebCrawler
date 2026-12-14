package storage

import (
	"sync"

	"github.com/TGWTurner/MonzoWebCrawler/internal/utils"
)

type Storage struct {
	visitedUrls map[string]struct{}
	// Safe to read at the same time, only need to lock when writing
	mutex sync.RWMutex
}

func MakeStorage() *Storage {
	return &Storage{
		visitedUrls: make(map[string]struct{}),
	}
}

func (s *Storage) AddVisited(url string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.visitedUrls[url] = utils.Flag
}

func (s *Storage) CheckVisited(url string) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	_, exists := s.visitedUrls[url]
	return exists
}

func (s *Storage) GetVisited() map[string]struct{} {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.visitedUrls
}
