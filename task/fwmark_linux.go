// CloudflareST - Cloudflare CDN IP 延迟和速度测试工具
// Copyright (C) 2019-2026 XIU2 <https://github.com/XIU2>
// Copyright (C) 2020-2026 masgzy <https://github.com/masgzy>
//
// 本程序基于 XIU2/CloudflareSpeedTest 修改，使用 GPL-3.0 协议开源。
// 完整许可证文本见项目根目录 LICENSE 文件。
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

//go:build linux && !android

package task

import (
	"errors"
	"fmt"
	"syscall"
)

const soMark = syscall.SO_MARK

// ValidateFwmark 在测速开始前用未连接的 TCP socket 验证 SO_MARK 是否可用。
// 不发送任何网络数据，避免权限/内核错误被当作所有目标均不可达。
func ValidateFwmark() error {
	return validateFwmark(Fwmark, probeFwmark)
}

func validateFwmark(mark uint32, probe func(uint32) error) error {
	if mark == 0 {
		return nil
	}
	if err := probe(mark); err != nil {
		return fwmarkError(mark, err)
	}
	return nil
}

func probeFwmark(mark uint32) error {
	fd, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, syscall.IPPROTO_TCP)
	if errors.Is(err, syscall.EAFNOSUPPORT) || errors.Is(err, syscall.EPROTONOSUPPORT) {
		// 同时支持只启用 IPv6 协议栈的系统。
		fd, err = syscall.Socket(syscall.AF_INET6, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, syscall.IPPROTO_TCP)
	}
	if err != nil {
		return fmt.Errorf("创建检查用 TCP socket 失败：%w", err)
	}
	defer syscall.Close(fd)
	// SetsockoptInt 最终写入 int32；即使在 32 位平台 int(mark) 为负，
	// 也会保留 SO_MARK 所需的完整 32 位位模式。
	return syscall.SetsockoptInt(fd, syscall.SOL_SOCKET, soMark, int(mark))
}

func fwmarkError(mark uint32, err error) error {
	if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
		return fmt.Errorf("设置 SO_MARK [-fwm/--fwmark] 0x%x 失败：需要 CAP_NET_ADMIN（Linux 5.17 起也可用 CAP_NET_RAW），请检查权限及系统安全策略：%w", mark, err)
	}
	return fmt.Errorf("设置 SO_MARK [-fwm/--fwmark] 0x%x 失败：%w", mark, err)
}

// setFwmarkControl 返回设置 SO_MARK 的 Control 回调。
// 效果：为套接字设置 firewall mark（fwmark），用于策略路由（Policy Routing）或 iptables/nftables 分流。
// 说明：
//   - 仅 Linux 平台支持；
//   - 若 Fwmark 为 0（默认值），则不设置（no-op）；
//   - 位于 SOL_SOCKET 层。
func setFwmarkControl() func(network, address string, c syscall.RawConn) error {
	mark := Fwmark
	if mark == 0 {
		return nil
	}
	return func(network, address string, c syscall.RawConn) error {
		var setErr error
		if ctrlErr := c.Control(func(fd uintptr) {
			setErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, soMark, int(mark))
		}); ctrlErr != nil {
			return fwmarkError(mark, ctrlErr)
		}
		if setErr != nil {
			return fwmarkError(mark, setErr)
		}
		return nil
	}
}
