//  Copyright(C) 2024 github.com/hidu  All Rights Reserved.
//  Author: hidu <duv123+git@gmail.com>
//  Date: 2024-09-02

package xcache

import (
	"container/list"
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xanygo/anygo/xerror"
	"github.com/xanygo/anygo/xmap"
)

// MemoryCache  是否本地内存缓存
type MemoryCache interface {
	IsMemory() bool
}

// IsMemory 判断一个对象是否 全内存缓存
func IsMemory(c any) bool {
	for {
		if c == nil {
			return false
		}
		if nl, ok := c.(MemoryCache); ok {
			return nl.IsMemory()
		}

		if uc, ok := c.(interface{ Unwrap() any }); ok {
			c = uc.Unwrap()
			continue
		}

		if uc, ok := c.(interface{ Unwrap() []any }); ok {
			if slices.ContainsFunc(uc.Unwrap(), IsMemory) {
				return true
			}
		}
		return false
	}
}

var _ Cache[string, string] = (*LRU[string, string])(nil)
var _ MCache[string, string] = (*LRU[string, string])(nil)
var _ HasStats = (*LRU[string, string])(nil)
var _ MemoryCache = (*LRU[string, string])(nil)

func NewLRU[K comparable, V any](capacity int) *LRU[K, V] {
	if capacity <= 0 {
		panic(fmt.Sprintf("NewLRU with invalid capacity %d", capacity))
	}
	return &LRU[K, V]{
		capacity: capacity,
		data:     make(map[K]*list.Element, capacity),
		list:     list.New(),
		mux:      &sync.Mutex{},
	}
}

// LRU 最近最少使用( Least Recently Used ) 全内存缓存组件。
type LRU[K comparable, V any] struct {
	capacity int // 容量
	data     map[K]*list.Element
	list     *list.List
	mux      *sync.Mutex

	destroy func(V) // 可选

	readCnt   atomic.Uint64
	writeCnt  atomic.Uint64
	deleteCnt atomic.Uint64
	hitCnt    atomic.Uint64
}

// Init 用于在创建后，使用前，使用参数重新初始化
//
//	param={"Capacity":10000}
func (lru *LRU[K, V]) Init(param map[string]any) error {
	if lru.capacity == 1 {
		num, err := xmap.GetInt(param, "Capacity")
		if err != nil {
			return err
		}
		if num < 1 {
			return fmt.Errorf("miss valid Capacity in %v", param)
		}
		lru.capacity = num
	}
	return nil
}

// SetDestroy 设置销毁对象的方法，可选
func (lru *LRU[K, V]) SetDestroy(destroy func(V)) {
	lru.destroy = destroy
}

func (lru *LRU[K, V]) IsMemory() bool {
	return true
}

func (lru *LRU[K, V]) Capacity() int {
	return lru.capacity
}

func (lru *LRU[K, V]) Has(ctx context.Context, key K) (bool, error) {
	_, err := lru.Get(ctx, key)
	if err != nil {
		if errors.Is(err, xerror.NotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (lru *LRU[K, V]) TTL(ctx context.Context, key K) (time.Duration, error) {
	lru.readCnt.Add(1)

	lru.mux.Lock()
	defer lru.mux.Unlock()

	el, has := lru.data[key]
	if !has {
		return 0, nil
	}
	val := el.Value.(*MemValue[K, V])

	if val.Expired() {
		lru.list.Remove(el)
		delete(lru.data, key)
		if lru.destroy != nil {
			lru.destroy(val.Data)
		}
		return 0, nil
	}
	lru.hitCnt.Add(1)
	lru.list.MoveToFront(el)
	ttl := time.Until(val.ExpireAt)
	return max(ttl, 0), nil
}

func (lru *LRU[K, V]) Expire(ctx context.Context, key K, life time.Duration) error {
	lru.mux.Lock()
	defer lru.mux.Unlock()

	el, has := lru.data[key]
	if !has {
		return xerror.NotFound
	}
	val := el.Value.(*MemValue[K, V])

	if val.Expired() {
		lru.list.Remove(el)
		delete(lru.data, key)
		if lru.destroy != nil {
			lru.destroy(val.Data)
		}
		return xerror.NotFound
	}
	val.ExpireAt = time.Now().Add(life)
	elm := lru.list.PushFront(val)
	lru.data[key] = elm
	if lru.list.Len() > lru.capacity {
		lru.weedOut()
	}
	return nil
}

func (lru *LRU[K, V]) Get(_ context.Context, key K) (v V, err error) {
	return lru.GetNoCtx(key)
}

func (lru *LRU[K, V]) GetNoCtx(key K) (v V, err error) {
	lru.readCnt.Add(1)

	lru.mux.Lock()
	defer lru.mux.Unlock()
	return lru.getLocked(key)
}

func (lru *LRU[K, V]) getLocked(key K) (v V, rr error) {
	el, has := lru.data[key]
	if !has {
		return v, xerror.NotFound
	}
	val := el.Value.(*MemValue[K, V])

	if val.Expired() {
		lru.list.Remove(el)
		delete(lru.data, key)
		if lru.destroy != nil {
			lru.destroy(val.Data)
		}
		return v, xerror.NotFound
	}
	lru.hitCnt.Add(1)
	lru.list.MoveToFront(el)
	return val.Data, nil
}

func (lru *LRU[K, V]) MGet(_ context.Context, keys ...K) (map[K]V, error) {
	lru.readCnt.Add(uint64(len(keys)))

	lru.mux.Lock()
	defer lru.mux.Unlock()

	result := make(map[K]V, len(keys))
	for _, key := range keys {
		val, err := lru.getLocked(key)
		if err != nil {
			result[key] = val
		}
	}
	return result, nil
}

func (lru *LRU[K, V]) Set(_ context.Context, key K, value V, ttl time.Duration) error {
	lru.SetNoCtx(key, value, ttl)
	return nil
}

func (lru *LRU[K, V]) SetNoCtx(key K, value V, ttl time.Duration) {
	lru.writeCnt.Add(1)
	lru.doSet(key, value, ttl)
}

func (lru *LRU[K, V]) doSet(key K, value V, ttl time.Duration) {
	now := time.Now()
	cacheVal := &MemValue[K, V]{
		Key:      key,
		Data:     value,
		CreateAt: now,
		ExpireAt: now.Add(ttl),
	}
	lru.mux.Lock()
	defer lru.mux.Unlock()
	el, has := lru.data[key]
	if has {
		if lru.destroy != nil {
			old := el.Value.(*MemValue[K, V])
			lru.destroy(old.Data)
		}
		el.Value = cacheVal
		lru.list.MoveToFront(el)
		return
	}
	elm := lru.list.PushFront(cacheVal)
	lru.data[key] = elm
	if lru.list.Len() > lru.capacity {
		lru.weedOut()
	}
}

func (lru *LRU[K, V]) MSet(_ context.Context, values map[K]V, ttl time.Duration) error {
	lru.writeCnt.Add(uint64(len(values)))
	for k, v := range values {
		lru.doSet(k, v, ttl)
	}
	return nil
}

func (lru *LRU[K, V]) weedOut() {
	el := lru.list.Back()
	if el == nil {
		return
	}
	v := el.Value.(*MemValue[K, V])
	delete(lru.data, v.Key)
	if lru.destroy != nil {
		lru.destroy(v.Data)
	}
	lru.list.Remove(el)
}

func (lru *LRU[K, V]) Delete(_ context.Context, keys ...K) error {
	lru.DeleteNoCtx(keys...)
	return nil
}

func (lru *LRU[K, V]) DeleteNoCtx(keys ...K) {
	lru.deleteCnt.Add(uint64(len(keys)))

	if len(keys) == 0 {
		return
	}
	lru.mux.Lock()
	defer lru.mux.Unlock()
	for _, key := range keys {
		el, has := lru.data[key]
		if !has {
			continue
		}
		delete(lru.data, key)
		if lru.destroy != nil {
			v := el.Value.(*MemValue[K, V])
			lru.destroy(v.Data)
		}
		lru.list.Remove(el)
	}
}

// Clear 重置、清空所有缓存
func (lru *LRU[K, V]) Clear() {
	lru.mux.Lock()
	defer lru.mux.Unlock()

	if lru.destroy != nil {
		for el := lru.list.Front(); el != nil; el = el.Next() {
			val := el.Value.(*MemValue[K, V])
			lru.destroy(val.Data)
		}
	}

	clear(lru.data)
	lru.data = make(map[K]*list.Element, lru.capacity)
	lru.list = list.New()
}

func (lru *LRU[K, V]) Keys() []K {
	lru.mux.Lock()
	keys := make([]K, 0, len(lru.data))
	for k := range lru.data {
		keys = append(keys, k)
	}
	lru.mux.Unlock()
	return keys
}

func (lru *LRU[K, V]) Count() int64 {
	lru.mux.Lock()
	c := len(lru.data)
	lru.mux.Unlock()
	return int64(c)
}

func (lru *LRU[K, V]) Stats() Stats {
	return Stats{
		Capacity: lru.capacity,
		Read:     lru.readCnt.Load(),
		Write:    lru.writeCnt.Load(),
		Delete:   lru.deleteCnt.Load(),
		Hit:      lru.hitCnt.Load(),
	}
}

func (lru *LRU[K, V]) RangeLocked(fn func(item *MemValue[K, V]) (remove bool, goon bool)) {
	lru.mux.Lock()
	defer lru.mux.Unlock()

	for e := lru.list.Back(); e != nil; {
		next := e.Prev()

		kv := e.Value.(*MemValue[K, V])
		remove, goon := fn(kv)
		if remove {
			delete(lru.data, kv.Key)
			if lru.destroy != nil {
				lru.destroy(kv.Data)
			}
			lru.list.Remove(e)
			lru.deleteCnt.Add(1)
		}
		if !goon {
			return
		}
		e = next
	}
}

type MemValue[K comparable, V any] struct {
	Key      K
	Data     V
	CreateAt time.Time
	ExpireAt time.Time
}

// Expired 是否已过期
func (v *MemValue[K, V]) Expired() bool {
	return time.Now().After(v.ExpireAt)
}

// NewMemoryFIFO 创建容量满后，淘汰策略为先进先出（FIFO）的内存缓存
func NewMemoryFIFO[K comparable, V any](capacity int) *MemoryXIFO[K, V] {
	return newMemoryFIXO[K, V](capacity, true)
}

// NewMemoryLIFO 创建容量满后，淘汰策略为后进先出（LIFO）的内存缓存
func NewMemoryLIFO[K comparable, V any](capacity int) *MemoryXIFO[K, V] {
	return newMemoryFIXO[K, V](capacity, false)
}

func newMemoryFIXO[K comparable, V any](capacity int, fifo bool) *MemoryXIFO[K, V] {
	if capacity <= 0 {
		panic(fmt.Sprintf("MemoryFIXO with invalid capacity %d", capacity))
	}
	return &MemoryXIFO[K, V]{
		capacity: capacity,
		data:     make(map[K]*list.Element, capacity),
		list:     list.New(),
		mux:      &sync.Mutex{},
		fifo:     fifo,
	}
}

var _ Cache[string, string] = (*MemoryXIFO[string, string])(nil)
var _ MCache[string, string] = (*MemoryXIFO[string, string])(nil)
var _ HasStats = (*MemoryXIFO[string, string])(nil)
var _ MemoryCache = (*MemoryXIFO[string, string])(nil)

// MemoryXIFO 容量满之后，过期策略为 FIFO 或者 LIFO 的 内存缓存
type MemoryXIFO[K comparable, V any] struct {
	capacity int // 容量
	data     map[K]*list.Element
	list     *list.List
	mux      *sync.Mutex
	fifo     bool // 当为 true 时，是 FIFO，为 false 时是 LIFO/FILO

	destroy func(V) // 可选

	readCnt   atomic.Uint64
	writeCnt  atomic.Uint64
	deleteCnt atomic.Uint64
	hitCnt    atomic.Uint64
}

// Init 用于在创建后，使用前，使用参数重新初始化
//
//	param={"Capacity":10000}
func (m *MemoryXIFO[K, V]) Init(param map[string]any) error {
	if m.capacity == 1 {
		num, err := xmap.GetInt(param, "Capacity")
		if err != nil {
			return err
		}
		if num < 1 {
			return fmt.Errorf("miss valid Capacity in %v", param)
		}
		m.capacity = num
	}
	return nil
}

// SetDestroy 设置销毁对象的方法，可选
func (m *MemoryXIFO[K, V]) SetDestroy(destroy func(V)) {
	m.destroy = destroy
}

func (m *MemoryXIFO[K, V]) IsMemory() bool {
	return true
}

func (m *MemoryXIFO[K, V]) Capacity() int {
	return m.capacity
}

func (m *MemoryXIFO[K, V]) Has(ctx context.Context, key K) (bool, error) {
	_, err := m.Get(ctx, key)
	if err != nil {
		if errors.Is(err, xerror.NotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func (m *MemoryXIFO[K, V]) TTL(ctx context.Context, key K) (time.Duration, error) {
	m.readCnt.Add(1)

	m.mux.Lock()
	defer m.mux.Unlock()

	el, has := m.data[key]
	if !has {
		return 0, nil
	}
	val := el.Value.(*MemValue[K, V])
	if val.Expired() {
		m.list.Remove(el)
		if m.destroy != nil {
			m.destroy(val.Data)
		}
		delete(m.data, key)
		return 0, nil
	}
	ttl := time.Until(val.ExpireAt)
	m.hitCnt.Add(1)
	return max(ttl, 0), nil
}

func (m *MemoryXIFO[K, V]) Expire(ctx context.Context, key K, life time.Duration) error {
	m.writeCnt.Add(1)

	m.mux.Lock()
	defer m.mux.Unlock()

	el, has := m.data[key]
	if !has {
		return xerror.NotFound
	}
	val := el.Value.(*MemValue[K, V])
	if val.Expired() {
		if m.destroy != nil {
			m.destroy(val.Data)
		}
		m.list.Remove(el)
		delete(m.data, key)
		return xerror.NotFound
	}
	val.ExpireAt = time.Now().Add(life)
	elm := m.list.PushBack(val)
	m.data[key] = elm
	if m.list.Len() > m.capacity {
		m.weedOut()
	}
	return nil
}

func (m *MemoryXIFO[K, V]) Get(_ context.Context, key K) (value V, err error) {
	return m.GetNoCtx(key)
}

func (m *MemoryXIFO[K, V]) GetNoCtx(key K) (value V, err error) {
	m.readCnt.Add(1)

	m.mux.Lock()
	defer m.mux.Unlock()
	return m.getLocked(key)
}

func (m *MemoryXIFO[K, V]) getLocked(key K) (v V, rr error) {
	el, has := m.data[key]
	if !has {
		return v, xerror.NotFound
	}
	val := el.Value.(*MemValue[K, V])
	if val.Expired() {
		if m.destroy != nil {
			m.destroy(val.Data)
		}
		m.list.Remove(el)
		delete(m.data, key)
		return v, xerror.NotFound
	}
	m.hitCnt.Add(1)
	return val.Data, nil
}

func (m *MemoryXIFO[K, V]) Set(ctx context.Context, key K, value V, ttl time.Duration) error {
	m.SetNoCtx(key, value, ttl)
	return nil
}

func (m *MemoryXIFO[K, V]) SetNoCtx(key K, value V, ttl time.Duration) {
	m.writeCnt.Add(1)
	m.doSet(key, value, ttl)
}

func (m *MemoryXIFO[K, V]) doSet(key K, value V, ttl time.Duration) {
	now := time.Now()
	cacheVal := &MemValue[K, V]{
		Key:      key,
		Data:     value,
		CreateAt: now,
		ExpireAt: now.Add(ttl),
	}
	m.mux.Lock()
	defer m.mux.Unlock()
	el, has := m.data[key]
	if has {
		if m.destroy != nil {
			old := el.Value.(*MemValue[K, V])
			m.destroy(old.Data)
		}
		el.Value = cacheVal
		return
	}
	elm := m.list.PushBack(cacheVal)
	m.data[key] = elm
	if m.list.Len() > m.capacity {
		m.weedOut()
	}
}

func (m *MemoryXIFO[K, V]) weedOut() {
	var el *list.Element
	if m.fifo {
		el = m.list.Front()
	} else {
		el = m.list.Back()
	}
	if el == nil {
		return
	}
	v := el.Value.(*MemValue[K, V])
	if m.destroy != nil {
		m.destroy(v.Data)
	}
	delete(m.data, v.Key)
	m.list.Remove(el)
}

func (m *MemoryXIFO[K, V]) Delete(_ context.Context, keys ...K) error {
	m.DeleteNoCtx(keys...)
	return nil
}

func (m *MemoryXIFO[K, V]) DeleteNoCtx(keys ...K) {
	if len(keys) == 0 {
		return
	}
	m.deleteCnt.Add(uint64(len(keys)))

	m.mux.Lock()
	defer m.mux.Unlock()
	for _, key := range keys {
		el, has := m.data[key]
		if !has {
			continue
		}
		if m.destroy != nil {
			v := el.Value.(*MemValue[K, V])
			m.destroy(v.Data)
		}
		delete(m.data, key)
		m.list.Remove(el)
	}
}

func (m *MemoryXIFO[K, V]) MSet(_ context.Context, values map[K]V, ttl time.Duration) error {
	m.writeCnt.Add(uint64(len(values)))
	for k, v := range values {
		m.doSet(k, v, ttl)
	}
	return nil
}

func (m *MemoryXIFO[K, V]) MGet(_ context.Context, keys ...K) (map[K]V, error) {
	m.readCnt.Add(uint64(len(keys)))

	m.mux.Lock()
	defer m.mux.Unlock()

	result := make(map[K]V, len(keys))
	for _, key := range keys {
		val, err := m.getLocked(key)
		if err != nil {
			result[key] = val
		}
	}
	return result, nil
}

// Clear 重置、清空所有缓存
func (m *MemoryXIFO[K, V]) Clear() {
	m.mux.Lock()
	defer m.mux.Unlock()

	if m.destroy != nil {
		for el := m.list.Front(); el != nil; el = el.Next() {
			val := el.Value.(*MemValue[K, V])
			m.destroy(val.Data)
		}
	}

	clear(m.data)
	m.data = make(map[K]*list.Element, m.capacity)
	m.list = list.New()
}

func (m *MemoryXIFO[K, V]) Keys() []K {
	m.mux.Lock()
	keys := make([]K, 0, len(m.data))
	for k := range m.data {
		keys = append(keys, k)
	}
	m.mux.Unlock()
	return keys
}

func (m *MemoryXIFO[K, V]) Count() int64 {
	m.mux.Lock()
	c := len(m.data)
	m.mux.Unlock()
	return int64(c)
}

func (m *MemoryXIFO[K, V]) Stats() Stats {
	return Stats{
		Capacity: m.capacity,
		Keys:     m.Count(),
		Read:     m.readCnt.Load(),
		Write:    m.writeCnt.Load(),
		Delete:   m.deleteCnt.Load(),
		Hit:      m.hitCnt.Load(),
	}
}

func (m *MemoryXIFO[K, V]) RangeLocked(fn func(item *MemValue[K, V]) (remove bool, goon bool)) {
	m.mux.Lock()
	defer m.mux.Unlock()

	var e, next *list.Element
	if m.fifo {
		e = m.list.Front()
	} else {
		e = m.list.Back()
	}

	for e != nil {
		if m.fifo {
			next = e.Next()
		} else {
			next = e.Prev()
		}
		kv := e.Value.(*MemValue[K, V])
		remove, goon := fn(kv)
		if remove {
			if m.destroy != nil {
				m.destroy(kv.Data)
			}
			delete(m.data, kv.Key)
			m.list.Remove(e)
			m.deleteCnt.Add(1)
		}
		if !goon {
			return
		}
		e = next
	}
}
