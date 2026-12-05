package task

import (
	"testing"
	"unsafe"
)

// TestAtomicInt64Alignment 保证 DownloadProgress 中被 atomic 操作的 64 位字段
// 在任何架构（尤其是 32 位 armv7）上都满足 8 字节对齐要求。
// 回归 issue #2: unaligned 64-bit atomic operation。
func TestAtomicInt64Alignment(t *testing.T) {
	off := unsafe.Offsetof(DownloadProgress{}.currentSpeed)
	if off%8 != 0 {
		t.Fatalf("DownloadProgress.currentSpeed 偏移量 %d 不是 8 的倍数，32 位平台会触发 unaligned 64-bit atomic panic", off)
	}
}
