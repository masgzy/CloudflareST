package main

import (
	"fmt"
	"os"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/masgzy/CloudflareST/internal/pause"
	"github.com/masgzy/CloudflareST/task"
	"github.com/masgzy/CloudflareST/utils"
	"golang.org/x/term"
)

type keyboard struct {
	poll    func() (toggle bool, err error)
	restore func()
}

func startControls(ready <-chan struct{}) func() {
	done, finished := make(chan struct{}), make(chan struct{})
	interrupts := make(chan os.Signal, 2)
	signal.Notify(interrupts, os.Interrupt)
	limit := time.Duration(task.ProgramTimeout) * time.Second
	if limit > 0 {
		utils.Info("程序超时时间: %d 秒", task.ProgramTimeout)
	}
	watchdog := 2*task.Timeout + 30*time.Second
	if watchdog < 2*time.Minute {
		watchdog = 2 * time.Minute
	}
	go func() {
		defer close(finished)
		defer signal.Stop(interrupts)
		controlLoop(ready, done, interrupts, limit, watchdog, func() *keyboard {
			if !utils.IsTerminal() || !term.IsTerminal(int(os.Stdin.Fd())) {
				return nil
			}
			signal.Notify(interrupts, syscall.SIGTERM)
			return openKeyboard()
		})
	}()
	return func() { close(done); <-finished }
}

// 所有键盘、信号和计时事件串行处理。暂停时停掉计时器，继续时仅计剩余时间。
func controlLoop(ready, done <-chan struct{}, interrupts <-chan os.Signal, remaining, watchdog time.Duration, open func() *keyboard) {
	var timer *time.Timer
	var timeout, ticks, forceExit <-chan time.Time
	var deadline time.Time
	arm := func() {
		deadline = time.Now().Add(remaining)
		timer = time.NewTimer(remaining)
		timeout = timer.C
	}
	if remaining > 0 {
		arm()
	}
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()

	var keys *keyboard
	var ticker *time.Ticker
	cleanup := func() {
		if keys != nil {
			ticker.Stop()
			ticks = nil
			keys.restore()
			keys = nil
		}
		pause.Resume()
	}
	defer cleanup()
	interrupted := false
	for {
		select {
		case <-done:
			return
		case <-ready:
			ready = nil
			keys = open()
			if keys != nil {
				utils.Tip("P 暂停/继续 · Ctrl+C 停止并保存结果")
				ticker = time.NewTicker(50 * time.Millisecond)
				ticks = ticker.C
			}
		case <-ticks:
			toggle, err := keys.poll()
			if err != nil {
				if pause.Active() && remaining > 0 {
					arm()
				}
				cleanup()
				continue
			}
			if !toggle {
				continue
			}
			if pause.Active() {
				if remaining > 0 {
					arm()
				}
				pause.Resume()
			} else {
				if timeout != nil {
					left := time.Until(deadline)
					if left <= 0 {
						continue
					}
					timer.Stop()
					timeout, remaining = nil, left
				}
				pause.Begin()
			}
		case sig := <-interrupts:
			if sig == syscall.SIGTERM {
				cleanup()
				os.Exit(143)
			}
			if interrupted {
				cleanup()
				os.Exit(130)
			}
			interrupted = true
			ready, timeout = nil, nil
			atomic.StoreInt32(&task.GlobalEarlyStop, 1)
			cleanup()
			if utils.IsTerminal() {
				fmt.Println()
			}
			utils.Info("收到中断信号，正在停止测速并结算当前结果…")
		case <-timeout:
			ready, timeout = nil, nil
			atomic.StoreInt32(&task.GlobalEarlyStop, 1)
			cleanup()
			if utils.IsTerminal() {
				fmt.Println()
			}
			utils.Info("程序运行超时，正在结算结果并退出...")
			forceExit = time.After(watchdog)
		case <-forceExit:
			utils.Warn("结算超时，强制退出（结果可能未完整写入）。")
			os.Exit(2)
		}
	}
}
