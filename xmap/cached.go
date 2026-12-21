//  Copyright(C) 2025 github.com/hidu  All Rights Reserved.
//  Author: hidu <duv123+git@gmail.com>
//  Date: 2025-10-03

package xmap

import (
	"sync"
)

// Cached 使用 map 存储的，并发安全的缓存。
// 适用于 key有限，而且是可枚举的情况，缓存总是有效。
type Cached[K comparable, V any] struct {
	db  map[K]V
	mux sync.RWMutex

	// New 必填，生成新值的方法
	New func(key K) V

	// Destroy 可选，Delete 和 Clear 时执行
	Destroy func(V)
}

func (c *Cached[K, V]) Get(key K) V {
	value, ok := c.get(key)
	if ok {
		return value
	}
	c.mux.Lock()
	defer c.mux.Unlock()

	if c.db == nil {
		c.db = make(map[K]V, 10)
	}
	v, ok := c.db[key]
	if ok {
		return v
	}
	nv := c.New(key)
	c.db[key] = nv
	return nv
}

func (c *Cached[K, V]) get(key K) (value V, ok bool) {
	c.mux.RLock()
	defer c.mux.RUnlock()
	if len(c.db) == 0 {
		return value, false
	}
	v, ok := c.db[key]
	return v, ok
}

func (c *Cached[K, V]) Set(key K, value V) {
	c.mux.Lock()
	defer c.mux.Unlock()
	if c.db == nil {
		c.db = make(map[K]V, 10)
	}
	c.deleteLocked(key)
	c.db[key] = value
}

func (c *Cached[K, V]) Delete(keys ...K) {
	if len(keys) == 0 {
		return
	}
	c.mux.Lock()
	defer c.mux.Unlock()
	c.deleteLocked(keys...)
}

func (c *Cached[K, V]) deleteLocked(keys ...K) {
	if len(c.db) == 0 {
		return
	}
	if c.Destroy == nil {
		for _, key := range keys {
			delete(c.db, key)
		}
		return
	}
	for _, key := range keys {
		if old, has := c.db[key]; has {
			delete(c.db, key)
			c.Destroy(old)
		}
	}
}

func (c *Cached[K, V]) Count() int {
	c.mux.RLock()
	defer c.mux.RUnlock()
	return len(c.db)
}

func (c *Cached[K, V]) Clear() {
	c.mux.Lock()
	defer c.mux.Unlock()
	if c.Destroy != nil {
		for _, v := range c.db {
			c.Destroy(v)
		}
	}
	c.db = nil
}
