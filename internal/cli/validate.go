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
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/masgzy/CloudflareST/task"
	"github.com/masgzy/CloudflareST/utils"
)

func (o *options) validate(set map[string]bool) error {
	if o.Fwmark > math.MaxUint32 {
		return fmt.Errorf("Socket 防火墙标记 [-fwm/--fwmark] 必须在 0 ~ 0xffffffff 范围内。")
	}
	if o.useIPv6 {
		if set["f"] {
			utils.Tip("已同时指定 [-ipv6] 与 [-f]，使用 [-f] 指定的 IP 文件；若同时指定 [-ip]，也会合并命令行条目。")
		} else {
			o.IPFile = "ipv6.txt"
		}
	}
	if o.IPText != "" && !set["f"] && !o.useIPv6 {
		// -f 有默认值，未显式指定时保持 -ip 的历史独立行为，不隐式加载 ip.txt。
		o.IPFile = ""
	}
	// -tll 高于 -tl 时自动钳制到上限，避免上下限矛盾导致过滤结果全为空
	if o.minDelay > o.maxDelay {
		utils.Tip("平均延迟下限 [-tll] 高于上限 [-tl]，已自动调整为上限值。")
		o.minDelay = o.maxDelay
	}

	if o.MinSpeed > 0 && !set["tl"] {
		utils.Tip("在使用 [-sl] 参数时，建议搭配 [-tl] 参数，以避免因凑不够 [-dn] 数量而一直测速...")
	}
	// -qn 参数校验与冲突处理
	if o.TotalNum < 0 {
		return fmt.Errorf("总测速 IP 数量 [-qn] 不能为负数。")
	}
	if o.TotalNum > 0 && o.TestAll {
		// -qn 是更具体的数量意图，优先于 -allip
		utils.Tip("[-qn] 与 [-allip] 同时指定，按 [-qn] 的总测速数量采样。")
	}

	// TCPing 模式下 -cfcolo 过滤依赖地区码：自动启用 -getcolo，
	// 测速结束后对结果发起轻量请求获取地区码并参与过滤
	if o.HttpingCFColo != "" && !o.Httping && !o.ForceGetColo {
		o.ForceGetColo = true
		utils.Tip("TCPing 模式下 [-cfcolo] 过滤需要地区码，已自动启用 [-getcolo]（测速结束后向 [-url] 发起轻量请求获取）。")
	}

	// -httping 模式下未显式指定 -tp 时，按测速地址协议自动选择端口（http→80、https→443）
	// 避免用户用 http:// 地址测速却忘改 -tp 80，导致全部请求撞上 TLS 握手失败
	if o.Httping && !set["tp"] {
		if strings.HasPrefix(o.URL, "http://") && o.TCPPort != 80 {
			o.TCPPort = 80
			utils.Tip("已根据 [-httping] 测速地址的 HTTP 协议自动选择测速端口 80（可用 [-tp] 覆盖）。")
		}
		// https 默认端口即为 443，无需处理
	}

	// 参数校验（-v 模式无需校验测速参数，已在上方退出）
	// 两个测速地址相互独立：
	//   -url  使用场景：HTTPing 延迟测速、-getcolo 获取地区码
	//   -durl 使用场景：下载测速（未 -dd 时）
	if o.Httping || o.ForceGetColo {
		if err := task.ValidateTestURL(o.URL); err != nil {
			return err
		}
		if task.PortProtocolMismatch(o.TCPPort, o.URL) {
			utils.Tip("指定的测速端口 [-tp] 与延迟测速地址 [-url] 协议可能不匹配（TLS 握手将失败），请注意确认。")
		}
	} else if set["url"] {
		// TCPing 且未开 -getcolo 时延迟测速不发 HTTP 请求，-url 不会被用到
		utils.Tip("未开启 [-httping]/[-getcolo]，[-url] 指定的延迟测速地址不会被使用（下载测速使用 [-durl]）。")
	}
	if !o.Disable {
		if err := task.ValidateTestURL(o.DURL); err != nil {
			return err
		}
		if task.PortProtocolMismatch(o.TCPPort, o.DURL) {
			utils.Tip("指定的测速端口 [-tp] 与下载测速地址 [-durl] 协议可能不匹配（TLS 握手将失败），请注意确认。")
		}
	} else if set["durl"] {
		// 已禁用下载测速时 -durl 不会被用到，提醒用户避免误解
		utils.Tip("使用了 [-dd] 参数，[-durl] 指定的下载测速地址不会被使用。")
	}
	// 兼容提示：旧版本 -url 同时控制延迟与下载测速，分离后避免老用户误以为改 -url 即改下载地址
	if set["url"] && !set["durl"] && !o.Disable {
		utils.Tip("测速地址已分离：[-url] 仅用于 [-httping] 延迟测速/[-getcolo]，下载测速使用 [-durl]（默认 Parallels 大文件）。")
	}

	// -getcolo 参数合理性提醒
	if o.ForceGetColo {
		if o.Httping {
			utils.Tip("[-httping] 模式本身已通过响应头获取地区码，[-getcolo] 参数无实际作用。")
		} else if o.HttpingCFColo != "" {
			utils.Tip("已开启 [-getcolo]：测速结束后将向 [-url] 发起轻量请求获取地区码，并按 [-cfcolo] 过滤。")
		} else if o.Disable {
			utils.Tip("已开启 [-getcolo]：测速结束后将向 [-url] 发起轻量请求以获取地区码。")
		}
	}
	return nil
}

// apply 只在参数全部校验通过后更新测速配置。
func (o options) apply() {
	task.Routines = o.Routines
	task.PingTimes = o.PingTimes
	task.TargetNum = o.TargetNum
	task.TestCount = o.TestCount
	task.TCPPort = o.TCPPort
	task.URL = o.URL
	task.DURL = o.DURL
	task.Httping = o.Httping
	task.HttpingStatusCode = o.HttpingStatusCode
	task.HttpingCFColo = o.HttpingCFColo
	task.MinSpeed = o.MinSpeed
	utils.PrintNum = o.PrintNum
	task.IPFile = o.IPFile
	task.IPText = o.IPText
	utils.Output = o.Output
	task.Disable = o.Disable
	task.ForceGetColo = o.ForceGetColo
	task.TestAll = o.TestAll
	task.TotalNum = o.TotalNum
	utils.ShowPort = o.ShowPort
	utils.UseZScore = o.UseZScore
	task.BindIntf = o.BindIntf
	task.Fwmark = uint32(o.Fwmark)
	utils.Debug = o.Debug
	utils.InputMaxDelay = time.Duration(o.maxDelay) * time.Millisecond
	utils.InputMinDelay = time.Duration(o.minDelay) * time.Millisecond
	utils.InputMaxLossRate = float32(o.maxLossRate)
	task.Timeout = time.Duration(o.downloadTime) * time.Second
	task.PingInterval = time.Duration(o.pingInterval) * time.Millisecond
	task.HttpingCFColomap = task.MapColoMap()
	task.ProgramTimeout = o.programTimeout

}
