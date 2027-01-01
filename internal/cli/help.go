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

package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/masgzy/CloudflareST/utils"
)

type optionExample struct{ name, long, value string }

// 帮助分组同时定义别名。已有的单词参数（如 ip）由 flag 原生支持双横线。
var sections = []struct {
	title string
	flags []optionExample
}{
	{"输入与采样", []optionExample{
		{"ip", "ip", "192.0.2.1,192.0.2.2"},
		{"f", "ip-file", "default"},
		{"ipv6", "ipv6", ""},
		{"qn", "sample-count", "1000"},
		{"allip", "all-ipv4", ""},
	}},
	{"网络与运行控制", []optionExample{
		{"tp", "port", "default"},
		{"intf", "interface", "eth0"},
		{"fwm", "fwmark", "0"},
		{"timeout", "timeout", "3600"},
	}},
	{"延迟测速", []optionExample{
		{"n", "concurrency", "default"},
		{"t", "ping-count", "default"},
		{"pi", "ping-interval", "200"},
		{"tn", "ping-target", "300"},
		{"httping", "http-ping", ""},
		{"url", "ping-url", "default"},
		{"httping-code", "http-status", "200"},
		{"getcolo", "get-colo", ""},
	}},
	{"下载测速", []optionExample{
		{"dn", "download-count", "default"},
		{"dt", "download-time", "default"},
		{"durl", "download-url", "https://example.org/file"},
		{"dd", "no-download", ""},
	}},
	{"过滤条件", []optionExample{
		{"tl", "max-latency", "200"},
		{"tll", "min-latency", "40"},
		{"tlr", "max-loss-rate", "0.2"},
		{"sl", "min-speed", "5"},
		{"cfcolo", "colo", "HKG,NRT"},
	}},
	{"结果与输出", []optionExample{
		{"p", "print-count", "default"},
		{"o", "output", "default"},
		{"sp", "show-port", ""},
		{"zs", "z-score", ""},
		{"theme", "theme", "default"},
		{"color", "color", "default"},
	}},
	{"帮助与诊断", []optionExample{
		{"h", "help", ""},
		{"v", "version", ""},
		{"debug", "debug", ""},
	}},
}

var examples = []struct{ label, command string }{
	{"仅测试延迟，不下载", "cfst --no-download --max-latency 200"},
	{"指定 IP 文件并保存结果", "cfst --ip-file ip.txt --output results.csv"},
	{"筛选下载速度至少为 5 MB/s 的 IP", "cfst --max-latency 200 --min-speed 5 --download-count 10"},
}

func printHelp(fs *flag.FlagSet, version string) {
	t := utils.Out
	fmt.Println(t.Title.Render("# CloudflareST"), t.Number.Render(version))
	fmt.Println(t.Body.Render("测量 IPv4 / IPv6 延迟和下载速度。基于 XIU2/CloudflareSpeedTest，按 GPL-3.0 开源。"))
	fmt.Println(t.Path.Render("https://github.com/masgzy/CloudflareST"))
	fmt.Println(t.Info.Render("用法"), t.Keyword.Render("cfst [参数]"))
	fmt.Println(t.Body.Render("长参数和原参数可混用，同一参数以最后一次为准。"))
	fmt.Println()
	fmt.Println(t.Title.Render("常用示例"))
	for _, ex := range examples {
		fmt.Println("  " + t.Body.Render("# "+ex.label))
		fmt.Println("  " + t.Keyword.Render(ex.command))
	}
	for _, section := range sections {
		fmt.Println()
		fmt.Println(t.Title.Render(section.title))
		for _, item := range section.flags {
			f := fs.Lookup(item.name)
			example := item.value
			if example == "default" {
				example = f.DefValue
			}
			style := t.Number
			switch f.Name {
			case "url", "durl", "f", "o", "ip":
				style = t.Path
			case "theme", "color", "cfcolo", "intf", "fwm":
				style = t.Keyword
			}
			line := "  " + t.Keyword.Render("-"+item.name+", --"+item.long)
			if example != "" {
				line += " " + style.Render(example)
			}
			fmt.Println(line)
			for _, desc := range strings.Split(f.Usage, "\n") {
				fmt.Println("      " + t.Highlight(desc))
			}
		}
	}
}
