package cli

import (
	"flag"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/masgzy/CloudflareST/task"
	"github.com/masgzy/CloudflareST/utils"
)

func TestHelpCoverage(t *testing.T) {
	fs := newFlags(&options{})
	kebab := regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	seen := map[string]bool{}
	for _, group := range sections {
		for _, item := range group.flags {
			if fs.Lookup(item.name) == nil || seen[item.name] {
				t.Errorf("unknown or duplicate help entry %s", item.name)
			}
			if !kebab.MatchString(item.long) || seen[item.long] {
				t.Errorf("invalid or duplicate long name %q", item.long)
			}
			legacy, alias := fs.Lookup(item.name), fs.Lookup(item.long)
			if legacy == nil || alias == nil || legacy.Value != alias.Value || legacy.DefValue != alias.DefValue {
				t.Errorf("-%s and --%s do not share a value and default", item.name, item.long)
			}
			seen[item.name], seen[item.long] = true, true
		}
	}
	fs.VisitAll(func(f *flag.Flag) {
		if !seen[f.Name] {
			t.Errorf("missing -%s", f.Name)
		}
	})
}

func TestMixedAliases(t *testing.T) {
	run, code := Parse([]string{"--ip-file", "my ips.txt", "--ip=192.0.2.1", "--ipv6", "--http-ping", "--ping-url=http://example.org", "--port", "8080", "--no-download", "--output=", "-tl", "50", "--max-latency=120", "--ping-count=8", "-t", "2"}, "")
	if !run || code != 0 || task.IPFile != "my ips.txt" || task.IPText != "192.0.2.1" || task.TCPPort != 8080 || !task.Httping || !task.Disable || utils.Output != "" || utils.InputMaxDelay != 120*time.Millisecond || task.PingTimes != 2 {
		t.Fatal("alias precedence or explicit option handling changed")
	}
	run, code = Parse([]string{"--http-ping", "--ping-url=http://example.org", "-dd", "--no-download=false", "--output", "--max-latancy"}, "")
	if !run || code != 0 || task.TCPPort != 80 || task.Disable || utils.Output != "--max-latancy" {
		t.Fatal("automatic port, boolean override or literal argument changed")
	}
	if run, code := Parse([]string{"--max-latancy=200"}, ""); run || code != 2 || task.TCPPort != 80 {
		t.Fatal("unknown flag must not execute or change settings")
	}
}

func TestSuggestions(t *testing.T) {
	for name, want := range map[string]string{
		"max-latancy": "--max-latency", "downlaod-count": "--download-count", "concurency": "--concurrency",
		"unknown": "", "x": "", "tllr": "", strings.Repeat("a", 1000): "",
	} {
		if got := suggestFlag(name); got != want {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
}

func TestHelpExamples(t *testing.T) {
	for _, ex := range examples {
		args := strings.Fields(ex.command)
		if run, code := Parse(args[1:], ""); !run || code != 0 || args[0] != "cfst" {
			t.Errorf("invalid example: %s", ex.command)
		}
	}
}

func TestLegacyOptions(t *testing.T) {
	run, code := Parse([]string{"-ipv6", "-f", "my ips.txt", "-httping", "-url", "http://example.org", "-dn", "3", "-tl", "10", "-tll", "30", "-o", "", "-dd"}, "")
	if !run || code != 0 || task.IPFile != "my ips.txt" || task.TCPPort != 80 || task.TestCount != 3 || utils.InputMinDelay != 10*time.Millisecond || utils.Output != "" || !task.Disable {
		t.Fatal("legacy flags or precedence changed")
	}
	run, code = Parse([]string{"-ipv6", "-tp", "8080", "-cfcolo", "hkg"}, "")
	if !run || code != 0 || task.IPFile != "ipv6.txt" || task.TCPPort != 8080 || !task.ForceGetColo || task.Httping || task.Disable {
		t.Fatal("flags not reset or applied")
	}
	for _, tc := range []struct {
		arg  string
		code int
	}{
		{"-qn=-1", 1}, {"--color=bad", 2}, {"--theme=bad", 2}, {"-n=bad", 2}, {"--unknown", 2}, {"--help", 0},
	} {
		if run, code := Parse([]string{tc.arg}, "v1"); run || code != tc.code || task.TCPPort != 8080 {
			t.Errorf("%s: run=%t code=%d port=%d", tc.arg, run, code, task.TCPPort)
		}
	}
}

func TestIPSourceOptions(t *testing.T) {
	run, code := Parse([]string{"-ip", "1.1.1.1"}, "")
	if !run || code != 0 || task.IPFile != "" || task.IPText != "1.1.1.1" {
		t.Fatal("-ip alone should not implicitly load the default file")
	}
	run, code = Parse([]string{"-ip", "1.1.1.1", "-f", "custom.txt"}, "")
	if !run || code != 0 || task.IPFile != "custom.txt" || task.IPText != "1.1.1.1" {
		t.Fatal("explicit -f and -ip should both be retained for merging")
	}
	run, code = Parse([]string{"-ip", "1.1.1.1", "-ipv6"}, "")
	if !run || code != 0 || task.IPFile != "ipv6.txt" || task.IPText != "1.1.1.1" {
		t.Fatal("-ipv6 and -ip should both be retained for merging")
	}
	run, code = Parse([]string{"-ipv6", "-f", "ip.txt", "-ip", "1.1.1.1"}, "")
	if !run || code != 0 || task.IPFile != "ip.txt" || task.IPText != "1.1.1.1" {
		t.Fatal("explicit -f should override -ipv6 without dropping -ip")
	}
}

func TestFwmarkValues(t *testing.T) {
	original := task.Fwmark
	t.Cleanup(func() { task.Fwmark = original })

	for _, name := range []string{"--fwmark", "-fwm"} {
		for _, tc := range []struct {
			value string
			want  uint32
		}{
			{"0", 0},
			{"1", 1},
			{"0x80000000", 0x80000000},
			{"0xffffffff", 0xffffffff},
			{"4294967295", 0xffffffff},
		} {
			t.Run(name+"="+tc.value, func(t *testing.T) {
				task.Fwmark = 42
				run, code := Parse([]string{name, tc.value}, "")
				if !run || code != 0 || task.Fwmark != tc.want {
					t.Fatalf("run=%t code=%d fwmark=%#x, want true, 0, %#x", run, code, task.Fwmark, tc.want)
				}
			})
		}
	}
}

func TestFwmarkInvalidValues(t *testing.T) {
	original := task.Fwmark
	t.Cleanup(func() { task.Fwmark = original })

	for _, name := range []string{"--fwmark", "-fwm"} {
		for _, tc := range []struct {
			value string
			code  int
		}{
			{"-1", 2},
			{"-0x1", 2},
			{"0x100000000", 1},
			{"4294967296", 1},
			{"18446744073709551615", 1},
			{"0xffffffffffffffff", 1},
			{"18446744073709551616", 2},
			{"0x10000000000000000", 2},
			{"invalid", 2},
			{"0x", 2},
			{"", 2},
		} {
			t.Run(name+"="+tc.value, func(t *testing.T) {
				const previous = 0xabcdef01
				task.Fwmark = previous
				// Even an earlier valid value must not be applied if parsing or validation fails.
				run, code := Parse([]string{"--fwmark=7", name + "=" + tc.value}, "")
				if run || code != tc.code || task.Fwmark != previous {
					t.Fatalf("run=%t code=%d fwmark=%#x, want false, %d, %#x", run, code, task.Fwmark, tc.code, previous)
				}
			})
		}
	}
}

func TestFwmarkAliasesAndDefault(t *testing.T) {
	original := task.Fwmark
	t.Cleanup(func() { task.Fwmark = original })

	fs := newFlags(&options{})
	legacy, alias := fs.Lookup("fwm"), fs.Lookup("fwmark")
	if legacy == nil || alias == nil || legacy.Value != alias.Value || legacy.DefValue != "0" || alias.DefValue != "0" {
		t.Fatal("-fwm and --fwmark must share a value and default to zero")
	}
	for _, tc := range []struct {
		name string
		args []string
		want uint32
	}{
		{"legacy last", []string{"--fwmark=1", "-fwm", "0x80000000"}, 0x80000000},
		{"long last", []string{"-fwm=1", "--fwmark", "0xffffffff"}, 0xffffffff},
		{"explicit zero", []string{"--fwmark=0xffffffff", "-fwm=0"}, 0},
		{"repeated long", []string{"--fwmark=1", "--fwmark=2"}, 2},
		{"repeated legacy", []string{"-fwm=1", "-fwm=2"}, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run, code := Parse(tc.args, "")
			if !run || code != 0 || task.Fwmark != tc.want {
				t.Fatalf("run=%t code=%d fwmark=%#x, want true, 0, %#x", run, code, task.Fwmark, tc.want)
			}
		})
	}
	if run, code := Parse([]string{"--fwmark=0xffffffff"}, ""); !run || code != 0 || task.Fwmark != 0xffffffff {
		t.Fatal("could not set fwmark before checking default reset")
	}
	if run, code := Parse(nil, ""); !run || code != 0 || task.Fwmark != 0 {
		t.Fatalf("no arguments must reset fwmark: run=%t code=%d fwmark=%#x", run, code, task.Fwmark)
	}
}
