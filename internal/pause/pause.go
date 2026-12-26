// Package pause coordinates the CLI's single controller and all measurement workers.
package pause

import "sync/atomic"

// 每次暂停创建独立的等待通道。正常运行时不加锁、不轮询。
var gate atomic.Pointer[chan struct{}]

func Active() bool { return gate.Load() != nil }

func Begin() {
	ch := make(chan struct{})
	gate.CompareAndSwap(nil, &ch)
}

func Resume() {
	if ch := gate.Swap(nil); ch != nil {
		close(*ch)
	}
}

func Wait() {
	for ch := gate.Load(); ch != nil; ch = gate.Load() {
		<-*ch
	}
}
