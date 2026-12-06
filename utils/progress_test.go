package utils

import (
	"sync"
	"testing"
)

// TestBarConcurrentDone 回归 B-5（mod-3.8）：
// 并发调用 Done() 不应触发 close of closed channel panic。
// 此前 Done() 的「isCompleted 检查 → setCompleted → close」三步之间存在
// TOCTOU 竞态窗口，多个 goroutine 同时收尾进度条时可能双双 close。
func TestBarConcurrentDone(t *testing.T) {
	bar := NewPingBar(10)
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			bar.Done()
		}()
	}
	wg.Wait()
	// 收尾后再 Update / Done 均应安全无操作
	bar.Update(5, "test", "test")
	bar.Done()
}

// TestBarPrintNumNotPolluted 回归 B-6：Print() 多次调用不应被第一次的数量改写全局
// （PrintNum 全局污染的回归保障在 csv_test.go 中另有覆盖，这里保证并发收尾无 panic）
func TestBarRepeatedUpdateAfterDone(t *testing.T) {
	bar := NewDownloadBar(1)
	bar.Update(1, "1|0", "完成")
	bar.Done()
	bar.Update(1, "1|0", "完成") // 完成后更新应被忽略
}
