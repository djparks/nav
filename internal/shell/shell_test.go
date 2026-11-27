package shell

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEveryListedShellHasAWidget(t *testing.T) {
	for _, name := range Shells() {
		script, err := Widget(name, "nav")
		if err != nil {
			t.Errorf("Widget(%q) error = %v", name, err)
			continue
		}
		if !strings.Contains(script, ttyRedirect) {
			t.Errorf("%s widget does not give nav the terminal (%s):\n%s", name, ttyRedirect, script)
		}
		if !strings.Contains(script, "_nav_widget") {
			t.Errorf("%s widget does not define _nav_widget:\n%s", name, script)
		}
		if !strings.Contains(script, "--print") {
			t.Errorf("%s widget does not call nav --print:\n%s", name, script)
		}
		if strings.Contains(script, placeholder) {
			t.Errorf("%s widget still contains %s", name, placeholder)
		}
	}
}

func TestShellsIsSortedAndComplete(t *testing.T) {
	got := Shells()
	want := []string{"bash", "zsh"}

	if len(got) != len(want) {
		t.Fatalf("Shells() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Shells()[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestWidgetRejectsAnUnknownShell(t *testing.T) {
	_, err := Widget("fish", "nav")
	if err == nil {
		t.Fatal("Widget(\"fish\") error = nil, want an error")
	}
	// The message has to say what is available, or the user is left guessing.
	if !strings.Contains(err.Error(), "bash, zsh") {
		t.Errorf("error = %q, want it to list the available shells", err)
	}
}

func TestWidgetIgnoresCaseAndSpaces(t *testing.T) {
	for _, name := range []string{"ZSH", " zsh", "Zsh\n"} {
		if _, err := Widget(name, "nav"); err != nil {
			t.Errorf("Widget(%q) error = %v, want it accepted", name, err)
		}
	}
}

func TestWidgetQuotesTheNavCommand(t *testing.T) {
	script, err := Widget("bash", "/opt/my tools/nav")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(script, `'/opt/my tools/nav' --print`) {
		t.Errorf("widget does not quote a path with a space:\n%s", script)
	}
}

func TestQuote(t *testing.T) {
	tests := []struct{ in, want string }{
		{"nav", "'nav'"},
		{"/usr/local/bin/nav", "'/usr/local/bin/nav'"},
		{"/my tools/nav", "'/my tools/nav'"},
		{"/it's/nav", `'/it'\''s/nav'`},
	}

	for _, tt := range tests {
		if got := Quote(tt.in); got != tt.want {
			t.Errorf("Quote(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestNavCommandPrefersThePath(t *testing.T) {
	found := func(string) (string, error) { return "/usr/local/bin/nav", nil }
	if got := NavCommand("/build/nav", found); got != "nav" {
		t.Errorf("NavCommand() = %q, want %q when nav is on the PATH", got, "nav")
	}
}

func TestNavCommandFallsBackToTheExecutable(t *testing.T) {
	missing := func(string) (string, error) { return "", errors.New("not found") }
	if got := NavCommand("/build/nav", missing); got != "/build/nav" {
		t.Errorf("NavCommand() = %q, want the executable's own path", got)
	}
	if got := NavCommand("", missing); got != "nav" {
		t.Errorf("NavCommand() = %q, want %q when there is nothing better", got, "nav")
	}
}

// TestWidgetsAreValidShellScripts asks each shell to parse its own snippet.
// A syntax error in shell code the user is told to eval would be nav's fault,
// and no Go test can spot one.
func TestWidgetsAreValidShellScripts(t *testing.T) {
	for _, name := range Shells() {
		t.Run(name, func(t *testing.T) {
			bin, err := exec.LookPath(name)
			if err != nil {
				t.Skipf("%s is not installed", name)
			}

			script, err := Widget(name, "nav")
			if err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(t.TempDir(), "widget."+name)
			if err := os.WriteFile(file, []byte(script), 0o644); err != nil {
				t.Fatal(err)
			}

			// -n parses without running, which is all that can be checked
			// outside an interactive shell.
			out, err := exec.Command(bin, "-n", file).CombinedOutput()
			if err != nil {
				t.Errorf("%s -n rejected the widget: %v\n%s", name, err, out)
			}
		})
	}
}

// TestBashWidgetInsertsAtTheCursor runs the bash widget's line surgery for
// real, with a stub standing in for nav. The readline variables cannot be
// exercised any other way: an interactive shell is needed to press Ctrl-G,
// but the function itself is just string handling and can be called directly.
func TestBashWidgetInsertsAtTheCursor(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "nav")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\necho 'docker ps -a'\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	script, err := Widget("bash", stub)
	if err != nil {
		t.Fatal(err)
	}
	// The snippet hands nav the terminal, and a test has none. Reading the
	// stub's "keys" from /dev/null changes nothing about the line surgery
	// below, which is what is under test.
	script = strings.Replace(script, ttyRedirect, "</dev/null", 1)

	file := filepath.Join(dir, "widget.bash")
	if err := os.WriteFile(file, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}

	// `bind -x` warns when line editing is off, hence the discarded stderr.
	// READLINE_LINE and READLINE_POINT are set by hand to stand for a line
	// being edited with the cursor after "run ".
	driver := `source ` + file + ` 2>/dev/null
READLINE_LINE="run  # later"
READLINE_POINT=4
_nav_widget
printf '%s|%s\n' "$READLINE_LINE" "$READLINE_POINT"`

	out, err := exec.Command(bash, "-c", driver).Output()
	if err != nil {
		t.Fatalf("bash failed: %v", err)
	}

	const want = "run docker ps -a # later|16\n"
	if string(out) != want {
		t.Errorf("line after the widget = %q, want %q", out, want)
	}
}

// TestBashWidgetLeavesTheLineAloneWhenNothingIsChosen covers quitting the
// list: nav prints nothing, and the line being edited must not change.
func TestBashWidgetLeavesTheLineAloneWhenNothingIsChosen(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash is not installed")
	}
	dir := t.TempDir()
	stub := filepath.Join(dir, "nav")
	if err := os.WriteFile(stub, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	script, err := Widget("bash", stub)
	if err != nil {
		t.Fatal(err)
	}
	// The snippet hands nav the terminal, and a test has none. Reading the
	// stub's "keys" from /dev/null changes nothing about the line surgery
	// below, which is what is under test.
	script = strings.Replace(script, ttyRedirect, "</dev/null", 1)

	file := filepath.Join(dir, "widget.bash")
	if err := os.WriteFile(file, []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}

	driver := `source ` + file + ` 2>/dev/null
READLINE_LINE="git status"
READLINE_POINT=3
_nav_widget
printf '%s|%s\n' "$READLINE_LINE" "$READLINE_POINT"`

	out, err := exec.Command(bash, "-c", driver).Output()
	if err != nil {
		t.Fatalf("bash failed: %v", err)
	}
	if want := "git status|3\n"; string(out) != want {
		t.Errorf("line after the widget = %q, want it unchanged (%q)", out, want)
	}
}
