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
	"context"
	_ "embed"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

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
	stopOnInterrupt := make(chan struct{})
	interrupts := make(chan os.Signal, 2)
	signal.Notify(interrupts, os.Interrupt)
	go func() {
		select {
		case <-stopOnInterrupt:
			return
		case <-interrupts:
			if utils.IsTerminal() {
				fmt.Println()
			}
			utils.Info("收到中断信号，正在停止测速并结算当前结果…")
			atomic.StoreInt32(&task.GlobalEarlyStop, 1)
		}
		// 第一次 Ctrl+C 请求正常结算；再次按下则立即退出。
		select {
		case <-stopOnInterrupt:
			return
		case <-interrupts:
			os.Exit(130)
		}
	}()

	// 如果设置了程序超时时间，启动超时处理 goroutine
	if task.ProgramTimeout > 0 {
		utils.Info("程序超时时间: %d 秒", task.ProgramTimeout)
		ctx, cancel := context.WithTimeout(context.Background(), time.Duration(task.ProgramTimeout)*time.Second)
		defer cancel()
		go func() {
			<-ctx.Done()
			if ctx.Err() != context.DeadlineExceeded {
				return // main 正常结束时 cancel 触发，不是超时，直接退出 goroutine
			}
			if utils.IsTerminal() {
				fmt.Println()
			}
			utils.Info("程序运行超时，正在结算结果并退出...")
			// 置停止标志后，测速各环节（延迟测速循环/下载测速循环）都会尽快收敛，
			// 主流程会继续走完 ExportCsv + Print，保证已测得的结果不丢失。
			atomic.StoreInt32(&task.GlobalEarlyStop, 1)
			// 兑底看门狗：正常情况下主流程会先自然退出；万一卡死则强制退出，避免 -timeout 失效。
			// 时间取 下载测速超时的 2 倍 + 30 秒，且不少于 2 分钟。
			watchdog := 2*task.Timeout + 30*time.Second
			if watchdog < 2*time.Minute {
				watchdog = 2 * time.Minute
			}
			time.Sleep(watchdog)
			utils.Warn("结算超时，强制退出（结果可能未完整写入）。")
			// 退出码 2：超时兜底与正常完成（0）区分开，脚本调用方可感知
			os.Exit(2)
		}()
	}

	// 如果设置了绑定接口，输出提示
	if task.BindIntf != "" {
		utils.Info("绑定网络接口: %s", task.BindIntf)
	}

	// 开始延迟测速 + 过滤延迟/丢包
	pingData := task.NewPing().Run().FilterDelay().FilterLossRate()
	// 强制获取机场三字码（-getcolo，仅 TCPing 模式生效；TCPing 默认不产生 HTTP 请求，地区码为空）
	pingData = task.TestGetColo(pingData)
	// 开始下载测速
	speedData := task.TestDownloadSpeed(pingData)
	csvErr := utils.ExportCsv(speedData)
	speedData.Print()
	signal.Stop(interrupts)
	close(stopOnInterrupt)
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
