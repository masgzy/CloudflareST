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

//go:build linux

package task

import (
	"syscall"
)

const soMark = 36 // Linux SO_MARK

// setFwmarkControl 返回设置 SO_MARK 的 Control 回调。
// 效果：为套接字设置 firewall mark（fwmark），用于策略路由（Policy Routing）或 iptables/nftables 分流。
// 说明：
//   - 仅 Linux 平台支持；
//   - 若 Fwmark 为 0（默认值），则不设置（no-op）；
//   - 位于 SOL_SOCKET 层。
func setFwmarkControl() func(network, address string, c syscall.RawConn) error {
	if Fwmark == 0 {
		return nil
	}
	return func(network, address string, c syscall.RawConn) error {
		var setErr error
		if ctrlErr := c.Control(func(fd uintptr) {
			setErr = syscall.SetsockoptInt(int(fd), syscall.SOL_SOCKET, soMark, Fwmark)
		}); ctrlErr != nil {
			return ctrlErr
		}
		return setErr
	}
}
