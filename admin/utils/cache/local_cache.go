package cache

import (
	"strconv"
	"sync"
	"time"
)

type item struct {
	value    string
	expireAt time.Time
}

var (
	store = make(map[string]item)
	mu    sync.RWMutex
)

func init() {
	go cleanupLoop()
}

// Set 写入一个带过期时间的字符串值
func Set(key, value string, ttl time.Duration) {
	mu.Lock()
	defer mu.Unlock()
	store[key] = item{value: value, expireAt: time.Now().Add(ttl)}
}

// Get 读取值，过期或不存在返回 false
func Get(key string) (string, bool) {
	mu.RLock()
	it, ok := store[key]
	mu.RUnlock()
	if !ok || time.Now().After(it.expireAt) {
		return "", false
	}
	return it.value, true
}

// Delete 删除 key
func Delete(key string) {
	mu.Lock()
	defer mu.Unlock()
	delete(store, key)
}

// Take removes a key and returns its value atomically, preventing concurrent replay.
func Take(key string) (string, bool) {
	mu.Lock()
	defer mu.Unlock()
	it, ok := store[key]
	delete(store, key)
	if !ok || time.Now().After(it.expireAt) {
		return "", false
	}
	return it.value, true
}

// Incr 计数器自增，key 不存在或已过期时以 ttl 重新计时，返回自增后的值
func Incr(key string, ttl time.Duration) int {
	mu.Lock()
	defer mu.Unlock()
	it, ok := store[key]
	count := 0
	if ok && time.Now().Before(it.expireAt) {
		count, _ = strconv.Atoi(it.value)
	} else {
		it.expireAt = time.Now().Add(ttl)
	}
	count++
	it.value = strconv.Itoa(count)
	store[key] = it
	return count
}

// cleanupLoop 定期清理过期 key，避免内存无限增长
func cleanupLoop() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		now := time.Now()
		mu.Lock()
		for k, v := range store {
			if now.After(v.expireAt) {
				delete(store, k)
			}
		}
		mu.Unlock()
	}
}
