package main

import (
	"os"
	"unsafe"

	"golang.org/x/sys/windows"
)

// 直接取控制台输入事件，不改行输入和 Ctrl+C 模式，也不遗留阻塞的读协程。
func openKeyboard() *keyboard {
	h := windows.Handle(os.Stdin.Fd())
	read := windows.NewLazySystemDLL("kernel32.dll").NewProc("ReadConsoleInputW")
	if read.Find() != nil {
		return nil
	}
	return &keyboard{
		restore: func() {},
		poll: func() (bool, error) {
			state, err := windows.WaitForSingleObject(h, 0)
			if err != nil || state != windows.WAIT_OBJECT_0 {
				return false, err
			}
			// INPUT_RECORD：4 字节类型/填充，随后为 16 字节 KEY_EVENT_RECORD 或其他事件。
			var events [32]struct {
				kind, padding           uint16
				down                    int32
				repeat, key, scan, char uint16
				modifiers               uint32
			}
			var n uint32
			ok, _, callErr := read.Call(uintptr(h), uintptr(unsafe.Pointer(&events[0])), uintptr(len(events)), uintptr(unsafe.Pointer(&n)))
			if ok == 0 {
				return false, callErr
			}
			toggle := false
			for _, e := range events[:n] {
				if e.kind == 1 && e.down != 0 && (e.char == 'p' || e.char == 'P') {
					toggle = !toggle
				}
			}
			return toggle, nil
		},
	}
}
