package update

import "testing"

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		name    string
		current string
		latest  string
		want    int
	}{
		{"完全相同", "v2.3.5-mod-3.5", "v2.3.5-mod-3.5", 0},
		{"远端 mod 号更新", "v2.3.5-mod-3.4", "v2.3.5-mod-3.5", -1},
		{"本地 mod 号更新（不应降级）", "v2.3.5-mod-3.5", "v2.3.5-mod-3.4", 1},
		{"远端主版本更新", "v2.3.5-mod-3.5", "v2.3.6", -1},
		{"远端大版本更新", "v2.3.5", "v3.0.0", -1},
		{"数字逐段比较而非字符串比较", "v2.3.9-mod-3.5", "v2.3.10", -1},
		{"本地纯版本 vs 远端 mod 版本", "v2.3.5", "v2.3.5-mod-3.5", -1},
		{"后缀文本不同但数字相同（保守提示更新）", "v2.3.5-beta", "v2.3.5-rc", -1},
		{"无法解析且不同（保守提示更新）", "v2.3.5-mod-3.5", "release", -1},
		{"无法解析但相同", "abc", "abc", 0},
		{"远端缺号（本地更完整）", "v2.3.5-mod-3.5", "v2.3", 1},
		{"空版本 vs 远端", "", "v2.3.5-mod-3.5", -1},
		// mod-3.8（U-1）：tag 2.3.5-mod-3.7.1 缺失 v 前缀，经 ldflags 嵌入本地版本串。
		// 此前无法解析 → 字符串不等即提示更新 → 3.7.1 用户陷入假更新死循环
		{"无 v 前缀的本地版本且本地更新（不降级）", "2.3.5-mod-3.7.1", "v2.3.5-mod-3.7", 1},
		{"无 v 前缀的本地版本且远端更新", "2.3.5-mod-3.7.1", "v2.3.5-mod-3.8", -1},
		{"无 v 前缀但版本相同", "2.3.5-mod-3.7.1", "2.3.5-mod-3.7.1", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := compareVersions(tt.current, tt.latest); got != tt.want {
				t.Errorf("compareVersions(%q, %q) = %d, want %d", tt.current, tt.latest, got, tt.want)
			}
		})
	}
}

// TestParseVersionNumbersNoVPrefix 回归 U-1：无 v 前缀的版本串必须可解析为数字序列
func TestParseVersionNumbersNoVPrefix(t *testing.T) {
	nums, ok := parseVersionNumbers("2.3.5-mod-3.7.1")
	if !ok {
		t.Fatal("无 v 前缀版本串 2.3.5-mod-3.7.1 应可解析（tag 缺 v 事故，此前直接返回 false）")
	}
	want := []int{2, 3, 5, 3, 7, 1}
	if len(nums) != len(want) {
		t.Fatalf("解析段数错误: got %v want %v", nums, want)
	}
	for i := range want {
		if nums[i] != want[i] {
			t.Fatalf("第 %d 段错误: got %v want %v", i, nums, want)
		}
	}
	if _, ok := parseVersionNumbers("v"); ok {
		t.Fatal("仅有 v 前缀无数字应返回 false")
	}
	if _, ok := parseVersionNumbers(""); ok {
		t.Fatal("空版本应返回 false")
	}
}
