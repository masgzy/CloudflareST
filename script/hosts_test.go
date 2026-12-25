package script

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestHostsUpdate(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("Hosts scripts require a Unix shell")
	}
	const old = "192.0.2.1"
	const next = "192.0.2.5"
	const other = "# 192.0.2.1\n192.0.2.10 other.test\n"
	for _, script := range []string{"cfst_hosts.sh", "cfst_hosts_mac.sh"} {
		src, err := os.ReadFile(script)
		if err != nil {
			t.Fatal(err)
		}
		for _, tc := range []struct {
			name, result, address, before, after string
			wantErr                              bool
		}{
			{"exact", next, next, other + "  " + old + "\tsite.test # " + old + "\n", other + "  " + next + "\tsite.test # " + old + "\n", false},
			{"ipv4port", next + ":443", next, old + " site.test\n", next + " site.test\n", false},
			{"ipv6port", "[2001:db8::5]:443", "2001:db8::5", old + " site.test\n", "2001:db8::5 site.test\n", false},
			{"ipv6", "2001:db8::443", "2001:db8::443", old + " site.test\n", "2001:db8::443 site.test\n", false},
			{"missing", next, old, other, other, true},
			{"invalid", "N/A", old, old + " site.test\n", old + " site.test\n", true},
			{"backup", next, old, old + " site.test\n", old + " site.test\n", true},
		} {
			t.Run(script+"/"+tc.name, func(t *testing.T) {
				dir := t.TempDir()
				write := func(name, data string) {
					t.Helper()
					if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0700); err != nil {
						t.Fatal(err)
					}
				}
				// 只在临时目录操作模拟 hosts 和测速结果。
				write("update.sh", strings.ReplaceAll(string(src), "/etc/hosts", "./hosts"))
				write("cfst", "#!/bin/sh\nprintf 'IP,speed\\n"+tc.result+",1\\n' > result_hosts.txt\n")
				write("hosts", tc.before)
				write("nowip_hosts.txt", old+"\n")
				if tc.name == "backup" {
					if err := os.Mkdir(filepath.Join(dir, "hosts_backup"), 0700); err != nil {
						t.Fatal(err)
					}
				}
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				defer cancel()
				cmd := exec.CommandContext(ctx, "bash", "update.sh")
				cmd.Dir = dir
				out, err := cmd.CombinedOutput()
				if (err != nil) != tc.wantErr || ctx.Err() != nil {
					t.Errorf("exit: %v, output: %s", err, out)
				}
				check := func(name, want string) {
					t.Helper()
					got, err := os.ReadFile(filepath.Join(dir, name))
					if err != nil || string(got) != want {
						t.Errorf("%s: got %q (%v), want %q", name, got, err, want)
					}
				}
				check("hosts", tc.after)
				check("nowip_hosts.txt", tc.address+"\n")
				if !tc.wantErr {
					check("hosts_backup", tc.before)
				}
			})
		}
	}
}
