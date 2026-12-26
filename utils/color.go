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

package utils

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	catppuccin "github.com/catppuccin/go"
	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"
	"golang.org/x/term"
)

// Theme 的每套样式独立绑定 stdout 或 stderr。
type Theme struct {
	Title, Body, Muted, Success, Warn, Error, Path, Number, Info, Keyword lipgloss.Style
	ProgressColors                                                        []string
	Color                                                                 bool
}

func colorEnabled(mode string, tty bool) bool {
	if os.Getenv("NO_COLOR") != "" || strings.EqualFold(os.Getenv("TERM"), "dumb") || os.Getenv("CLICOLOR") == "0" || mode == "never" {
		return false
	}
	if mode == "always" {
		return true
	}
	for _, k := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
		if v := os.Getenv(k); v != "" && v != "0" {
			return true
		}
	}
	return tty
}

// 只读取终端提供的背景提示，不向终端发送查询，也不读取 stdin。
func lightBackground() bool {
	v := os.Getenv("COLORFGBG")
	i := strings.LastIndexByte(v, ';')
	if i < 0 {
		return false
	}
	switch strings.TrimSpace(v[i+1:]) {
	case "7", "15":
		return true
	}
	return false
}

func newTheme(file *os.File, mode, flavor string) Theme {
	palette := catppuccin.Mocha
	if flavor == "latte" || (flavor == "auto" && lightBackground()) {
		palette = catppuccin.Latte
	}
	tty := term.IsTerminal(int(file.Fd()))
	enabled := colorEnabled(mode, tty)
	r := lipgloss.NewRenderer(file)
	// 仅显式强制彩色时覆盖色深；自动模式保留每个流的探测结果。
	switch {
	case !enabled:
		r.SetColorProfile(termenv.Ascii)
	case colorEnabled(mode, false):
		r.SetColorProfile(termenv.TrueColor)
	default:
		enabled = r.ColorProfile() != termenv.Ascii
	}
	style := func(c catppuccin.Color) lipgloss.Style {
		return r.NewStyle().Foreground(lipgloss.Color(c.Hex)).TabWidth(-1)
	}
	return Theme{
		Title: style(palette.Mauve()).Bold(true), Body: style(palette.Text()), Muted: style(palette.Subtext0()),
		Success: style(palette.Green()).Bold(true), Warn: style(palette.Peach()).Bold(true), Error: style(palette.Red()).Bold(true),
		Path: style(palette.Blue()), Number: style(palette.Yellow()), Info: style(palette.Sky()), Keyword: style(palette.Pink()).Bold(true),
		ProgressColors: []string{palette.Green().Hex, palette.Teal().Hex, palette.Sky().Hex, palette.Sapphire().Hex, palette.Mauve().Hex},
		Color:          enabled,
	}
}

var Out = newTheme(os.Stdout, "auto", "auto")
var Err = newTheme(os.Stderr, "auto", "auto")

// ConfigureTheme 在测速协程启动前调用。
func ConfigureTheme(mode, flavor string) error {
	Out = newTheme(os.Stdout, mode, flavor)
	Err = newTheme(os.Stderr, mode, flavor)
	if mode != "auto" && mode != "always" && mode != "never" {
		return fmt.Errorf("--color 仅支持 auto、always 或 never")
	}
	if flavor != "auto" && flavor != "mocha" && flavor != "latte" {
		return fmt.Errorf("--theme 仅支持 auto、mocha 或 latte")
	}
	return nil
}

// PrepareConsole 让支持虚拟终端的 Windows 控制台正确显示颜色。
func PrepareConsole() func() {
	restoreOut, _ := termenv.EnableVirtualTerminalProcessing(termenv.NewOutput(os.Stdout))
	restoreErr, _ := termenv.EnableVirtualTerminalProcessing(termenv.NewOutput(os.Stderr))
	return func() { _ = restoreErr(); _ = restoreOut() }
}

func IsTerminal() bool    { return term.IsTerminal(int(os.Stdout.Fd())) }
func SupportsColor() bool { return Out.Color }

var tokens = regexp.MustCompile(`https?://[a-zA-Z0-9./:_%?=&+~#-]+|\[--?[a-z][a-z0-9-]*\]|--?[a-z][a-z0-9-]*|\b[0-9]+(\.[0-9]+)*\b%?`)

// Highlight 对原始文本分段着色，避免重复渲染样式。
func (t *Theme) Highlight(s string) string {
	if strings.Contains(s, "\n") {
		lines := strings.Split(s, "\n")
		for i, v := range lines {
			lines[i] = t.Highlight(v)
		}
		return strings.Join(lines, "\n")
	}
	if !t.Color {
		return s
	}
	var b strings.Builder
	offset := 0
	for _, m := range tokens.FindAllStringIndex(s, -1) {
		v := s[m[0]:m[1]]
		if v[0] == '-' && m[0] > 0 {
			prev := s[m[0]-1]
			if prev >= 'a' && prev <= 'z' || prev >= 'A' && prev <= 'Z' || prev >= '0' && prev <= '9' || strings.ContainsRune("_./-", rune(prev)) {
				continue
			}
		}
		if offset < m[0] {
			b.WriteString(t.Body.Render(s[offset:m[0]]))
		}
		style := t.Number
		switch v[0] {
		case 'h':
			style = t.Path
		case '[', '-':
			style = t.Keyword
		}
		b.WriteString(style.Render(v))
		offset = m[1]
	}
	if offset < len(s) {
		b.WriteString(t.Body.Render(s[offset:]))
	}
	return b.String()
}

func Info(format string, a ...any) {
	fmt.Println(Out.Info.Render("i [信息]"), Out.Highlight(fmt.Sprintf(format, a...)))
}
func Success(format string, a ...any) {
	fmt.Println(Out.Success.Render("OK"), Out.Highlight(fmt.Sprintf(format, a...)))
}
func Warn(format string, a ...any) {
	fmt.Println(Out.Warn.Render("! [警告]"), Out.Highlight(fmt.Sprintf(format, a...)))
}
func Error(format string, a ...any) {
	fmt.Fprintln(os.Stderr, Err.Error.Render("X [错误]"), Err.Highlight(fmt.Sprintf(format, a...)))
}
func Tip(format string, a ...any) {
	fmt.Println(Out.Muted.Render("i [提示]"), Out.Highlight(fmt.Sprintf(format, a...)))
}
func Debugf(format string, a ...any) {
	fmt.Println(Out.Muted.Render("i [调试]"), Out.Highlight(fmt.Sprintf(format, a...)))
}
func Fatalf(format string, a ...any) { Error(format, a...); os.Exit(1) }
