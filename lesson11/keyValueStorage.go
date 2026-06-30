package lesson11

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func KeyValueExample() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*12)
	defer cancel()

	kvdb := NewKeyValueDB(ctx)
	kvdb.Set("test", "testVal", 3*time.Second)

	val, ok := kvdb.Get("test")
	fmt.Printf("testVal: %s, key found: %t\n", val, ok)

	time.Sleep(10 * time.Second)
	val, ok = kvdb.Get("test")
	fmt.Printf("testVal after 10 sec: %v, key found: %t\n", val, ok)

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Done")
			time.Sleep(time.Second)
			return
		}
	}
}

type Item struct {
	Value       interface{}
	ExpiredDate time.Time
}

func NewKeyValueDB(ctx context.Context) *KeyValDb {
	kvdb := &KeyValDb{
		Storage: make(map[string]Item),
		mu:      sync.RWMutex{},
	}
	go func() {
		kvdb.cleanOldData(ctx)
	}()
	return kvdb
}

type KeyValDb struct {
	Storage map[string]Item
	mu      sync.RWMutex
}

func (kvdb *KeyValDb) cleanOldData(ctx context.Context) {
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Done from Background")
			return
		case tick := <-ticker.C:
			fmt.Println("tick time", tick.Format("2006-01-02 15:04:05"))

			// 1. Сначала получаем список всех ключей под RLock
			kvdb.mu.RLock()
			keys := make([]string, 0, len(kvdb.Storage))
			for key := range kvdb.Storage {
				keys = append(keys, key)
			}
			kvdb.mu.RUnlock()

			// 2. Теперь итерируемся по ключам и удаляем каждый под отдельной блокировкой
			for _, key := range keys {
				kvdb.mu.Lock()
				if item, ok := kvdb.Storage[key]; ok {
					if time.Now().After(item.ExpiredDate) {
						fmt.Println("deleted", key)
						delete(kvdb.Storage, key)
					}
				}
				kvdb.mu.Unlock()
			}
		}
	}
}

func (kvdb *KeyValDb) Get(key string) (interface{}, bool) {
	kvdb.mu.RLock()
	item, ok := kvdb.Storage[key]
	kvdb.mu.RUnlock()
	if !ok {
		return nil, false
	}
	return item.Value, true
}

func (kvdb *KeyValDb) Set(key string, value interface{}, ttl time.Duration) {
	item := Item{
		Value:       value,
		ExpiredDate: time.Now().Add(ttl),
	}
	kvdb.mu.Lock()
	kvdb.Storage[key] = item
	kvdb.mu.Unlock()
}
