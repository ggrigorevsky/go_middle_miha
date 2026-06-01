package concurrency_intensive

import (
	"fmt"
	"sync"
	"time"
)

type Service struct {
	storage map[string]Value
	mu      *sync.RWMutex
}

type Value struct {
	Val       string
	ExpiredAt *time.Time
}

func NewService() *Service {
	service := &Service{make(map[string]Value), &sync.RWMutex{}}
	go func() {
		service.cleanByTtl()
	}()
	return service
}

func (s *Service) cleanByTtl() {
	ticker := time.NewTicker(time.Second * 5)
	defer ticker.Stop()

	for tick := range ticker.C {
		timeNow := time.Now()
		fmt.Printf("cleaning at %s\n", tick.Format("2006-01-02 15:04:05"))
		for key, value := range s.storage {
			if value.ExpiredAt != nil {
				if value.ExpiredAt.Before(timeNow) {
					fmt.Printf("deleting %s\n", key)
					delete(s.storage, key)
				}
			}
		}
	}
}

func RunCacheService() {

	service := NewService()
	service.Put("hello", "world", nil)
	ttl := time.Second * 10
	service.Put("test", "test", &ttl)

	value, ok := service.Get("test")
	if ok {
		fmt.Println(value)
	}
	time.Sleep(time.Second * 100)
}

func (s *Service) Put(key, value string, ttl *time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	val := Value{
		Val: value,
	}
	if ttl != nil {
		expiredAt := time.Now().Add(*ttl)
		val.ExpiredAt = &expiredAt
	}
	s.storage[key] = val
}

func (s *Service) Get(key string) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	value, ok := s.storage[key]
	if !ok {
		return "", false
	}
	return value.Val, true
}
