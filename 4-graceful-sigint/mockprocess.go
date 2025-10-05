//////////////////////////////////////////////////////////////////////
//
// DO NOT EDIT THIS PART
// Your task is to edit `main.go`
//

package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// MockProcess for example
type MockProcess struct {
	mu        sync.Mutex
	isRunning bool
}

// Run will start the process
func (m *MockProcess) Run(ctx context.Context) {
	m.mu.Lock()
	m.isRunning = true
	m.mu.Unlock()

	fmt.Print("Process running..")
	for {
		select {
		case <-ctx.Done():
			m.mu.Lock()
			m.isRunning = false
			m.mu.Unlock()
			fmt.Print("\nStopping process..")
			for {
				fmt.Print(".")
				time.Sleep(1 * time.Second)
			}
		default:
			fmt.Print(".")
			time.Sleep(1 * time.Second)
		}
	}
}

// Stop tries to gracefully stop the process, in this mock example
// this will not succeed
func (m *MockProcess) Stop() {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.isRunning {
		log.Fatal("Cannot stop a process which is not running")
	}

	fmt.Print("\nStopping process..")
	for {
		fmt.Print(".")
		time.Sleep(1 * time.Second)
	}
}
