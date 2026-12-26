//go:build leaktest

// Goroutine 泄漏回归测试（Go 1.27+ GA 的 goroutineleak profile）。
//
// CI 在 Test 工作流的「Goroutine 泄漏检测」job 中以 `-tags leaktest` + Go 1.27 运行；
// 低版本 Go 下 pprof.Lookup("goroutineleak") 返回 nil，自动跳过。
//
// 背景（mod-3.8）：旧 job 使用 GOEXPERIMENT=goroutineleakprofile 编译，
// 该实验名在 Go 1.27 已删除（profile 转正为 GA），且旧 job 假设运行时会在
// 当前目录自动落盘 goroutineleak* 文件——该假设不成立，即使 Go 版本正确
// 也永远检测不到。现改为进程内断言：mock 测速地址跑一遍完整
// TCPing + 下载测速流程，双 GC 触发泄漏扫描后断言 profile 样本数为 0。
//
// 检测语义：goroutineleak profile 由 GC 扫描收集「永久阻塞且已无任何
// goroutine 能唤醒它」的 goroutine（channel/锁类泄漏），网络 IO 阻塞不算。
package task

import (
	"bytes"
	"net"
	"net/http"
	"net/http/httptest"
	"runtime"
	"runtime/pprof"
	"strconv"
	"testing"
	"time"

	"github.com/masgzy/CloudflareST/utils"
)

func TestGoroutineLeakProfile(t *testing.T) {
	profile := pprof.Lookup("goroutineleak")
	if profile == nil {
		t.Skip("当前 Go 版本不支持 goroutineleak profile（需要 Go 1.27+）")
	}

	// 本地 mock 测速地址：1MB 固定内容，带 cf-ray 头（getHeaderColo 解析路径）
	const chunk = "cfst-leak-check\n" // 16 bytes
	body := bytes.Repeat([]byte(chunk), (1<<20)/len(chunk))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(body)))
		w.Header().Set("cf-ray", "7bd32409eda7b020-SJC")
		_, _ = w.Write(body)
	}))
	port := srv.Listener.Addr().(*net.TCPAddr).Port

	// 保存被测全局参数，测试结束后还原，避免污染同包其他测试
	oldIPText, oldIPFile, oldURL, oldDURL := IPText, IPFile, URL, DURL
	oldPingTimes, oldTestCount, oldRoutines := PingTimes, TestCount, Routines
	oldTimeout, oldTargetNum, oldTotalNum := Timeout, TargetNum, TotalNum
	oldEarlyStop, oldDisable, oldGetColo, oldAllIP := GlobalEarlyStop, Disable, ForceGetColo, TestAll
	oldPrintNum, oldOutput := utils.PrintNum, utils.Output
	oldPortMap := make(map[string]int, len(IPPortMap))
	for k, v := range IPPortMap {
		oldPortMap[k] = v
	}

	// 注意必须用不同 IP：IPPortMap/IPPortFromUser 以 IP 字符串为键，
	// 若两个条目同 IP（如都是 127.0.0.1），后一条目的端口会覆盖前一条目，
	// 导致两个目标都拨到 :9 被拒（CI 首轮泄漏检测失败的根因）。
	// 127.0.0.1:<mock端口> 打中 mock；127.0.0.2:9 快速失败（覆盖 failCount 路径）
	IPFile = ""
	IPText = "127.0.0.1:" + strconv.Itoa(port) + ",127.0.0.2:9"
	URL, DURL = srv.URL, srv.URL
	Httping = false
	PingTimes = 1
	TestCount = 1
	Routines = 2
	Timeout = 2 * time.Second
	TargetNum = 0
	TotalNum = 0
	TestAll = false
	ProgramTimeout = 0
	GlobalEarlyStop = 0
	Disable = false
	ForceGetColo = false
	utils.Output = ""  // 不写 CSV
	utils.PrintNum = 0 // 不打印结果表格（测试输出降噪）

	finish := func() {
		srv.Close()
		IPText, IPFile, URL, DURL = oldIPText, oldIPFile, oldURL, oldDURL
		PingTimes, TestCount, Routines = oldPingTimes, oldTestCount, oldRoutines
		Timeout, TargetNum, TotalNum = oldTimeout, oldTargetNum, oldTotalNum
		GlobalEarlyStop, Disable, ForceGetColo, TestAll = oldEarlyStop, oldDisable, oldGetColo, oldAllIP
		utils.PrintNum, utils.Output = oldPrintNum, oldOutput
		IPPortMap = make(map[string]int, len(oldPortMap))
		for k, v := range oldPortMap {
			IPPortMap[k] = v
		}
	}
	defer finish()

	// 完整测速流程：延迟测速（TCPing）→ 过滤 → 下载测速
	pingData := NewPing().Run().FilterDelay().FilterLossRate()
	speedData := TestDownloadSpeed(pingData)
	if len(speedData) == 0 {
		t.Fatal("mock 场景下下载测速结果不应为空（测速流程未按预期执行）")
	}

	// 显式结束 mock 服务端后再触发泄漏扫描（双 GC：首 GC 收尾终结器，次 GC 完成扫描）
	runtime.GC()
	runtime.GC()

	if n := profile.Count(); n > 0 {
		var buf bytes.Buffer
		_ = profile.WriteTo(&buf, 1)
		t.Fatalf("检测到 %d 个泄漏 goroutine：\n%s", n, buf.String())
	}
}
