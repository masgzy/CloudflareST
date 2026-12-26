// CloudflareST - Cloudflare CDN IP 延迟和速度测试工具
// Copyright (C) 2020-2026 masgzy <https://github.com/masgzy>
//
// 本程序使用 GPL-3.0 协议开源。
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

package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/masgzy/CloudflareST/pkg/platform"

	"github.com/masgzy/CloudflareST/utils"
)

// GitHubProxy GitHub 代理默认前缀。
// 远端 version.txt 与 release 资产下载都通过该代理，避开 GFW 直连 GitHub 不稳定。
// 可通过环境变量 CFST_GITHUB_PROXY 覆盖（设 "-" 或 "off" 表示禁用代理直连）。
const GitHubProxy = "https://github.cnxiaobai.com/"

// proxyDisabledSentinels 用户填这些值表示禁用代理、直连 GitHub
var proxyDisabledSentinels = map[string]struct{}{
	"-":   {},
	"off": {},
	"no":  {},
	"0":   {},
}

// resolveURL 把 GitHub 原始 URL 包到代理前缀后。
// 代理前缀来源：环境变量 CFST_GITHUB_PROXY > 默认值 GitHubProxy；
// 设 "-" / "off" / "no" / "0" 表示禁用代理、保持原 URL。
// 输入必须以 https://github.com/ 开头；其它协议保持原样。
func resolveURL(raw string) string {
	if !strings.HasPrefix(raw, "https://github.com/") {
		return raw
	}
	prefix := GitHubProxy
	if v := strings.TrimSpace(os.Getenv("CFST_GITHUB_PROXY")); v != "" {
		lower := strings.ToLower(v)
		if _, off := proxyDisabledSentinels[lower]; off {
			return raw
		}
		prefix = v
	}
	// 兜底：用户给的前缀若不带尾斜杠则补上，避免 https://v4.gh-proxy.orggithub.com
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}
	return prefix + raw
}

// ProxyPrefix 返回当前生效的加速代理前缀；直连模式返回空串。
// 用于更新确认前向用户透明披露下载信道。
func ProxyPrefix() string {
	raw := "https://github.com/masgzy/CloudflareST/"
	proxied := resolveURL(raw)
	if proxied == raw {
		return ""
	}
	// resolveURL 返回 prefix+raw，剥掉尾部 raw 即得纯前缀（再去掉结尾斜杠）
	return strings.TrimSuffix(proxied[:len(proxied)-len(raw)], "/")
}

// LatestVersion 远端 version.txt 的内容（去除空白）
var LatestVersion string

// localVersion 检查更新时的本地版本号（CheckUpdate 记录，供更新审计日志使用）
var localVersion string

// lastVerifyMode 最近一次更新包的校验方式（"sha256" / "insecure-skip"），供更新审计日志使用
var lastVerifyMode string

// versionAPIURL 远端版本号地址（GitHub raw 直连地址）
const versionAPIURL = "https://github.com/masgzy/CloudflareST/raw/main/version.txt"

// checksumsURL Release 校验和文件（SHA256SUMS.txt）的 GitHub 直连地址。
// 刻意不走加速代理：校验和必须经独立信道获取，
// 否则代理一旦作恶可同时替换安装包与校验和，校验形同虚设。
const checksumsURL = "https://github.com/masgzy/CloudflareST/releases/latest/download/SHA256SUMS.txt"

// CheckStatus 版本检查结果状态
//
//	检查失败、已是最新、发现新版本 三者必须严格区分，
//	绝不能把"检查失败"误报成"已是最新"（否则旧版本用户会被误导）
type CheckStatus int

const (
	CheckFailed    CheckStatus = iota // 检查失败（网络/代理等原因）
	CheckUpToDate                     // 已是最新版本
	CheckHasUpdate                    // 远端存在不同版本
)

// UpdateInfo 解析到的可更新信息
type UpdateInfo struct {
	Current   string
	Latest    string
	AssetName string // cfst_<os>_<arch>
	URL       string // 完整下载 URL
}

// CheckUpdate 检查远端 version.txt，单次请求最长 10s。
// 遍历所有候选信道（代理前缀 URL → GitHub 直连）并取其中最新的版本号，
// 仅接受 HTTP 200 且内容形如 "vX.Y.Z..." 的响应，避免把代理错误页当成版本号。
//
// 信道取最新（而非首个成功即返回）的原因（U-2，mod-3.8 实测发现）：
// 加速代理对 raw 内容存在缓存——发布 v2.3.5-mod-3.8 后直连 GitHub 已返回新版本号，
// 代理仍长时间返回旧值。若「代理成功即返回」，默认走代理的大陆用户将迟迟收不到
// 更新提示。对全部可达信道取 max 后，任一信道到达最新即可正确提示；
// 全部失败时才返回 CheckFailed（绝不把检查失败误报成"已是最新"）。
func CheckUpdate(currentVersion string) (CheckStatus, error) {
	localVersion = currentVersion
	client := &http.Client{Timeout: 10 * time.Second}

	// 构造候选 URL：代理版在前，直连版兜底（CFST_GITHUB_PROXY=off 时仅直连）
	var candidates []string
	if proxied := resolveURL(versionAPIURL); proxied != versionAPIURL {
		candidates = append(candidates, proxied)
	}
	candidates = append(candidates, versionAPIURL)

	var lastErr error
	newest := "" // 所有信道中最新（max）的版本号
	for _, url := range candidates {
		v, err := fetchVersion(client, url)
		if err != nil {
			lastErr = err
			continue
		}
		if newest == "" || compareVersions(newest, v) < 0 {
			newest = v
		}
	}
	if newest == "" {
		return CheckFailed, lastErr
	}
	// 逐段数字比较版本方向：仅当远端比本地新时才提示更新，
	// 修复此前「仅判断字符串不同即提示更新」导致的本地较新却被要求降级的问题
	if compareVersions(currentVersion, newest) >= 0 {
		return CheckUpToDate, nil
	}
	LatestVersion = newest
	return CheckHasUpdate, nil
}

// fetchVersion 下载并校验远端版本号内容
func fetchVersion(client *http.Client, url string) (string, error) {
	res, err := client.Get(url)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP 状态码 %d", res.StatusCode)
	}
	// 版本号极短，限制读取长度，防止把代理错误页/超长响应当成版本号
	body, err := io.ReadAll(io.LimitReader(res.Body, 64))
	if err != nil {
		return "", err
	}
	v := strings.TrimSpace(string(body))
	if !isValidVersion(v) {
		return "", fmt.Errorf("响应内容不是有效版本号: %q", v)
	}
	return v, nil
}

// isValidVersion 校验版本号格式：以 v 开头，仅含字母/数字/./-/_（如 v2.3.5-mod-3.1）
func isValidVersion(v string) bool {
	if len(v) < 2 || len(v) > 32 || v[0] != 'v' {
		return false
	}
	for i := 1; i < len(v); i++ {
		c := v[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '.' || c == '-' || c == '_' {
			continue
		}
		return false
	}
	return true
}

// parseVersionNumbers 提取版本号中的数字序列：v2.3.5-mod-3.5 → [2, 3, 5, 3, 5]。
// v/V 前缀可选，非必需（U-1）：release tag 曾因误操作缺失 v 前缀（2.3.5-mod-3.7.1），
// release.yml 把 tag 原样经 ldflags 嵌入 main.version；此前本函数强制要求 v 前缀，
// 该类本地版本一律无法解析并回退字符串比较 → 与远端恒不相等 → 用户陷入
// 「发现新版本→更新→仍提示更新」死循环。不含任何数字时返回 false。
func parseVersionNumbers(v string) ([]int, bool) {
	v = strings.TrimSpace(v)
	if v != "" && (v[0] == 'v' || v[0] == 'V') {
		v = v[1:]
	}
	if v == "" {
		return nil, false
	}
	var nums []int
	for i := 0; i < len(v); {
		if c := v[i]; c >= '0' && c <= '9' {
			j := i
			for j < len(v) && v[j] >= '0' && v[j] <= '9' {
				j++
			}
			n, err := strconv.Atoi(v[i:j])
			if err != nil {
				return nil, false
			}
			nums = append(nums, n)
			i = j
		} else {
			i++
		}
	}
	if len(nums) == 0 {
		return nil, false
	}
	return nums, true
}

// compareVersions 比较当前版本与远端版本：-1 远端更新、0 相同、1 本地更新。
// 逐段数字比较（v2.3.10 > v2.3.9）；较长序列多出的非零段视为更新
// （v2.3.5-mod-3.5 > v2.3.5）；任一版本无法解析数字时回退为字符串比较
// （不同即提示更新，与旧行为一致，仅提示不会静默更新）。
func compareVersions(current, latest string) int {
	cur := strings.TrimSpace(current)
	lat := strings.TrimSpace(latest)
	curNums, okCur := parseVersionNumbers(cur)
	latNums, okLat := parseVersionNumbers(lat)
	if !okCur || !okLat {
		if cur == lat {
			return 0
		}
		return -1
	}
	n := len(curNums)
	if len(latNums) > n {
		n = len(latNums)
	}
	for i := 0; i < n; i++ {
		var a, b int
		if i < len(curNums) {
			a = curNums[i]
		}
		if i < len(latNums) {
			b = latNums[i]
		}
		if a != b {
			if a < b {
				return -1
			}
			return 1
		}
	}
	// 数字序列相同但文本不同（如 -beta 与 -rc 等无法数字化区分的后缀）：
	// 保持旧行为提示更新（仅提示，不会静默更新）
	if cur != lat {
		return -1
	}
	return 0
}

// HasUpdate 当前是否检测到新版本
func HasUpdate() bool {
	return LatestVersion != ""
}

// insecureUpdateEnabled 用户是否显式要求跳过校验和验证（逃生门，不推荐）。
// 仅建议在直连 GitHub 完全不可用、且接受第三方代理信道风险时使用。
func insecureUpdateEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv("CFST_UPDATE_INSECURE"))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// fileSHA256 计算文件 SHA256，返回小写十六进制摘要。
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// parseChecksumLine 解析 sha256sum 格式的一行："<64位十六进制>  <文件名>"。
func parseChecksumLine(line string) (hash, name string, ok bool) {
	fields := strings.Fields(line)
	if len(fields) != 2 {
		return "", "", false
	}
	hash, name = fields[0], fields[1]
	if len(hash) != 64 {
		return "", "", false
	}
	if _, err := hex.DecodeString(hash); err != nil {
		return "", "", false
	}
	return hash, name, true
}

// lookupChecksum 在 SHA256SUMS 内容中查找目标资产的期望哈希（文件名精确匹配）。
func lookupChecksum(content, asset string) (string, error) {
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		hash, name, ok := parseChecksumLine(line)
		if !ok {
			continue
		}
		if name == asset {
			return hash, nil
		}
	}
	return "", fmt.Errorf("SHA256SUMS 中未找到 %s 的校验和记录", asset)
}

// fetchChecksums 直连 GitHub 下载 SHA256SUMS.txt，解析出目标资产的期望哈希。
// 不提供"经代理拉校验和"的回退：那等于让同一中间人同时伪造两端，假校验比不校验更危险。
func fetchChecksums(client *http.Client, asset string) (string, error) {
	res, err := client.Get(checksumsURL)
	if err != nil {
		return "", fmt.Errorf("直连 GitHub 获取 SHA256SUMS 失败: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("获取 SHA256SUMS 失败: HTTP %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 64*1024))
	if err != nil {
		return "", fmt.Errorf("读取 SHA256SUMS 失败: %w", err)
	}
	return lookupChecksum(string(body), asset)
}

// verifyChecksum 对已下载的更新包做 SHA256 强校验：
//   - 默认强制校验；校验和文件直连 GitHub 独立获取（与安装包的代理信道互斥）；
//   - 校验和缺失、拉取失败或哈希不匹配一律报错中止，绝不覆盖本地程序；
//   - CFST_UPDATE_INSECURE=1 可显式跳过（会打印醒目警告，不推荐）。
func verifyChecksum(archivePath, asset string) error {
	if insecureUpdateEnabled() {
		lastVerifyMode = "insecure-skip"
		utils.Warn("已按 CFST_UPDATE_INSECURE=1 跳过更新包校验和验证：更新包经第三方代理下载且未经校验，存在被篡改风险！")
		return nil
	}
	client := &http.Client{Timeout: 15 * time.Second}
	expected, err := fetchChecksums(client, asset)
	if err != nil {
		return fmt.Errorf("无法校验更新包完整性，已中止更新（%v）。"+
			"可手动前往 https://github.com/masgzy/CloudflareST/releases/latest 下载，"+
			"或确认能直连 GitHub 后重试；确要跳过校验请设置环境变量 CFST_UPDATE_INSECURE=1", err)
	}
	actual, err := fileSHA256(archivePath)
	if err != nil {
		return fmt.Errorf("计算更新包 SHA256 失败: %w", err)
	}
	if !strings.EqualFold(actual, expected) {
		return fmt.Errorf("更新包校验和不匹配！期望 %s，实际 %s，下载可能被篡改或损坏，已中止更新", expected, actual)
	}
	lastVerifyMode = "sha256"
	utils.Success("更新包校验和验证通过 (SHA256 OK)。")
	return nil
}

// PerformUpdate 执行更新流程：
//  1. 拼出下载 URL（基于当前 runtime 平台/架构）
//  2. 通过 GitHubProxy 代理下载到临时目录
//  3. 直连 GitHub 拉取 SHA256SUMS 独立校验更新包完整性（不匹配即中止，见 verifyChecksum）
//  4. 解压
//  5. POSIX 平台直接覆盖当前二进制；Windows 写 .new 并通过外部脚本完成替换
//  6. 成功返回 nil；中途任何错误返回详细原因
func PerformUpdate(ctx context.Context) error {
	asset, err := platform.AssetName()
	if err != nil {
		return err
	}
	rawURL, err := platform.DownloadURL()
	if err != nil {
		return err
	}
	downloadURL := resolveURL(rawURL)

	// POSIX 平台：可执行文件所在目录世界可写时提前拒绝（S-2），避免下载完成后才失败
	if !platform.IsWindows() {
		if exe, err := os.Executable(); err == nil && isWorldWritableDir(filepath.Dir(exe)) {
			return fmt.Errorf("可执行文件所在目录 %s 对其他用户可写，为防篡改已拒绝自动更新，请手动更新"+
				"（https://github.com/masgzy/CloudflareST/releases/latest）", filepath.Dir(exe))
		}
	}

	utils.Info("正在下载 %s ...", downloadURL)

	tmpDir, err := os.MkdirTemp("", "cfst-update-*")
	if err != nil {
		return fmt.Errorf("创建临时目录失败: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	archiveName := asset + "." + platform.Ext(runtime.GOOS)
	archivePath := filepath.Join(tmpDir, archiveName)
	if err := downloadFile(ctx, downloadURL, archivePath); err != nil {
		return fmt.Errorf("下载失败: %w", err)
	}
	if err := verifyChecksum(archivePath, archiveName); err != nil {
		return err
	}
	utils.Success("下载完成，正在解压...")

	extractDir := filepath.Join(tmpDir, "extract")
	if err := os.MkdirAll(extractDir, 0o755); err != nil {
		return err
	}
	if err := extractArchive(archivePath, extractDir); err != nil {
		return fmt.Errorf("解压失败: %w", err)
	}

	newBinary, err := locateBinary(extractDir)
	if err != nil {
		return err
	}

	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("无法获取当前可执行文件路径: %w", err)
	}

	if platform.IsWindows() {
		return scheduleWindowsReplace(exe, newBinary)
	}
	if err := replaceBinary(exe, newBinary); err != nil {
		return err
	}
	appendUpdateLog(exe, localVersion, LatestVersion)
	return nil
}

func downloadFile(ctx context.Context, url, dst string) error {
	cctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	req, err := http.NewRequestWithContext(cctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP 状态码 %d", resp.StatusCode)
	}
	f, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer f.Close()
	bar := newProgressBar(resp.ContentLength, dst)
	defer bar.Finish()
	_, err = io.Copy(io.MultiWriter(f, bar), resp.Body)
	return err
}

func extractArchive(archivePath, destDir string) error {
	if strings.HasSuffix(archivePath, ".zip") {
		return extractZip(archivePath, destDir)
	}
	return extractTarGz(archivePath, destDir)
}

func extractTarGz(archivePath, destDir string) error {
	f, err := os.Open(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()
	gz, err := gzip.NewReader(f)
	if err != nil {
		return err
	}
	defer gz.Close()
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		// 防 Zip Slip：拒绝绝对路径与 ".." 跳出
		target, err := safeJoin(destDir, hdr.Name)
		if err != nil {
			return err
		}
		switch hdr.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, os.FileMode(hdr.Mode)&0o777)
			if err != nil {
				return err
			}
			if _, err := io.Copy(out, tr); err != nil {
				out.Close()
				return err
			}
			out.Close()
		}
	}
}

func extractZip(archivePath, destDir string) error {
	r, err := zip.OpenReader(archivePath)
	if err != nil {
		return err
	}
	defer r.Close()
	for _, f := range r.File {
		target, err := safeJoin(destDir, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, f.Mode()&0o777)
		if err != nil {
			return err
		}
		in, err := f.Open()
		if err != nil {
			out.Close()
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			in.Close()
			out.Close()
			return err
		}
		in.Close()
		out.Close()
	}
	return nil
}

// safeJoin 拼接并阻止目录穿越
func safeJoin(parent, name string) (string, error) {
	clean := filepath.Clean("/" + name) // 强制以 / 开头，去掉 ..
	target := filepath.Join(parent, clean)
	if !strings.HasPrefix(target+string(os.PathSeparator), filepath.Clean(parent)+string(os.PathSeparator)) &&
		target != filepath.Clean(parent) {
		return "", fmt.Errorf("非法路径: %s", name)
	}
	return target, nil
}

// locateBinary 在解压目录中找 cfst 主二进制
func locateBinary(extractDir string) (string, error) {
	candidates := []string{"cfst", "cfst.exe"}
	var tried []string
	for _, name := range candidates {
		path, err := findFile(extractDir, name)
		if err == nil {
			return path, nil
		}
		tried = append(tried, err.Error())
	}
	return "", fmt.Errorf("在压缩包中未找到 cfst 主程序（尝试: %s）", strings.Join(tried, "; "))
}

func findFile(root, name string) (string, error) {
	var found string
	err := filepath.Walk(root, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && strings.EqualFold(info.Name(), name) {
			found = p
			return io.EOF
		}
		return nil
	})
	if err != nil && err != io.EOF {
		return "", err
	}
	if found == "" {
		return "", fmt.Errorf("未找到 %s", name)
	}
	return found, nil
}

// isWorldWritableDir 目录是否存在且对其他用户可写。
// 此类目录（如 /tmp、0777 的安装目录）存在本地替换竞争面，自动更新一律拒绝（S-2）。
func isWorldWritableDir(dir string) bool {
	info, err := os.Stat(dir)
	return err == nil && info.Mode().Perm()&0o002 != 0
}

// writeNewFileExclusive 以 O_EXCL 创建并写入目标文件（S-2）。
// O_EXCL 挡住目录内预置的同名符号链接（os.WriteFile 会跟随符号链接写入攻击者指定路径）；
// 若目标已是普通文件（上次更新中断的残留）则清理后重试一次，其余情况一律报错。
// 写入后 fsync 落盘再返回，避免断电产生半写文件。
func writeNewFileExclusive(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
	if err != nil {
		if info, statErr := os.Lstat(path); statErr == nil && info.Mode().IsRegular() {
			if rmErr := os.Remove(path); rmErr == nil {
				f, err = os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o755)
			}
		}
		if err != nil {
			return fmt.Errorf("创建临时文件 [%s] 失败: %w", path, err)
		}
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(path)
		return err
	}
	return f.Close()
}

// appendUpdateLog 在可执行文件同目录的 cfst_update.log 追加一行更新审计记录：
// 时间、版本变更、下载信道、校验方式（S-1）。CFST_UPDATE_INSECURE 跳过校验的更新
// 会在日志中永久留痕（verify=insecure-skip），便于事后核查。
// 日志写入失败仅提示，不影响更新结果。
func appendUpdateLog(exePath, fromVer, toVer string) {
	channel := "direct"
	if p := ProxyPrefix(); p != "" {
		channel = "proxy:" + p
	}
	verify := lastVerifyMode
	if verify == "" {
		verify = "unknown"
	}
	if fromVer == "" {
		fromVer = "?"
	}
	if toVer == "" {
		toVer = "?"
	}
	entry := fmt.Sprintf("%s\t%s -> %s\t%s\t%s\n",
		time.Now().Format("2006-01-02 15:04:05"), fromVer, toVer, channel, verify)
	logPath := filepath.Join(filepath.Dir(exePath), "cfst_update.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		utils.Warn("无法写入更新日志 %s: %v", logPath, err)
		return
	}
	defer f.Close()
	if _, err := f.WriteString(entry); err != nil {
		utils.Warn("无法写入更新日志 %s: %v", logPath, err)
		return
	}
	fmt.Println(utils.Out.Success.Render("OK"), utils.Out.Body.Render("更新记录已写入 ")+utils.Out.Path.Render(logPath))
}

// replaceBinary 直接覆盖当前二进制（POSIX）。
// 安全约束（S-2）：可执行文件所在目录对其他用户可写时拒绝自动更新
// （此类目录下本地攻击者可预置符号链接或直接替换文件），提示用户改为手动更新。
func replaceBinary(current, new string) error {
	data, err := os.ReadFile(new)
	if err != nil {
		return err
	}
	if isWorldWritableDir(filepath.Dir(current)) {
		return fmt.Errorf("可执行文件所在目录 %s 对其他用户可写，为防篡改已拒绝自动更新，请手动更新"+
			"（https://github.com/masgzy/CloudflareST/releases/latest）", filepath.Dir(current))
	}
	tmp := current + ".new"
	if err := writeNewFileExclusive(tmp, data); err != nil {
		return err
	}
	// 写入临时文件并落盘后原子 rename
	if err := os.Rename(tmp, current); err != nil {
		os.Remove(tmp)
		return err
	}
	fmt.Println(utils.Out.Success.Render("OK"), utils.Out.Body.Render("更新完成，新版本已写入 ")+utils.Out.Path.Render(current))
	return nil
}

// scheduleWindowsReplace 在 Windows 下：把新二进制放到 cfst.exe.new，
// 生成 update.bat 让用户确认后由它完成覆盖与重启。
// 流程：写 .new → 用户确认 → 启动 update.bat → 主程序退出 → 脚本覆盖并启动新进程
func scheduleWindowsReplace(current, new string) error {
	data, err := os.ReadFile(new)
	if err != nil {
		return err
	}
	stagePath := current + ".new"
	// 与 POSIX 路径一致：O_EXCL 创建（S-2），防目录内预置符号链接被跟随写入
	if err := writeNewFileExclusive(stagePath, data); err != nil {
		return err
	}

	batPath := filepath.Join(filepath.Dir(current), "cfst_update.bat")
	// 注意：批处理中 % 需转义为 %%，路径用引号包裹；路径自身含 % 时同样转义（I-4）。
	// 批处理脚本仅使用 ASCII 字符，避免 cmd.exe 默认 GBK 编码导致中文乱码。
	// 等待循环带 60 次上限（I-4）：目标文件被杀毒/索引服务长期锁定时不再无限重试。
	script := fmt.Sprintf(`@echo off
setlocal
set "TARGET=%s"
set "STAGED=%s"
echo Updating CloudflareST, please wait...
set /a TRIES=0
:wait
if %%TRIES%% GEQ 60 goto fail
ping -n 2 127.0.0.1 >nul
del /f /q "%%TARGET%%" 2>nul
move /y "%%STAGED%%" "%%TARGET%%" >nul
if errorlevel 1 (set /a TRIES+=1 & goto wait)
echo Update complete, restarting...
start "" "%%TARGET%%"
del /f /q "%%~f0"
endlocal
exit /b 0
:fail
echo Update FAILED: target file is still locked after 60 tries.
echo Please close programs using it, then run cfst_update.bat again.
pause
exit /b 1
`, strings.ReplaceAll(current, "%", "%%"), strings.ReplaceAll(stagePath, "%", "%%"))
	if err := os.WriteFile(batPath, []byte(script), 0o644); err != nil {
		return err
	}
	appendUpdateLog(current, localVersion, LatestVersion)
	fmt.Println(utils.Out.Success.Render("OK"), utils.Out.Body.Render("已暂存新版本到 ")+utils.Out.Path.Render(stagePath))
	utils.Tip("按回车键关闭当前程序并完成更新（将自动重启）...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n') // 读到 EOF（Ctrl+C/D）同样继续更新流程
	cmd := exec.Command("cmd", "/c", "start", "", batPath)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("启动更新脚本失败: %w", err)
	}
	os.Exit(0)
	return nil
}
