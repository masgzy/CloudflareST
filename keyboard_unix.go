//go:build linux || darwin || freebsd || openbsd || netbsd || dragonfly

package main

import (
	"os"

	"golang.org/x/sys/unix"
)

func openKeyboard() *keyboard {
	fd := int(os.Stdin.Fd())
	if group, err := unix.IoctlGetInt(fd, unix.TIOCGPGRP); err == nil && group != unix.Getpgrp() {
		return nil // 不接管后台作业的终端
	}
	old, err := unix.IoctlGetTermios(fd, getTermios)
	if err != nil {
		return nil
	}
	mode := *old
	// 不用 raw 模式：保留 ISIG（Ctrl+C / Ctrl+Z）与输出换行转换。
	mode.Lflag &^= unix.ICANON | unix.ECHO
	mode.Cc[unix.VMIN], mode.Cc[unix.VTIME] = 0, 0
	if unix.IoctlSetTermios(fd, setTermios, &mode) != nil {
		return nil
	}
	return &keyboard{
		restore: func() { _ = unix.IoctlSetTermios(fd, setTermios, old) },
		poll: func() (bool, error) {
			var buf [32]byte
			n, err := unix.Read(fd, buf[:])
			if err == unix.EINTR || err == unix.EAGAIN {
				return false, nil
			}
			if err != nil {
				return false, err
			}
			toggle := false
			for _, c := range buf[:n] {
				if c == 'p' || c == 'P' {
					toggle = !toggle
				}
			}
			return toggle, nil
		},
	}
}
