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
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/masgzy/CloudflareST/pkg/update"
	"github.com/masgzy/CloudflareST/utils"
)

func checkVersion(version string) int {
	fmt.Fprintln(os.Stderr, utils.Err.Number.Render(version))
	utils.Info("检查版本更新中...")
	status, checkErr := update.CheckUpdate(version)
	switch status {
	case update.CheckUpToDate:
		utils.Success("当前为最新版本 [%s]！", version)
	case update.CheckHasUpdate:
		utils.Warn("*** 发现新版本 [%s]！输入 y 确认更新，直接回车跳过 ***", update.LatestVersion)
		reader := bufio.NewReader(os.Stdin)
		ans, _ := reader.ReadString('\n')
		ans = strings.TrimSpace(strings.ToLower(ans))
		// 安全默认：直接回车（空输入）= 不更新，必须显式输入 y/yes 才执行（mod-3.6 起）
		if ans != "y" && ans != "yes" {
			utils.Info("已跳过更新。")
			return 0
		}
		// 下载信道透明披露：让用户在确认前知道更新包经谁的手
		if p := update.ProxyPrefix(); p != "" {
			utils.Tip("更新包将经加速代理 %s 下载，完整性通过直连 GitHub 获取的 SHA256SUMS 独立校验（不匹配即中止）。", p)
		} else {
			utils.Tip("更新包将直连 GitHub 下载，并通过 SHA256SUMS 校验完整性。")
		}
		if err := update.PerformUpdate(context.Background()); err != nil {
			utils.Error("更新失败: %v", err)
			utils.Info("可前往 https://github.com/masgzy/CloudflareST/releases/latest 手动下载。")
			return 1
		}
		utils.Success("更新完成！请重新启动程序。")
	default: // update.CheckFailed
		// 绝不能把"检查失败"说成"已是最新"，明确告知用户原因并给出手动检查途径
		utils.Error("检查更新失败（%v）。", checkErr)
		utils.Info("当前版本 [%s]，可稍后重试，或前往 https://github.com/masgzy/CloudflareST/releases/latest 手动检查新版本。", version)
	}
	return 0
}
