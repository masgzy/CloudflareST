// CloudflareST - Cloudflare CDN IP 延迟和速度测试工具
// Copyright (C) 2019-2026 XIU2 <https://github.com/XIU2>
// Copyright (C) 2024-2026 GuangYu-yu <https://github.com/GuangYu-yu> (HSV 渐变进度条算法)
// Copyright (C) 2020-2026 masgzy <https://github.com/masgzy>
//
// 本程序基于 XIU2/CloudflareSpeedTest 修改，HSV 渐变进度条算法借鉴自
// GuangYu-yu/CloudflareST-Rust，使用 GPL-3.0 协议开源。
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

package utils

import (
	"errors"
	"fmt"
	"math"

	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/charmbracelet/lipgloss"
	"github.com/masgzy/CloudflareST/internal/pause"
	"golang.org/x/term"
)

// 进度条配置常量
const (
	refreshIntervalMs    = 100
	nonTTYRefreshMs      = 1000 // 非 TTY 模式刷新间隔（毫秒），避免管道输出刷屏
	terminalDefaultWidth = 80   // 默认终端宽度
)

// globalProgressStop 全局进度条停止标志
var globalProgressStop int32 = 0

// StopAllProgress 停止所有进度条
func StopAllProgress() {
	atomic.StoreInt32(&globalProgressStop, 1)
}

// IsProgressStopped 检查是否已停止
func IsProgressStopped() bool {
	return atomic.LoadInt32(&globalProgressStop) == 1
}

// TextData 文本数据
type TextData struct {
	pos    int
	msg    string
	prefix string
}

// BarInner 进度条内部结构
type BarInner struct {
	text     *TextData
	textMu   sync.RWMutex
	done     bool // 改名为 done
	doneMu   sync.RWMutex
	total    int
	startStr string
	endStr   string
}

// Bar 进度条
type Bar struct {
	inner    *BarInner
	stopChan chan struct{}
	finished chan struct{}
	isTTY    bool // 是否为终端输出
}

// NewBar 创建新的进度条
func NewBar(count int, startStr, endStr string) *Bar {
	inner := &BarInner{
		text: &TextData{
			pos:    0,
			msg:    "",
			prefix: "",
		},
		done:     false,
		total:    count,
		startStr: startStr,
		endStr:   endStr,
	}

	bar := &Bar{
		inner:    inner,
		stopChan: make(chan struct{}),
		finished: make(chan struct{}),
		isTTY:    IsTerminal(),
	}

	// 启动渲染协程
	go bar.runRenderLoop()

	return bar
}

// runRenderLoop 渲染循环
func (b *Bar) runRenderLoop() {
	defer close(b.finished)
	interval := refreshIntervalMs
	if !b.isTTY {
		interval = nonTTYRefreshMs
	}
	ticker := time.NewTicker(time.Duration(interval) * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-b.stopChan:
			b.renderOnce()
			if b.isTTY {
				fmt.Println()
			}
			return
		case <-ticker.C:
			if IsProgressStopped() {
				return
			}
			b.renderOnce()
		}
	}
}

// isCompleted 检查是否完成
func (bi *BarInner) isCompleted() bool {
	bi.doneMu.RLock()
	defer bi.doneMu.RUnlock()
	return bi.done
}

// markCompleted 原子完成状态转换：仅首次调用返回 true（B-5）。
// 此前 Done() 先 isCompleted() 检查再 setCompleted(true)，两步之间存在 TOCTOU
// 竞态窗口：并发双调用会双双通过检查并各自 close(stopChan) →
// panic: close of closed channel。改由互斥锁保证状态转换只发生一次。
func (bi *BarInner) markCompleted() bool {
	bi.doneMu.Lock()
	defer bi.doneMu.Unlock()
	if bi.done {
		return false
	}
	bi.done = true
	return true
}

// renderOnce 执行一次渲染
func (b *Bar) renderOnce() {
	b.inner.textMu.RLock()
	textSnapshot := *b.inner.text
	b.inner.textMu.RUnlock()

	currentPos := textSnapshot.pos
	total := b.inner.total
	if total < 1 {
		total = 1
	}

	if currentPos < 0 {
		currentPos = 0
	}
	if currentPos > total {
		currentPos = total
	}
	width := 0
	if b.isTTY {
		width = getTerminalWidth()
	}
	description := strings.TrimSpace(b.inner.startStr + textSnapshot.prefix + b.inner.endStr)
	if b.isTTY && pause.Active() {
		description = "已暂停 · P 继续"
	}
	output := progressLine(currentPos, total, textSnapshot.msg, description, width)
	if b.isTTY {
		output = "\r" + output
	} else {
		output += "\n"
	}

	// 输出到终端；下游（如管道）已关闭时安全退出，避免空转与刷屏（B11）
	if _, err := os.Stdout.WriteString(output); err != nil {
		handleStdoutWriteError(err)
	}
}

// handleStdoutWriteError 处理进度条写入失败（B11：BrokenPipe 安全退出）。
// 说明：对 stdout（fd 1）的 EPIPE，Go 运行时会直接以 SIGPIPE 终止进程
// （os/signal 无法拦截），因此这里的 EPIPE 分支主要覆盖非标准 fd 场景；
// 无论走到哪个分支，都保证不打印堆栈、不残留渲染协程。
func handleStdoutWriteError(err error) {
	if errors.Is(err, syscall.EPIPE) {
		StopAllProgress()
		os.Exit(0)
	}
}

// width=0 表示输出到管道，只打印计数、百分比和状态。
func progressLine(pos, total int, msg, description string, width int) string {
	progress := float64(pos) / float64(total)
	percent := fmt.Sprintf("%3.0f%%", progress*100)
	count := Out.Number.Render(msg)
	label := Out.Info.Render(description)
	if description == "完成" {
		label = Out.Success.Render("OK 完成")
		description = "OK 完成"
	}
	n := width - displayWidth(msg) - displayWidth(description) - len(percent) - 4
	bar := ""
	if n >= 4 {
		filled := int(progress * float64(n))
		bar = gradientProgress(filled, n) + Out.Muted.Render(strings.Repeat("░", n-filled)) + " "
	}
	line := strings.TrimSpace(count + " " + bar + Out.Number.Render(percent) + " " + label)
	if width > 0 && n < 4 {
		plain := strings.TrimSpace(msg + " " + percent + " " + description)
		if displayWidth(plain) >= width {
			return Out.Number.Render(percent)
		}
		line += strings.Repeat(" ", width-1-displayWidth(plain))
	}
	return line
}

// gradientProgress 用 Catppuccin 官方调色板中的语义色绘制进度渐变。
// 颜色沿整条进度槽固定分布，进度增加时逐步显露后续颜色。
func gradientProgress(filled, width int) string {
	if filled <= 0 || width <= 0 {
		return ""
	}
	if filled > width {
		filled = width
	}
	colors := Out.ProgressColors
	if len(colors) < 2 {
		return Out.Success.Render(strings.Repeat("█", filled))
	}
	anchors := make([][3]float64, len(colors))
	for i, value := range colors {
		if len(value) != 7 || value[0] != '#' {
			return Out.Success.Render(strings.Repeat("█", filled))
		}
		var r, g, b uint64
		if _, err := fmt.Sscanf(value[1:], "%02x%02x%02x", &r, &g, &b); err != nil {
			return Out.Success.Render(strings.Repeat("█", filled))
		}
		anchors[i] = [3]float64{float64(r), float64(g), float64(b)}
	}
	var out strings.Builder
	for i := 0; i < filled; i++ {
		position := 0.0
		if width > 1 {
			position = float64(i) / float64(width-1) * float64(len(anchors)-1)
		}
		segment := int(math.Floor(position))
		if segment >= len(anchors)-1 {
			segment = len(anchors) - 2
		}
		fraction := position - float64(segment)
		var rgb [3]int
		for channel := range rgb {
			rgb[channel] = int(math.Round(anchors[segment][channel]*(1-fraction) + anchors[segment+1][channel]*fraction))
		}
		style := Out.Title.Foreground(lipgloss.Color(fmt.Sprintf("#%02x%02x%02x", rgb[0], rgb[1], rgb[2]))).Bold(false)
		out.WriteString(style.Render("█"))
	}
	return out.String()
}

func getTerminalWidth() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return terminalDefaultWidth
	}
	return width
}

// Update 更新进度和消息
func (b *Bar) Update(pos int, msg string, prefix string) {
	if b.inner.isCompleted() || IsProgressStopped() {
		return
	}

	b.inner.textMu.Lock()
	b.inner.text.pos = pos
	b.inner.text.msg = msg
	b.inner.text.prefix = prefix
	b.inner.textMu.Unlock()
}

// Done 完成进度条
func (b *Bar) Done() {
	if b.inner.markCompleted() {
		close(b.stopChan)
	}
	<-b.finished
}

// NewPingBar 创建延迟测速进度条
func NewPingBar(count int) *Bar {
	return NewBar(count, "", "")
}

// NewDownloadBar 创建下载测速进度条
func NewDownloadBar(count int) *Bar {
	return NewBar(count, "", "")
}
