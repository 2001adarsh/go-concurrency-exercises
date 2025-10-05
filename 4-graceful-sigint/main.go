//////////////////////////////////////////////////////////////////////
//
// Given is a mock process which runs indefinitely and blocks the
// program. Right now the only way to stop the program is to send a
// SIGINT (Ctrl-C). Killing a process like that is not graceful, so we
// want to try to gracefully stop the process first.
//
// Change the program to do the following:
//   1. On SIGINT try to gracefully stop the process using
//          `proc.Stop()`
//   2. If SIGINT is called again, just kill the program (last resort)
//

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	exit := make(chan os.Signal, 1)
	signal.Notify(exit, os.Interrupt, syscall.SIGTERM)

	// Create a process
	proc := MockProcess{}

	go func() {
		<-exit
		fmt.Println("\nReceived SIGINT, trying to stop process gracefully. Press Ctrl-C again to force exit.")
		shutdownWithTimeout, shutdownWithCancel := context.WithTimeout(context.Background(), time.Second*5)
		defer shutdownWithCancel()
		cancel()

		select {
		case <-shutdownWithTimeout.Done():
			if errors.Is(shutdownWithTimeout.Err(), context.DeadlineExceeded) {
				fmt.Println("Graceful shutdown timed out, forcing exit.")
			}
			os.Exit(1)

		case <-exit:
			fmt.Println("Received second SIGINT, force exiting.")
			os.Exit(1)
		}
	}()

	// Run the process (blocking)
	proc.Run(ctx)
}
