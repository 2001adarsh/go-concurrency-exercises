//////////////////////////////////////////////////////////////////////
//
// Your video processing service has a freemium model. Everyone has 10
// sec of free processing time on your service. After that, the
// service will kill your process, unless you are a paid premium user.
//
// Beginner Level: 10s max per request
// Advanced Level: 10s max per user (accumulated)
//

package main

import (
	"fmt"
	"sync"
	"time"
)

// User defines the UserModel. Use this to check whether a User is a
// Premium user or not
type User struct {
	ID        int
	IsPremium bool
	TimeUsed  int64 // in seconds
	mu        sync.Mutex
}

// HandleRequest runs the processes requested by users. Returns false
// if process had to be killed
func HandleRequest(process func(), u *User) bool {
	if u.IsPremium {
		process()
		return true
	}

	u.mu.Lock()
	defer u.mu.Unlock()
	if u.TimeUsed >= 10 {
		return false
	}
	remaining := 10 - u.TimeUsed
	fmt.Println(u.ID, remaining)

	timeStart := time.Now()
	processDone := make(chan struct{})
	go func() {
		process()
		close(processDone)
	}()

	select {
	case <-processDone:
		u.TimeUsed += int64(time.Since(timeStart).Seconds())
		return true
	case <-time.After(time.Duration(remaining) * time.Second):

		u.TimeUsed = 11
		return false
	}
}

func main() {
	timeStart := time.Now()
	RunMockServer()
	fmt.Printf("Time elapsed: %v\n", time.Since(timeStart))
}
