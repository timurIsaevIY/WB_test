package cache

import (
	"WB_test/internal/orders"
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"
)

type Item struct {
	Order     []byte
	ExpiresAt time.Time
}
type Cache struct {
	orders      map[string]Item
	mu          sync.RWMutex
	timeExpired time.Duration
}

func NewCache(timeExpired time.Duration, ctx context.Context, repo orders.OrderRepo) *Cache {
	cache := &Cache{
		orders:      make(map[string]Item),
		timeExpired: timeExpired,
		mu:          sync.RWMutex{},
	}
	cache.PreloadCache(ctx, repo, 100)
	go func() {
		ticker := time.NewTicker(timeExpired)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				cache.clean()
			case <-ctx.Done():
				return
			}
		}
	}()
	return cache
}

func (cache *Cache) Get(key string) ([]byte, bool) {
	cache.mu.RLock()
	item, ok := cache.orders[key]
	cache.mu.RUnlock()
	if !ok {
		return []byte{}, false
	}
	if time.Now().After(item.ExpiresAt) {
		cache.mu.Lock()
		delete(cache.orders, key)
		cache.mu.Unlock()
		return []byte{}, false
	}
	item.ExpiresAt = time.Now().Add(cache.timeExpired)
	cache.mu.Lock()
	cache.orders[key] = item
	cache.mu.Unlock()
	return item.Order, true
}

func (cache *Cache) Set(key string, value []byte) {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.orders[key] = Item{
		Order:     value,
		ExpiresAt: time.Now().Add(cache.timeExpired),
	}
}

func (cache *Cache) clean() {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	for key, item := range cache.orders {
		if time.Now().After(item.ExpiresAt) {
			delete(cache.orders, key)
		}
	}
}

func (cache *Cache) PreloadCache(ctx context.Context, repo orders.OrderRepo, limit int) error {
	ids, err := repo.GetLastOrderIDs(ctx, limit)
	if err != nil {
		return err
	}

	for _, id := range ids {
		order, err := repo.GetOrderByID(ctx, id)
		if err != nil {
			log.Printf("Failed to get order %s: %v", id, err)
			continue
		}
		data, err := json.Marshal(order)
		if err != nil {
			log.Printf("error serializing data %s: %v", id, err)
			continue
		}
		cache.Set(id, data)
	}
	return nil
}
