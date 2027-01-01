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
	"io"
	"strings"

	"github.com/masgzy/CloudflareST/task"
	"github.com/masgzy/CloudflareST/utils"
)

type options struct {
	Routines          int
	PingTimes         int
	TargetNum         int
	TestCount         int
	downloadTime      int
	TCPPort           int
	URL               string
	DURL              string
	Httping           bool
	HttpingStatusCode int
	HttpingCFColo     string
	maxDelay          int
	minDelay          int
	maxLossRate       float64
	MinSpeed          float64
	PrintNum          int
	IPFile            string
	useIPv6           bool
	IPText            string
	Output            string
	Disable           bool
	ForceGetColo      bool
	TestAll           bool
	TotalNum          int
	ShowPort          bool
	UseZScore         bool
	BindIntf          string
	Fwmark            uint64 // 先以固定宽度解析，在 validate 中限制为 uint32。
	programTimeout    int
	pingInterval      int
	Debug             bool
	printVersion      bool

	theme, color string
	help         bool
}

func newFlags(o *options) *flag.FlagSet {
	fs := flag.NewFlagSet("cfst", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	fs.StringVar(&o.IPFile, "f", "ip.txt", "IP段数据文件；如路径含有空格请加上引号；支持其他 CDN IP段；(默认 ip.txt)\n支持 # 与 // 开头的注释行，重复的 IP 段会自动去重；同样支持端口与「网段=数量」写法；与 [-ip] 同时指定时合并")
	fs.StringVar(&o.IPText, "ip", "", "指定IP段数据；直接通过参数指定要测速的 IP 段数据，英文逗号分隔；(默认 空)\n与显式指定的 [-f] 文件合并（命令行条目优先，重复条目去重）\n支持指定端口：单个IP → 1.1.1.1:443、IPv4网段 → 1.1.1.0/24:443、IPv6 → [::1]:443、IPv6网段 → [2606:4700::/32]:443\n指定端口时不要带 /32 后缀，程序会自动处理\n支持指定数量：网段=数量 → 2606:4700::/48=1000，对该网段均匀采样最多 1000 个 IP（搭配 -tn 更高效）")
	fs.BoolVar(&o.useIPv6, "ipv6", false, "使用自带的 ipv6.txt 数据文件；等效于 [-f ipv6.txt]（与 [-ip] 同时指定时合并）")
	fs.StringVar(&o.URL, "url", task.DefaultURL, "指定延迟测速地址；HTTPing 延迟测速与 [-getcolo] 获取地区码时使用的地址（需 CF 托管域名），\n默认地址由 CF 边缘直接应答、响应快，适合高频小请求，建议自建；\n需以 http:// 或 https:// 协议前缀开头；下载测速地址已分离，请使用 [-durl]")
	fs.StringVar(&o.DURL, "durl", task.DefaultDownloadURL, "指定下载测速地址；需为 CF 托管的可直接下载大文件（默认 Parallels 官方 200.9MB 安装包，\n商业公司稳定、带宽充足）；需以 http:// 或 https:// 协议前缀开头")
	fs.IntVar(&o.TCPPort, "tp", 443, "指定测速端口；延迟测速/下载测速时使用的端口；(默认 443 端口)\n-httping 模式下若未显式指定 -tp，会按测速地址协议自动选择（http → 80、https → 443）")
	fs.IntVar(&o.Routines, "n", 200, "延迟测速线程；越多延迟测速越快，性能弱的设备 (如路由器) 请勿太高；(默认 200 无上限)")
	fs.IntVar(&o.PingTimes, "t", 4, "延迟测速次数；单个 IP 延迟测速的次数；(默认 4 次)")
	fs.IntVar(&o.TargetNum, "tn", 0, "延迟测速可用数量；当可用IP数量达到此值时提前结束延迟测速，0 表示不限制；(默认 0 不限制)")
	fs.IntVar(&o.TestCount, "dn", 10, "下载测速数量；延迟测速并排序后，从最低延迟起下载测速的数量；(默认 10 个)")
	fs.IntVar(&o.downloadTime, "dt", 10, "下载测速时间；单个 IP 下载测速最长时间，不能太短；(默认 10 秒)")
	fs.BoolVar(&o.Httping, "httping", false, "切换测速模式；延迟测速模式改为 HTTP 协议，所用测试地址为 [-url] 参数；(默认 TCPing)")
	fs.IntVar(&o.HttpingStatusCode, "httping-code", 0, "有效状态代码；HTTPing 延迟测速时网页返回的有效 HTTP 状态码，仅限一个；(默认 200 301 302)")
	fs.StringVar(&o.HttpingCFColo, "cfcolo", "", "匹配指定地区；IATA 机场地区码或国家/城市码，英文逗号分隔，大小写均可；(默认 所有地区)\nHTTPing 模式在延迟测速时直接过滤；TCPing 模式会自动启用 [-getcolo] 获取地区码后过滤\n（地区码获取失败的 N/A 结果会被移除）")
	fs.BoolVar(&o.Disable, "dd", false, "禁用下载测速；禁用后测速结果会按延迟排序 (默认按下载速度排序)；(默认 启用)")
	fs.BoolVar(&o.ForceGetColo, "getcolo", false, "强制获取机场三字码；TCPing 模式下结果默认显示 N/A，开启后会对测速结果\n逐个发起轻量 HEAD 请求（不计入测速结果）补齐地区码，搭配 [-dd] 使用效果最佳；\n获取的地区码会参与 [-cfcolo] 过滤（指定 [-cfcolo] 时无需手动开启本参数）；\nHTTPing 模式无需开启（本身已获取）；(默认 关闭)")
	fs.BoolVar(&o.TestAll, "allip", false, "测速全部的IP；对 IP 段中的每个 IP (仅支持 IPv4) 进行测速；(默认 每个 /24 段随机测速一个 IP)\n（指定了「网段=数量」的条目不受此参数影响，会按指定数量采样）")
	fs.IntVar(&o.TotalNum, "qn", 0, "总测速 IP 数量；从 IP 段中按此总量尽量均匀采样生成待测 IP（IPv4/IPv6 均支持），\n数量在各 IP 段间平均分配（受段大小钳制），超过地址总数时测全部；\n指定了「网段=数量」的条目不受影响；与 [-allip] 同时指定时本参数优先；\n搭配 [-tn] 提前结束延迟测速效率更高，例如：cfst -qn 2000 -tn 300；(默认 0 按默认规则生成)")
	fs.IntVar(&o.pingInterval, "pi", 0, "每次 ping 间隔；单个 IP 每次延迟测速之间的间隔时间（毫秒），0 表示不间隔；若测速后 IP 不可用可尝试设置 100-200；(默认 0)")
	fs.StringVar(&o.BindIntf, "intf", "", "绑定网络接口；绑定到指定的网络接口名或本地 IP 进行测速，如 eth0、pppoe-ct 或 192.168.1.100；(默认 空)")
	fs.Uint64Var(&o.Fwmark, "fwm", 0, "Socket 防火墙标记（SO_MARK）；仅 Linux 生效，范围 0 ~ 0xffffffff，支持十六进制如 0x100；\n需要 CAP_NET_ADMIN（Linux 5.17 起也可用 CAP_NET_RAW），设置失败时退出；(默认 0 不设置)")
	fs.IntVar(&o.programTimeout, "timeout", 0, "程序超时退出；程序运行超时时间（秒），超时后立即结算结果并退出；(默认 0 不限制)")
	fs.IntVar(&o.maxDelay, "tl", 9999, "平均延迟上限；只输出低于指定平均延迟的 IP，各上下限条件可搭配使用；(默认 9999 ms)")
	fs.IntVar(&o.minDelay, "tll", 0, "平均延迟下限；只输出高于指定平均延迟的 IP；高于 [-tl] 时会自动调整至上限；(默认 0 ms)")
	fs.Float64Var(&o.maxLossRate, "tlr", 1, "丢包几率上限；只输出低于/等于指定丢包率的 IP，范围 0.00~1.00，0 过滤掉任何丢包的 IP；(默认 1.00)")
	fs.Float64Var(&o.MinSpeed, "sl", 0, "下载速度下限；只输出高于指定下载速度的 IP，凑够指定数量 [-dn] 才会停止测速；(默认 0.00 MB/s)")
	fs.IntVar(&o.PrintNum, "p", 10, "显示结果数量；测速后直接显示指定数量的结果，为 0 时不显示结果直接退出；(默认 10 个)")
	fs.StringVar(&o.Output, "o", "result.csv", "写入结果文件；如路径含有空格请加上引号；值为空时不写入文件 [-o \"\"]；(默认 result.csv)")
	fs.BoolVar(&o.ShowPort, "sp", false, "显示端口号；在结果中显示测速端口（IP:PORT），默认仅当用户指定端口时显示；(默认 关闭)")
	fs.BoolVar(&o.UseZScore, "zs", false, "综合排序模式；下载测速结果按速度+延迟+丢包率的综合评分排序（而非纯速度排序）；(默认 关闭)")
	fs.BoolVar(&o.Debug, "debug", false, "调试输出模式；会在一些非预期情况下输出更多日志以便判断原因；(默认 关闭)")
	fs.BoolVar(&o.printVersion, "v", false, "打印程序版本 + 检查版本更新")

	fs.StringVar(&o.theme, "theme", "auto", "Catppuccin 主题：auto 根据 COLORFGBG 选择（未知时用 mocha），也可指定 mocha 或 latte。")
	fs.StringVar(&o.color, "color", "auto", "颜色模式，auto 自动检测终端，always 强制开启，never 关闭。")
	fs.BoolVar(&o.help, "h", false, "显示帮助说明")
	for _, group := range sections {
		for _, item := range group.flags {
			if item.name != item.long {
				f := fs.Lookup(item.name)
				// 复用同一 Value，保留布尔开关、默认值和重复参数的解析顺序。
				fs.Var(f.Value, item.long, f.Usage)
			}
		}
	}
	return fs
}

// Parse 返回是否启动测速，以及无需测速时的退出码。
func Parse(args []string, version string) (bool, int) {
	var o options
	fs := newFlags(&o)
	parseErr := fs.Parse(args)
	if err := utils.ConfigureTheme(o.color, o.theme); err != nil {
		utils.Error("%v", err)
		return false, 2
	}
	if parseErr != nil {
		const unknown = "flag provided but not defined: -"
		if strings.HasPrefix(parseErr.Error(), unknown) {
			name := strings.TrimPrefix(parseErr.Error(), unknown)
			utils.Error("未知参数：%q", name)
			if suggestion := suggestFlag(name); suggestion != "" {
				utils.Tip("是否想输入 %s？", suggestion)
			}
		} else {
			utils.Error("%v", parseErr)
		}
		utils.Tip("使用 --help 或 -h 查看帮助。")
		return false, 2
	}
	if o.help {
		printHelp(fs, version)
		return false, 0
	}
	if o.printVersion {
		return false, checkVersion(version)
	}
	set := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) { set[f.Name] = true })
	for _, group := range sections {
		for _, item := range group.flags {
			if set[item.long] {
				set[item.name] = true
			}
		}
	}
	if err := o.validate(set); err != nil {
		utils.Error("%v", err)
		return false, 1
	}
	o.apply()
	return true, 0
}
