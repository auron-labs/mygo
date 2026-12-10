package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/auron-labs/mygo/internal/wait"
)

func TestShellIntegrationMarkedPromptResize(t *testing.T) {
	loadLib(t)
	term, err := New(Options{Conn: newPipe(), ShellIntegration: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Resize(100, 20)
	term.Feed([]byte("history\r\n\x1b]133;A\a\r\n\x1b[Aresize-prompt\x1b[90Gclock\r\n> pending-command\x1b]133;B\a"))
	// The rows stay, shrink by one, grow or shrink by more.
	for _, size := range [][2]int{{80, 20}, {100, 19}, {40, 18}, {120, 24}, {80, 23}, {60, 23}} {
		cols, rows := size[0], size[1]
		term.Resize(cols, rows)
		want := "history\nresize-prompt" + strings.Repeat(" ", cols-18) + "clock\n> pending-command"
		if got := term.Text(); got != "history" {
			t.Fatalf("at %dx%d, the prompt was left: %q", cols, rows, got)
		}
		term.Feed([]byte(fmt.Sprintf("\r\x1b[A\x1b]133;A\aresize-prompt\x1b[%dGclock\r\n> pending-command\x1b]133;B\a", cols-4)))
		if got := term.Text(); got != want {
			t.Fatalf("at %dx%d: %q", cols, rows, got)
		}
	}
	term.Feed([]byte("\x1b]133;C\a\r\n"))
	output := strings.Repeat("long command output ", 20)
	term.Feed([]byte(output))
	term.Resize(40, 10)
	term.Resize(120, 30)
	if got := term.Text(); !strings.Contains(got, strings.TrimSpace(output)) {
		t.Fatalf("resizing command output lost text: %q", got)
	}
}

func TestShellIntegrationPreservesAlternateScreen(t *testing.T) {
	loadLib(t)
	term, err := New(Options{Conn: newPipe(), ShellIntegration: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Resize(100, 20)
	term.Feed([]byte("\x1b]133;A\aprompt\x1b]133;B\a\x1b[?1049halt-program"))
	term.Resize(40, 20)
	if got := term.Text(); !strings.Contains(got, "alt-program") {
		t.Fatalf("prompt tracking cleared a full-screen program: %q", got)
	}
}

func TestShellIntegrationOtherShells(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("runs sleep")
	}
	loadLib(t)
	term, err := New(Options{Command: []string{"sleep", "60"}, ShellIntegration: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	if term.shellDir != "" {
		t.Fatal("a program other than zsh was configured")
	}
	// Its own marks don't make it redraw its prompt on a resize: the
	// prompt stays, as without ShellIntegration.
	term.Feed([]byte("\x1b]133;A\aprompt\x1b]133;B\a"))
	term.Resize(40, 24)
	if got := term.Text(); got != "prompt" {
		t.Fatalf("the prompt of a program other than zsh was cleared: %q", got)
	}
}

func TestShellIntegrationUserStartup(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires zsh")
	}
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	for _, custom := range []bool{false, true} {
		t.Run(fmt.Sprint(custom), func(t *testing.T) {
			home := t.TempDir()
			config := home
			env := []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "TERM=xterm-256color"}
			if custom {
				config = t.TempDir()
				env = append(env, "ZDOTDIR="+config)
			}
			for _, name := range []string{".zshenv", ".zprofile", ".zshrc", ".zlogin"} {
				if err := os.WriteFile(filepath.Join(config, name), []byte("print -r -- startup-"+name+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			env, dir, err := zshEnvironment(env)
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(dir)
			cmd := exec.CommandContext(wait.Context(t), zsh, "-lic", `print -r -- restored:${+ZDOTDIR}:${ZDOTDIR-unset}:${+MYGO_TERMINAL_ZDOTDIR}`)
			cmd.Env = env
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("zsh startup: %v: %s", err, output)
			}
			for _, name := range []string{".zshenv", ".zprofile", ".zshrc", ".zlogin"} {
				if strings.Count(string(output), "startup-"+name) != 1 {
					t.Fatalf("startup file %s did not run exactly once: %q", name, output)
				}
			}
			want := "restored:0:unset:0"
			if custom {
				want = "restored:1:" + config + ":0"
			}
			if !strings.Contains(string(output), want) {
				t.Fatalf("ZDOTDIR was not restored: %q", output)
			}
		})
	}
}

func TestShellIntegrationPromptTracker(t *testing.T) {
	var p promptTracker
	for _, part := range []string{"\x1b]13", "3;A;redraw=1\x1b", "\\prompt\x1b]133;B\a"} {
		p.feed([]byte(part))
	}
	if !p.atPrompt {
		t.Fatal("fragmented prompt was missed")
	}
	for _, data := range []string{"\x1b]2;title\a", "\x1b]133;Command\a", "\x1bP\x1b]133;C\a\x1b\\"} {
		p.feed([]byte(data))
		if !p.atPrompt {
			t.Fatalf("unrelated or opaque control data changed prompt state: %q", data)
		}
	}
	p.feed([]byte("\x1b]133;C\a"))
	if p.atPrompt {
		t.Fatal("command output was marked as a prompt")
	}
	p.feed([]byte("\x1b]133;A;" + strings.Repeat("x", maxOSCPayload) + "\a"))
	if p.atPrompt || len(p.body) > maxOSCPayload {
		t.Fatal("oversized OSC was retained or accepted")
	}
	p.feed([]byte("\x1b]133;A\x18ignored\a"))
	if p.atPrompt {
		t.Fatal("canceled OSC was accepted")
	}
	p.feed([]byte("\x1b]133;A\a\x1bc"))
	if p.atPrompt {
		t.Fatal("terminal reset retained prompt state")
	}
	p.feed([]byte("\x1b]133;N\a"))
	if !p.atPrompt {
		t.Fatal("a new command's prompt was missed")
	}
}

func TestShellIntegrationZshCommand(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a Unix zsh PTY")
	}
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	loadLib(t)
	config := t.TempDir()
	if err := os.WriteFile(filepath.Join(config, ".zshrc"), []byte("PROMPT='ready> '\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", zsh)
	commands := make(chan commandEvent, 8)
	term, err := New(Options{
		ShellIntegration: true,
		Env:              []string{"ZDOTDIR=" + config},
		OnCommand: func(running bool, line string, exitCode int) {
			commands <- commandEvent{running: running, line: line, exitCode: exitCode}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Resize(80, 24)
	wait.Until(t, "the zsh prompt", func() bool { return strings.Contains(term.Text(), "ready>") })
	const line = "printf x | cat; sh -c 'exit 7'"
	term.Send([]byte("\r" + line + "\r"))
	started := wait.For(t, "the command to start", commands)
	if started != (commandEvent{running: true, line: line}) {
		t.Fatalf("start = %#v, want the command line", started)
	}
	finished := wait.For(t, "the command to finish", commands)
	if finished != (commandEvent{line: line, exitCode: 7}) {
		t.Fatalf("finish = %#v, want the command line and exit 7", finished)
	}
	select {
	case extra := <-commands:
		t.Fatalf("the compound command fired another event: %#v", extra)
	default:
	}
}

func TestShellIntegrationZshThemeCommandMarks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a Unix zsh PTY")
	}
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	loadLib(t)
	config := t.TempDir()
	theme := `autoload -Uz add-zsh-hook
typeset -gi _p9k__iterm_cmd=0
_p9k_iterm2_precmd() {
  builtin zle && return
  if (( _p9k__iterm_cmd )) && [[ -t 1 ]]; then
    (( _p9k__iterm_cmd == 1 )) && builtin print -n '\e]133;C;\a'
    builtin printf '\e]133;D;%s\a' $1
  fi
  typeset -gi _p9k__iterm_cmd=1
}
_p9k_iterm2_preexec() {
  if [[ -t 1 ]]; then
    if (( ${+__p9k_use_osc133_c_cmdline} )); then
      () {
        emulate -L zsh -o extended_glob -o no_multibyte
        local MATCH MBEGIN MEND
        builtin printf '\e]133;C;cmdline_url=%s\a' "${1//(#m)[^a-zA-Z0-9"\/:_.-!'()~"]/%${(l:2::0:)$(([##16]#MATCH))}}"
      } "$1"
    else
      builtin print -n '\e]133;C;\a'
    fi
  fi
  typeset -gi _p9k__iterm_cmd=2
}
_theme_precmd() {
  local code=$?
  _p9k_iterm2_precmd $code
  precmd_functions=(${(@)precmd_functions:#_theme_precmd} _theme_precmd)
}
_theme_preexec() {
  _p9k_iterm2_preexec "$1"
}
add-zsh-hook precmd _theme_precmd
add-zsh-hook preexec _theme_preexec
PROMPT='theme> '
`
	if err := os.WriteFile(filepath.Join(config, ".zshrc"), []byte(theme), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", zsh)
	commands := make(chan commandEvent, 8)
	term, err := New(Options{
		ShellIntegration: true,
		Env:              []string{"ZDOTDIR=" + config},
		OnCommand: func(running bool, line string, exitCode int) {
			commands <- commandEvent{running: running, line: line, exitCode: exitCode}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Resize(80, 24)
	wait.Until(t, "the theme prompt", func() bool { return strings.Contains(term.Text(), "theme>") })

	const line = "sh -c 'exit 7'"
	term.Send([]byte("\r" + line + "\r"))
	started := wait.For(t, "the theme command to start", commands)
	if started != (commandEvent{running: true, line: line}) {
		t.Fatalf("start = %#v, want one start with the command line", started)
	}
	finished := wait.For(t, "the theme command to finish", commands)
	if finished != (commandEvent{line: line, exitCode: 7}) {
		t.Fatalf("finish = %#v, want the command line and exit 7", finished)
	}

	term.Send([]byte("\rprint after-empty\r"))
	started = wait.For(t, "the sentinel command to start", commands)
	if started != (commandEvent{running: true, line: "print after-empty"}) {
		t.Fatalf("after an empty Enter, start = %#v, want only the sentinel", started)
	}
	finished = wait.For(t, "the sentinel command to finish", commands)
	if finished != (commandEvent{line: "print after-empty"}) {
		t.Fatalf("sentinel finish = %#v", finished)
	}
	select {
	case extra := <-commands:
		t.Fatalf("the theme fired another event: %#v", extra)
	default:
	}
}

func TestShellIntegrationZshResize(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a Unix zsh PTY")
	}
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	loadLib(t)
	config := filepath.Join(t.TempDir(), "user config")
	if err := os.MkdirAll(config, 0o700); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		".zshenv": "export STARTUP_ENV=loaded\nprint -r -- startup-env:$ZDOTDIR:$NO_COLOR\n",
		".zshrc":  "setopt promptsubst\nPROMPT=$'resize-prompt:${COLUMNS}${(l:COLUMNS-24:)}clock\\n> '\nRPROMPT=right-prompt\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(config, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("SHELL", zsh)
	term, err := New(Options{ShellIntegration: true, Env: []string{"ZDOTDIR=" + config, "NO_COLOR=user-preference"}})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Resize(100, 24)
	wait.Until(t, "initial zsh prompt", func() bool { return strings.Contains(term.Text(), "right-prompt") })
	if got := term.Text(); strings.Count(got, "startup-env:") != 1 || !strings.Contains(got, config+":user-preference") {
		t.Fatalf("user startup/environment not preserved: %q", got)
	}
	term.Send([]byte("echo pending-command"))
	wait.Until(t, "pending input", func() bool { return strings.Contains(term.Text(), "echo pending-command") })
	for _, cols := range []int{40, 120, 60, 100, 40} {
		term.Resize(cols, 24)
		wait.Until(t, fmt.Sprintf("zsh redraw at %d columns", cols), func() bool {
			text := term.Text()
			return strings.Contains(text, fmt.Sprintf("resize-prompt:%d", cols)) && strings.Contains(text, "echo pending-command")
		})
		if got := term.Text(); strings.Count(got, "resize-prompt:") != 1 {
			t.Fatalf("prompt duplicated at %d columns: %q", cols, got)
		}
	}
	for name, want := range files {
		got, err := os.ReadFile(filepath.Join(config, name))
		if err != nil || string(got) != want {
			t.Fatal("shell integration modified user startup files")
		}
	}
	dir := term.shellDir
	term.Close()
	wait.For(t, "zsh exit", term.Done())
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("temporary shell configuration was not removed: %v", err)
	}
}

func TestShellIntegrationCloseBeforeStart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires zsh")
	}
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	loadLib(t)
	t.Setenv("SHELL", zsh)
	t.Setenv("HOME", t.TempDir())
	term, err := New(Options{ShellIntegration: true})
	if err != nil {
		t.Fatal(err)
	}
	dir := term.shellDir
	term.Close()
	wait.For(t, "unstarted terminal close", term.Done())
	if dir == "" {
		t.Fatal("zsh integration was not configured")
	}
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("temporary configuration leaked before start: %v", err)
	}
}
