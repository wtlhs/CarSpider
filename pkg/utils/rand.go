package utils

import (
	"math/rand"
	"sync"
	"time"
)

// rng is a thread-safe random number generator initialized once at startup
var (
	rng     *rand.Rand
	rngOnce sync.Once
	rngMu   sync.Mutex
)

// initRNG initializes the random number generator once
func initRNG() {
	rngOnce.Do(func() {
		rng = rand.New(rand.NewSource(time.Now().UnixNano()))
	})
}

// RandFloat64 returns a random float64 in [0.0, 1.0) in a thread-safe manner
func RandFloat64() float64 {
	initRNG()
	rngMu.Lock()
	defer rngMu.Unlock()
	return rng.Float64()
}

// RandInt63n returns a random int64 in [0, n) in a thread-safe manner
func RandInt63n(n int64) int64 {
	initRNG()
	rngMu.Lock()
	defer rngMu.Unlock()
	return rng.Int63n(n)
}

// RandIntn returns a random int in [0, n) in a thread-safe manner
func RandIntn(n int) int {
	initRNG()
	rngMu.Lock()
	defer rngMu.Unlock()
	return rng.Intn(n)
}
