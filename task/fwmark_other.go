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

//go:build !linux || android

package task

import "syscall"

// ValidateFwmark 非 Linux 平台不设置 SO_MARK，由主程序提示选项无效。
func ValidateFwmark() error {
	return nil
}

// setFwmarkControl 非 Linux 平台没有 SO_MARK 等价选项，
// 返回 nil，chainControl 会自动跳过 nil 回调。
func setFwmarkControl() func(network, address string, c syscall.RawConn) error {
	return nil
}
