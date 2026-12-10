package main

import (
	"errors"
	"sync"
	"time"
)

type Bucket struct {
	tokens float64
	last   time.Time
}

type Snapshot struct {
	Allowed       int
	Rejected      int
	RejectedByKey map[string]int
}

type Limiter struct {
	mu            sync.Mutex
	rate          float64
	burst         float64
	buckets       map[string]*Bucket
	rejectedByKey map[string]int
	allowed       int
	rejected      int
	now           func() time.Time
}

func NewLimiter(rate float64, burst int) (*Limiter, error) {
	if rate <= 0 {
		return nil, errors.New("rate must be positive")
	}
	if burst <= 0 {
		return nil, errors.New("burst must be positive")
	}
	return &Limiter{
		rate:          rate,
		burst:         float64(burst),
		buckets:       make(map[string]*Bucket),
		rejectedByKey: make(map[string]int),
		now:           time.Now,
	}, nil
}

func (l *Limiter) Allow(key string) bool {
	return l.AllowN(key, 1)
}

func (l *Limiter) AllowN(key string, n float64) bool {
	if n <= 0 {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[key]
	if !ok {
		b = &Bucket{tokens: l.burst, last: l.now()}
		l.buckets[key] = b
	}
	now := l.now()
	elapsed := now.Sub(b.last).Seconds()
	if elapsed > 0 {
		b.tokens = minFloat(l.burst, b.tokens+elapsed*l.rate)
		b.last = now
	}
	if b.tokens >= n {
		b.tokens -= n
		l.allowed++
		return true
	}
	l.rejected++
	l.rejectedByKey[key]++
	return false
}

func (l *Limiter) Snapshot() Snapshot {
	l.mu.Lock()
	defer l.mu.Unlock()
	byKey := make(map[string]int, len(l.rejectedByKey))
	for k, v := range l.rejectedByKey {
		byKey[k] = v
	}
	return Snapshot{Allowed: l.allowed, Rejected: l.rejected, RejectedByKey: byKey}
}

func minFloat(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}
