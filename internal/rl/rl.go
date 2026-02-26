package rl

import (
	"sync"
	"time"
)

type Limiter struct {
	mu     sync.Mutex
	tokens float64
	cap    float64
	rate   float64
	last   time.Time
}

func New(ratePerSec int) *Limiter {
	cap := float64(ratePerSec)
	return &Limiter{
		tokens: cap,
		cap:    cap,
		rate:   float64(ratePerSec) / float64(time.Second),
		last:   time.Now(),
	}
}

func (l *Limiter) Allow() bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	elapsed := now.Sub(l.last)
	l.last = now

	l.tokens += float64(elapsed) * l.rate
	if l.tokens > l.cap {
		l.tokens = l.cap
	}

	if l.tokens < 1 {
		return false
	}
	l.tokens--
	return true
}

type Map struct {
	mu       sync.Mutex
	limiters map[string]*Limiter
	rate     int
}

func NewMap(ratePerSec int) *Map {
	return &Map{
		limiters: make(map[string]*Limiter),
		rate:     ratePerSec,
	}
}

func (m *Map) Get(key string) *Limiter {
	m.mu.Lock()
	defer m.mu.Unlock()
	l, ok := m.limiters[key]
	if !ok {
		l = New(m.rate)
		m.limiters[key] = l
	}
	return l
}

func (m *Map) Delete(key string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.limiters, key)
}
