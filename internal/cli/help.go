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

type optionExample struct{ name, value string }

var sections = []struct {
	title string
	flags []optionExample
}{
	{"目标参数", []optionExample{
		{"f", "default"},
		{"ip", "1.1.1.1,2.2.2.2/24,2606:4700::/32"},
		{"ipv6", ""},
		{"url", "default"},
		{"durl", "https://download.parallels.com/.../ParallelsDesktop-15.1.5-47309.dmg"},
		{"tp", "default"},
	}},
	{"测试参数", []optionExample{
		{"n", "default"},
		{"t", "default"},
		{"tn", "default"},
		{"dn", "default"},
		{"dt", "default"},
		{"httping", ""},
		{"httping-code", "200"},
		{"cfcolo", "HKG,KHH,NRT,LAX,SEA,SJC,FRA,MAD"},
		{"dd", ""},
		{"getcolo", ""},
		{"allip", ""},
		{"qn", "1000"},
		{"pi", "default"},
		{"intf", "eth0"},
		{"timeout", "3600"},
	}},
	{"过滤参数", []optionExample{
		{"tl", "200"},
		{"tll", "40"},
		{"tlr", "0.2"},
		{"sl", "5"},
	}},
	{"结果参数", []optionExample{
		{"p", "default"},
		{"o", "default"},
		{"sp", ""},
		{"zs", ""},
	}},
	{"其他参数", []optionExample{
		{"debug", ""},
		{"v", ""},
		{"theme", "default"},
		{"color", "default"},
		{"h", ""},
	}},
}

func printHelp(fs *flag.FlagSet, version string) {
	t := utils.Out
	fmt.Println(t.Title.Render("# CloudflareST"), t.Number.Render(version))
	fmt.Println(t.Body.Render("测量 IPv4 / IPv6 延迟和下载速度。基于 XIU2/CloudflareSpeedTest，按 GPL-3.0 开源。"))
	fmt.Println(t.Path.Render("https://github.com/masgzy/CloudflareST"))
	fmt.Println(t.Info.Render("用法"), t.Keyword.Render("cfst [参数]"))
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
			case "theme", "color", "cfcolo", "intf":
				style = t.Keyword
			}
			line := "  " + t.Keyword.Render("-"+item.name)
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
