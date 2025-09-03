package cache

import (
	"fmt"
	"sync"
	"time"
)

type CacheItem struct {
    value any
    expiration time.Time
}

type Cache struct {
 data map[string]CacheItem
 mu sync.RWMutex 
}

func New() *Cache {
 return &Cache{
  data: make(map[string]CacheItem),
 }
}

func (c *Cache) SetWithTTL(key string, value any, ttl time.Duration) {
 c.mu.Lock()
 defer c.mu.Unlock()
 expiration := time.Now().Add(ttl)
 c.data[key] = CacheItem{
    value: value,
    expiration: expiration,
 } 

}

func (c *Cache) Get(key string) (any, error) {
 c.mu.RLock()
 item, exists := c.data[key]
 defer c.mu.RUnlock()
 if !exists {
    return nil, fmt.Errorf("key %s is not found", key)
 }

 if time.Now().After(item.expiration) {
    c.mu.Lock()
    defer c.mu.Unlock()
    delete(c.data, key)
    return nil, fmt.Errorf("key %s is expired", key)
 }

 return item.value, nil
}

func (c *Cache) Delete(key string) {
 c.mu.Lock()
 defer c.mu.Unlock()
 delete(c.data, key)
}


func (c *Cache) Cleaner(interval time.Duration) {
    go func ()  {
      for {
        time.Sleep(interval)
        c.mu.Lock()
        for key, item := range c.data {
            if time.Now().After(item.expiration) {
                delete(c.data, key)
            }
        }
        c.mu.Unlock()
      }  
    }()
}