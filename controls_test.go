package main

import (
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/masgzy/CloudflareST/internal/pause"
	"github.com/masgzy/CloudflareST/task"
)

func TestPauseControls(t *testing.T) {
	for _, action := range []string{"resume", "interrupt"} {
		t.Run(action, func(t *testing.T) {
			ready, done, finished := make(chan struct{}), make(chan struct{}), make(chan struct{})
			close(ready)
			interrupts := make(chan os.Signal, 1)
			press := make(chan struct{}, 1)
			press <- struct{}{}
			restored := make(chan struct{})
			open := func() *keyboard {
				return &keyboard{
					poll: func() (bool, error) {
						select {
						case <-press:
							return true, nil
						default:
							return false, nil
						}
					},
					restore: func() { close(restored) },
				}
			}
			const limit = 750 * time.Millisecond
			go func() {
				defer close(finished)
				controlLoop(ready, done, interrupts, limit, time.Minute, open)
			}()
			defer func() {
				close(done)
				<-finished
				atomic.StoreInt32(&task.GlobalEarlyStop, 0)
			}()
			deadline := time.Now().Add(3 * time.Second)
			for !pause.Active() {
				if time.Now().After(deadline) {
					t.Fatal("pause not observed")
				}
				time.Sleep(5 * time.Millisecond)
			}
			resumed := make(chan struct{})
			go func() { pause.Wait(); close(resumed) }()
			hold := 50 * time.Millisecond
			if action == "resume" {
				hold = limit + 100*time.Millisecond
			}
			select {
			case <-resumed:
				t.Fatal("worker ran or timeout fired during pause")
			case <-time.After(hold):
			}
			if action == "interrupt" {
				interrupts <- os.Interrupt
			} else {
				press <- struct{}{}
			}
			select {
			case <-resumed:
			case <-time.After(3 * time.Second):
				t.Fatal("worker stayed paused")
			}
			if stopped := atomic.LoadInt32(&task.GlobalEarlyStop) != 0; stopped != (action == "interrupt") {
				t.Fatalf("unexpected early stop: %v", stopped)
			}
			select {
			case <-restored:
			case <-time.After(3 * time.Second):
				t.Fatal("terminal not restored after interrupt or resumed timeout")
			}
		})
	}
}
