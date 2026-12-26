package utils

import (
	"os"
	"strings"
	"testing"

	catppuccin "github.com/catppuccin/go"
	"github.com/charmbracelet/lipgloss"
)

func clearColorEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"NO_COLOR", "TERM", "CLICOLOR", "FORCE_COLOR", "CLICOLOR_FORCE"} {
		t.Setenv(k, "")
	}
}

func TestColorPolicy(t *testing.T) {
	for _, tc := range []struct {
		key, value, mode string
		tty, want        bool
	}{
		{"TERM", "xterm", "auto", true, true}, {"TERM", "xterm", "auto", false, false},
		{"NO_COLOR", "0", "always", true, false}, {"TERM", "dumb", "always", true, false},
		{"CLICOLOR", "0", "always", true, false}, {"FORCE_COLOR", "1", "never", true, false},
		{"FORCE_COLOR", "1", "auto", false, true}, {"CLICOLOR_FORCE", "1", "auto", false, true},
		{"FORCE_COLOR", "0", "auto", false, false}, {"NO_COLOR", "", "always", false, true},
	} {
		t.Run(tc.key+tc.value+tc.mode, func(t *testing.T) {
			clearColorEnv(t)
			t.Setenv(tc.key, tc.value)
			if colorEnabled(tc.mode, tc.tty) != tc.want {
				t.Fatalf("policy mismatch %+v", tc)
			}
		})
	}
}

func TestAutoFlavorAndTokens(t *testing.T) {
	clearColorEnv(t)
	for _, tc := range []struct{ hint, flavor, want string }{
		{"0;15", "auto", catppuccin.Latte.Mauve().Hex},
		{"0;default;7", "auto", catppuccin.Latte.Mauve().Hex},
		{"15;0", "auto", catppuccin.Mocha.Mauve().Hex},
		{"", "auto", catppuccin.Mocha.Mauve().Hex},
		{"0;15", "mocha", catppuccin.Mocha.Mauve().Hex},
	} {
		t.Setenv("COLORFGBG", tc.hint)
		th := newTheme(os.Stdout, "always", tc.flavor)
		if th.Title.GetForeground() != lipgloss.Color(tc.want) {
			t.Fatalf("wrong flavor: %+v", tc)
		}
	}
	th := newTheme(os.Stdout, "always", "auto")
	got := th.Highlight("XIU2 IPv6 cf-ray -httping-code --theme [-n] 42% https://example.org/a-b#v2")
	for _, part := range []string{"XIU2 IPv6 cf-ray", th.Keyword.Render("-httping-code"), th.Keyword.Render("--theme"), th.Keyword.Render("[-n]"), th.Number.Render("42%"), th.Path.Render("https://example.org/a-b#v2")} {
		if !strings.Contains(got, part) {
			t.Fatalf("missing %q in %q", part, got)
		}
	}
}

func TestForceColorPipe(t *testing.T) {
	clearColorEnv(t)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	for _, key := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
		clearColorEnv(t)
		t.Setenv(key, "1")
		if !strings.Contains(newTheme(w, "auto", "auto").Title.Render("title"), "\x1b[") {
			t.Fatalf("%s ignored", key)
		}
		t.Setenv("TERM", "dumb")
		if got := newTheme(w, "always", "auto").Title.Render("title"); got != "title" {
			t.Fatalf("unexpected styling: %q", got)
		}
	}
}

func TestProgressThemes(t *testing.T) {
	clearColorEnv(t)
	prev := Out
	defer func() { Out = prev }()
	for _, tc := range []struct{ mode, theme, title string }{
		{"always", "mocha", catppuccin.Mocha.Mauve().Hex}, {"always", "latte", catppuccin.Latte.Mauve().Hex}, {"never", "mocha", catppuccin.Mocha.Mauve().Hex},
	} {
		Out = newTheme(os.Stdout, tc.mode, tc.theme)
		line := progressLine(2, 4, "2/4", "可用: 2", 60)
		heading := Out.Title.Render("测试")
		if Out.Title.GetForeground() != lipgloss.Color(tc.title) || !strings.Contains(line, "50%") || lipgloss.Width(line) != 59 {
			t.Fatalf("%q %q", heading, line)
		}
		if strings.Contains(line+heading, "\x1b") != (tc.mode == "always") {
			t.Fatalf("unexpected color mode %s", tc.mode)
		}
		bar := gradientProgress(5, 5)
		first, last := catppuccin.Mocha.Green().Hex, catppuccin.Mocha.Mauve().Hex
		if tc.theme == "latte" {
			first, last = catppuccin.Latte.Green().Hex, catppuccin.Latte.Mauve().Hex
		}
		if !strings.Contains(bar, Out.Title.Foreground(lipgloss.Color(first)).Bold(false).Render("█")) || !strings.Contains(bar, Out.Title.Foreground(lipgloss.Color(last)).Bold(false).Render("█")) {
			t.Fatalf("gradient endpoints missing for %s: %q", tc.theme, bar)
		}
		if (strings.Contains(bar, "\x1b")) != (tc.mode == "always") {
			t.Fatalf("unexpected gradient color mode %s", tc.mode)
		}
	}
}
