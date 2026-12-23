// Dev probe. Signal readiness and shutdown through files instead of a server.
package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)
	if err := os.WriteFile("ready-"+version, []byte(fmt.Sprint(os.Getpid())), 0600); err != nil {
		panic(err)
	}
	tick := time.NewTicker(25 * time.Millisecond)
	defer tick.Stop()
	timeout := time.After(45 * time.Second)
	for {
		select {
		case <-interrupt:
			if err := os.WriteFile("drained-"+version, []byte("ok"), 0600); err != nil {
				panic(err)
			}
			return
		case <-tick.C:
			if _, err := os.Stat("stop"); err == nil {
				return
			}
		case <-timeout:
			return
		}
	}
}
