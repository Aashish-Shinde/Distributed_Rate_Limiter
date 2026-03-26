package main

import (
	"sync"
	"time"
)

type TokenBucket struct {
	capacity   int
	tokens     int
	refillRate int
	lastRefill time.Time
	mutex      sync.Mutex
}

func NewTokenBucket(capacity, refillRate int) *TokenBucket {
	return &TokenBucket{
		capacity:   capacity,
		tokens:     capacity,
		refillRate: refillRate,
		lastRefill: time.Now(),
	}
}

func (tb *TokenBucket) Allow() bool {

	tb.mutex.Lock()
	defer tb.mutex.Unlock()

	now := time.Now()

	timepassed := now.Sub(tb.lastRefill)

	tokensToAdd := int(timepassed / time.Duration(tb.refillRate))

	if tokensToAdd > 0 {

		tb.tokens += tokensToAdd

		if tb.tokens > tb.capacity {
			tb.tokens = tb.capacity
		}

		tb.lastRefill = tb.lastRefill.Add(time.Duration(tokensToAdd) * time.Duration(tb.refillRate))
	}

	if tb.tokens > 0 {
		tb.tokens--
		return true
	}
	return false
}
