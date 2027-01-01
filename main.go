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

package main

import (
	_ "embed"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/masgzy/CloudflareST/internal/cli"
	"github.com/masgzy/CloudflareST/task"
	"github.com/masgzy/CloudflareST/utils"
)

//go:embed statement.txt
var licenseContent string

var version string

func main() { os.Exit(run()) }

func run() int {
	restore := utils.PrepareConsole()
	defer restore()

	if run, code := cli.Parse(os.Args[1:], version); !run {
		return code
	}
	fmt.Println(utils.Out.Title.Render("# CloudflareST"), utils.Out.Number.Render(version))
	checkFirstRun()

	// 随机源已统一 crypto/rand（B-3），无需再显式播种
	task.ValidateBindIntf() // 验证绑定接口参数是否有效
	if err := task.ValidateFwmark(); err != nil {
		utils.Error("%v", err)
		return 1
	}
	ready := make(chan struct{})
	stopControls := startControls(ready)

	// 如果设置了绑定接口，输出提示
	if task.BindIntf != "" {
		utils.Info("绑定网络接口: %s", task.BindIntf)
	}

	// 如果设置了 fwmark，输出提示
	if task.Fwmark != 0 {
		if runtime.GOOS != "linux" {
			utils.Tip("选项仅在 Linux 平台生效（当前系统为 %s），将不会起作用。", runtime.GOOS)
		} else {
			utils.Info("Socket Mark (fwmark): %d (0x%x)", task.Fwmark, task.Fwmark)
		}
	}

	// 开始延迟测速 + 过滤延迟/丢包
	ping := task.NewPing()
	close(ready) // IP 输入校验完成后再修改终端模式，避免错误退出时无法恢复。
	pingData := ping.Run().FilterDelay().FilterLossRate()
	// 强制获取机场三字码（-getcolo，仅 TCPing 模式生效；TCPing 默认不产生 HTTP 请求，地区码为空）
	pingData = task.TestGetColo(pingData)
	// 开始下载测速
	speedData := task.TestDownloadSpeed(pingData)
	csvErr := utils.ExportCsv(speedData)
	speedData.Print()
	stopControls()
	if csvErr != nil {
		utils.Error("%v", csvErr)
		endPrint()
		return 1
	}
	endPrint()
	return 0
}

// 根据情况选择退出方式（针对 Windows）
func endPrint() {
	if utils.NoPrintResult() { // 如果不需要打印测速结果，则直接退出
		return
	}
	if runtime.GOOS == "windows" { // 如果是 Windows 系统，则需要按下 回车键 或 Ctrl+C 退出（避免通过双击运行时，测速完毕后直接关闭）
		utils.Tip("按下 回车键 或 Ctrl+C 退出。")
		_, _ = fmt.Scanln()
	}
}

// 首次运行时输出声明并删除标记文件。
func checkFirstRun() {
	firstRunFile := ".first_run"
	if _, err := os.Stat(firstRunFile); err == nil {
		for _, line := range strings.Split(strings.TrimSpace(licenseContent), "\n") {
			fmt.Println(utils.Out.Highlight(line))
		}
		fmt.Println()
		if err := os.Remove(firstRunFile); err != nil {
			utils.Warn("无法移除首次运行标记 %s: %v", firstRunFile, err)
		}
	}
}
