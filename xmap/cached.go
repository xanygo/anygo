//  Copyright(C) 2025 github.com/hidu  All Rights Reserved.
//  Author: hidu <duv123+git@gmail.com>
//  Date: 2025-10-03

package xmap

import (
	"sync"
)

// Cached 使用 map 存储的，并发安全的缓存。
// 适用于 key有限，而且是可枚举的情况，缓存总是有效。
type Cached[K comparable, v any] struct {
	db  map[K]v
	mux sync.Mutex

	// New 必填，生成新值的方法
	New func(key K) v
}

func (c *Cached[K, V]) Get(key K) V {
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

func (c *Cached[K, V]) Delete(keys ...K) {
	if len(keys) == 0 {
		return
	}
	c.mux.Lock()
	defer c.mux.Unlock()
	if len(c.db) == 0 {
		return
	}
	for _, key := range keys {
		delete(c.db, key)
	}
}

func (c *Cached[K, V]) Count() int {
	c.mux.Lock()
	defer c.mux.Unlock()
	return len(c.db)
}

func (c *Cached[K, V]) Clear() {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.db = nil
}
