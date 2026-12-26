package cli

import (
	"flag"
	"testing"
	"time"

	"github.com/masgzy/CloudflareST/task"
	"github.com/masgzy/CloudflareST/utils"
)

func TestHelpCoverage(t *testing.T) {
	fs := newFlags(&options{})
	seen := map[string]bool{}
	for _, group := range sections {
		for _, item := range group.flags {
			if fs.Lookup(item.name) == nil || seen[item.name] {
				t.Errorf("unknown or duplicate help entry %s", item.name)
			}
			seen[item.name] = true
		}
	}
	fs.VisitAll(func(f *flag.Flag) {
		if !seen[f.Name] && f.Name != "help" {
			t.Errorf("missing -%s", f.Name)
		}
	})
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
