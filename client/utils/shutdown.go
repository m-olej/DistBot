package utils

import (
	"sync"
)

type ShutdownManager struct {
	mu      sync.Mutex
	cleaner []func() // list of cleanup functions
}

// initializer
func NewShutdownManager() *ShutdownManager {
	return &ShutdownManager{
		cleaner: make([]func(), 0),
	}
}

func (sm *ShutdownManager) Add(fn func()) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	// Prepend to array to mimic LIFO behavior (like defer)
	sm.cleaner = append([]func(){fn}, sm.cleaner...)
}

// Execute runs all registered cleanup functions safely.
func (sm *ShutdownManager) Execute() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	for _, fn := range sm.cleaner {
		// Wrap in a func with recover() so if one cleanup panics,
		// it doesn't prevent the rest from running!
		func() {
			defer func() {
				if r := recover(); r != nil {
					println("Error during cleanup: ", r)
				}
			}()
			fn()
		}()
	}
	println("Distclient shutdown")
}
