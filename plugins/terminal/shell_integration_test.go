package terminal

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/auron-labs/mygo/internal/wait"
	"github.com/auron-labs/mygo/plugins/terminal/internal/pty"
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

func TestShellIntegrationConnRestoresMouse(t *testing.T) {
	loadLib(t)
	conn := newPipe()
	term, err := New(Options{Conn: conn, ShellIntegration: true})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	mouseTracking := func() bool {
		term.mu.Lock()
		defer term.mu.Unlock()
		return term.term.MouseTracking()
	}

	const mouseOn = "\x1b[?1003h\x1b[?1006h"
	term.Feed([]byte(mouseOn + "\x1b]133;A\a"))
	if !mouseTracking() {
		t.Fatal("the first prompt cleared mouse reporting")
	}

	term.Feed([]byte("\x1b]133;C\a" + mouseOn + "\x1b]133;D;130\a\x1b]13"))
	if !mouseTracking() {
		t.Fatal("mouse reporting stopped before the prompt")
	}
	term.Feed([]byte("3;A\x1b\\$ "))
	if mouseTracking() {
		t.Fatal("mouse reporting stayed on after the command returned")
	}

	// The shell can set its own modes in the output after the prompt mark.
	term.Feed([]byte("\x1b]133;C\a" + mouseOn + "\x1b]133;A\a" + mouseOn))
	if !mouseTracking() {
		t.Fatal("the shell's prompt modes were cleared")
	}

	// A prompt inside a full-screen program does not return the outer PTY.
	term.Feed([]byte("\x1b]133;C\a\x1b[?1049h" + mouseOn + "\x1b]133;A\a"))
	if !mouseTracking() {
		t.Fatal("a prompt inside the alternate screen cleared mouse reporting")
	}
	term.Feed([]byte("\x1b[?1049l\x1b]133;A\a"))
	if mouseTracking() {
		t.Fatal("mouse reporting stayed on after returning to the main screen")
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
	feed := func(data string) { p.feed([]byte(data), nil, nil) }
	for _, part := range []string{"\x1b]13", "3;A;redraw=1\x1b", "\\prompt\x1b]133;B\a"} {
		feed(part)
	}
	if !p.atPrompt {
		t.Fatal("fragmented prompt was missed")
	}
	for _, data := range []string{"\x1b]2;title\a", "\x1b]133;Command\a", "\x1bP\x1b]133;C\a\x1b\\"} {
		feed(data)
		if !p.atPrompt {
			t.Fatalf("unrelated or opaque control data changed prompt state: %q", data)
		}
	}
	feed("\x1b]133;C\a")
	if p.atPrompt {
		t.Fatal("command output was marked as a prompt")
	}
	feed("\x1b]133;A;" + strings.Repeat("x", maxOSCPayload) + "\a")
	if p.atPrompt || len(p.body) > maxOSCPayload {
		t.Fatal("oversized OSC was retained or accepted")
	}
	feed("\x1b]133;A\x18ignored\a")
	if p.atPrompt {
		t.Fatal("canceled OSC was accepted")
	}
	feed("\x1b]133;A\a\x1bc")
	if p.atPrompt {
		t.Fatal("terminal reset retained prompt state")
	}
	feed("\x1b]133;N\a")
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
	defer func() {
		term.Close()
		wait.For(t, "zsh exit", term.Done()) // it writes its history first
	}()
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
	defer func() {
		term.Close()
		wait.For(t, "zsh exit", term.Done()) // it writes its history first
	}()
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

// A resize clears zsh's prompt, for zsh to draw it anew. It does not when its
// terminal has the size it knows again by the time it looks.
func TestShellIntegrationZshResizeThereAndBack(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a Unix zsh PTY")
	}
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	loadLib(t)
	config := t.TempDir()
	if err := os.WriteFile(filepath.Join(config, ".zshrc"), []byte("PROMPT='ready> '\nunset HISTFILE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", zsh)
	for _, test := range []struct {
		name       string
		cols, rows int
	}{{"width", 100, 24}, {"height", 80, 30}, {"both", 100, 30}} {
		t.Run(test.name, func(t *testing.T) {
			term, err := New(Options{ShellIntegration: true, Env: []string{"ZDOTDIR=" + config}})
			if err != nil {
				t.Fatal(err)
			}
			defer term.Close()
			term.Resize(80, 24)
			shown := func() bool { return strings.Contains(term.Text(), "ready>") }
			wait.Until(t, "initial zsh prompt", shown)
			for range 10 {
				term.Resize(test.cols, test.rows)
				term.Resize(80, 24)
				// Not at once: the prompt may go only now.
				time.Sleep(50 * time.Millisecond)
				wait.Until(t, "the prompt at the size it had", func() bool {
					cols, rows := term.Size()
					return cols == 80 && rows == 24 && shown()
				})
			}
		})
	}
}

// A view that bounces back to a size it just had still calls OnResize on the
// main thread and keeps the prompt.
func TestShellIntegrationZshViewResizeThereAndBack(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a Unix zsh PTY")
	}
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	loadLib(t)
	config := t.TempDir()
	if err := os.WriteFile(filepath.Join(config, ".zshrc"), []byte("PROMPT='ready> '\nunset HISTFILE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", zsh)
	var inFrame atomic.Bool
	var offMain atomic.Bool
	var sizes [][2]int
	term, err := New(Options{
		ShellIntegration: true,
		Env:              []string{"ZDOTDIR=" + config},
		OnResize: func(cols, rows int) {
			if !inFrame.Load() {
				offMain.Store(true)
			}
			sizes = append(sizes, [2]int{cols, rows})
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	inFrame.Store(true)
	tt := newTester(func() { show(term) }, 600, 400)
	inFrame.Store(false)
	frame := func() {
		inFrame.Store(true)
		tt.Frame()
		inFrame.Store(false)
	}
	origCols, origRows := term.Size()
	shown := func() bool { return strings.Contains(term.Text(), "ready>") }
	wait.Until(t, "initial zsh prompt", func() bool {
		frame()
		return shown()
	})
	sizes = nil
	tt.Resize(800, 400)
	frame()
	widerCols, _ := term.Size()
	if widerCols == origCols {
		t.Fatalf("wider view kept %d columns", origCols)
	}
	tt.Resize(600, 400)
	frame()
	wait.Until(t, "view returned to original size with prompt", func() bool {
		frame()
		cols, rows := term.Size()
		return cols == origCols && rows == origRows && shown()
	})
	if offMain.Load() {
		t.Fatal("OnResize ran off the main thread for a view")
	}
	want := [][2]int{{widerCols, origRows}, {origCols, origRows}}
	if len(sizes) != len(want) || sizes[0] != want[0] || sizes[1] != want[1] {
		t.Fatalf("OnResize saw %v, want %v", sizes, want)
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

func TestShellIntegrationLaunch(t *testing.T) {
	getenv := func(env []string, key string) string { v, _ := lookupEnv(env, key); return v }
	for _, tt := range []struct {
		name   string
		path   string
		args   []string
		except []string
		check  func(t *testing.T, o pty.Options, dir string)
	}{
		{"zsh", "/bin/zsh", []string{"-zsh"}, nil, func(t *testing.T, o pty.Options, dir string) {
			if getenv(o.Env, "ZDOTDIR") != dir || o.Args[0] != "-zsh" || len(o.Args) != 1 {
				t.Errorf("zsh: %q %q", o.Args, o.Env)
			}
		}},
		{"bash login", "/usr/local/bin/bash", []string{"-bash"}, nil, func(t *testing.T, o pty.Options, dir string) {
			if !slices.Equal(o.Args, []string{"-bash", "--posix"}) || getenv(o.Env, "ENV") != filepath.Join(dir, "integration.bash") ||
				getenv(o.Env, "MYGO_TERMINAL_ENV") != "user-env" || getenv(o.Env, "MYGO_TERMINAL_BASH") != "login" {
				t.Errorf("login bash: %q %q", o.Args, o.Env)
			}
		}},
		{"bash", "/usr/local/bin/bash", []string{"bash"}, nil, func(t *testing.T, o pty.Options, dir string) {
			if !slices.Equal(o.Args, []string{"bash", "--rcfile", filepath.ToSlash(filepath.Join(dir, "integration.bash"))}) ||
				getenv(o.Env, "ENV") != "user-env" || getenv(o.Env, "MYGO_TERMINAL_BASH") != "" {
				t.Errorf("bash: %q %q", o.Args, o.Env)
			}
			if _, ok := lookupEnv(o.Env, "MYGO_TERMINAL_ENV"); ok {
				t.Errorf("bash saved an ENV it keeps: %q", o.Env)
			}
		}},
		{"bash with arguments", "/usr/local/bin/bash", []string{"bash", "--norc"}, nil, nil},
		{"fish", "/usr/bin/fish", []string{"-fish"}, nil, func(t *testing.T, o pty.Options, dir string) {
			if getenv(o.Env, "XDG_DATA_DIRS") != dir+":/usr/local/share:/usr/share" || getenv(o.Env, "MYGO_TERMINAL_XDG_DATA_DIRS") != "" {
				t.Errorf("fish: %q", o.Env)
			}
		}},
		{"pwsh", "pwsh.exe", []string{"pwsh.exe"}, nil, func(t *testing.T, o pty.Options, dir string) {
			if len(o.Args) != 4 || !slices.Equal(o.Args[:3], []string{"pwsh.exe", "-NoExit", "-EncodedCommand"}) || o.Args[3] != powerShellEncode(pwshIntegration) {
				t.Errorf("pwsh: %q", o.Args)
			}
		}},
		{"powershell with arguments", "powershell.exe", []string{"powershell.exe", "-NoProfile"}, nil, nil},
		{"cmd", "cmd.exe", []string{"cmd.exe"}, nil, func(t *testing.T, o pty.Options, dir string) {
			if getenv(o.Env, "PROMPT") != `$E]9;9;$P$E\$E]133;A$E\$P$G$E]133;B$E\` {
				t.Errorf("cmd: %q", o.Env)
			}
		}},
		{"excepted", "/bin/zsh", []string{"-zsh"}, []string{"bash", "zsh"}, nil},
		{"another program", "/bin/sleep", []string{"sleep"}, nil, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			env := []string{"ENV=user-env", "PATH=/bin"}
			o := pty.Options{Path: tt.path, Args: slices.Clone(tt.args), Env: slices.Clone(env)}
			dir, _, err := integrate(&o, tt.except)
			if err != nil {
				t.Fatal(err)
			}
			if dir != "" {
				defer os.RemoveAll(dir)
			}
			if tt.check == nil {
				if dir != "" || !slices.Equal(o.Args, tt.args) || !slices.Equal(o.Env, env) {
					t.Errorf("changed: %q %q", o.Args, o.Env)
				}
				return
			}
			tt.check(t, o, dir)
		})
	}
}

func TestShellIntegrationWindowsDir(t *testing.T) {
	loadLib(t)
	share := filepath.FromSlash("//server/share/a b")
	term, err := New(Options{Conn: newPipe()})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	for _, tt := range []struct{ osc, want string }{
		{"7;file:///C:/Users/a%20b", filepath.FromSlash("C:/Users/a b")},
		{"7;file://host/d:/x", filepath.FromSlash("d:/x")},
		{"7;file://host/home/a%20b", "/home/a b"},
		{`9;9;C:\Users\a b`, `C:\Users\a b`},
		{"7;file:////server/share/a%20b", share},
	} {
		term.Feed([]byte("\x1b]" + tt.osc + "\x1b\\"))
		if got := term.Dir(); got != tt.want {
			t.Errorf("OSC %s: Dir() = %q, want %q", tt.osc, got, tt.want)
		}
	}
}

// shellCase is a shell to run with the integration, in a home of its
// startup files, which print "startup-ok" and set a prompt that shows
// the shell's level.
type shellCase struct {
	name  string
	path  string
	args  []string
	files map[string]string
	fail  string // a command that exits with 7
	// failAlone fails without a status of its own, after fail.
	failAlone string
	// resource sources the startup files again, nested starts the shell
	// within itself, and nestedPrompt is the nested shell's prompt.
	resource, nested, nestedPrompt string
	commands                       bool // marks commands (C, D)
}

func shellCases() []shellCase {
	var cases []shellCase
	look := func(name string) string {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
		return ""
	}
	// Sourced again, it assigns PROMPT_COMMAND over the integration's hooks.
	bashrc := "echo startup-ok\nPS1='[$SHLVL]\\$ '\nPROMPT_COMMAND='user_prompt=1'\n"
	// Defined again, the prompt function stays wrapped. A definition leaves
	// $? as the failed command before it did: the pipeline after it succeeds.
	pwshPrompt := "function prompt { 'PS> ' }; Get-Location | Out-Null"
	if runtime.GOOS == "windows" {
		if p := look("pwsh"); p != "" {
			cases = append(cases, shellCase{name: "pwsh", path: p, args: []string{"pwsh.exe"}, fail: "cmd /c exit 7", failAlone: "Get-Item missing", resource: pwshPrompt, commands: true})
		}
		if p := look("powershell"); p != "" {
			cases = append(cases, shellCase{name: "powershell", path: p, args: []string{"powershell.exe"}, fail: "cmd /c exit 7", failAlone: "Get-Item missing", resource: pwshPrompt, commands: true})
		}
		cases = append(cases, shellCase{name: "cmd", path: os.Getenv("COMSPEC"), args: []string{"cmd.exe"}})
		if p := filepath.Join(os.Getenv("ProgramFiles"), "Git", "bin", "bash.exe"); look(p) != "" {
			cases = append(cases, shellCase{name: "git bash", path: p, args: []string{"bash.exe"}, files: map[string]string{".bashrc": bashrc}, fail: "(exit 7)", resource: "source ~/.bashrc", commands: true})
		}
		return cases
	}
	if p := look("bash"); p != "" {
		cases = append(cases,
			shellCase{name: "bash login", path: p, args: []string{"-bash"}, files: map[string]string{".bash_profile": bashrc, ".bashrc": "PS1='[$SHLVL]\\$ '\n"}, fail: "(exit 7)", resource: "source ~/.bash_profile", nested: "bash", nestedPrompt: "[2]$ ", commands: true},
			shellCase{name: "bash", path: p, args: []string{"bash"}, files: map[string]string{".bashrc": "set -u\n" + bashrc}, fail: "(exit 7)", resource: "source ~/.bashrc", nested: "bash", nestedPrompt: "[2]$ ", commands: true})
	}
	if runtime.GOOS == "darwin" && look("bash") != "/bin/bash" {
		// Apple's bash 3.2, which starts otherwise and marks commands with a DEBUG trap.
		cases = append(cases, shellCase{name: "apple bash login", path: "/bin/bash", args: []string{"-bash"}, files: map[string]string{".bash_profile": bashrc + "trap 'user_trap=1' DEBUG\n", ".bashrc": "PS1='[$SHLVL]\\$ '\n"}, fail: "(exit 7)", resource: "source ~/.bash_profile", nested: "/bin/bash", nestedPrompt: "[2]$ ", commands: true})
	}
	if p := look("zsh"); p != "" {
		cases = append(cases, shellCase{name: "zsh", path: p, args: []string{"-zsh"}, files: map[string]string{".zshrc": "echo startup-ok\nPROMPT='[%L]%# '\n"}, fail: "(exit 7)", resource: "source ~/.zshrc", nested: "zsh", nestedPrompt: "[2]% ", commands: true})
	}
	if p := look("fish"); p != "" {
		config := "echo startup-ok\nfunction fish_prompt; echo -n \"[$SHLVL]> \"; end\n"
		cases = append(cases, shellCase{name: "fish", path: p, args: []string{"-fish"}, files: map[string]string{".config/fish/config.fish": config}, fail: "sh -c 'exit 7'", resource: "source ~/.config/fish/config.fish", commands: true})
	}
	if p := look("pwsh"); p != "" {
		cases = append(cases, shellCase{name: "pwsh", path: p, args: []string{"pwsh"}, fail: "sh -c 'exit 7'", failAlone: "Get-Item missing", resource: pwshPrompt, commands: true})
	}
	return cases
}

// shellRun is a shell running with the integration in a pseudo-terminal.
type shellRun struct {
	p   *pty.PTY
	mu  sync.Mutex
	out []byte
}

func (s *shellRun) output() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return string(s.out)
}

var shellMarkRE = regexp.MustCompile(`\x1b\](7;[^\x07\x1b]*|9;9;[^\x07\x1b]*|133;[A-Z][^\x07\x1b]*)(?:\x07|\x1b\\)`)

// marks returns the prompt and command marks of out in order: "A", "B",
// "C" and "D;status".
func marks(out string) []string {
	var marks []string
	for _, m := range shellMarkRE.FindAllStringSubmatch(out, -1) {
		mark, ok := strings.CutPrefix(m[1], "133;")
		if !ok || mark[0] == 'P' {
			continue
		}
		if mark[0] == 'D' {
			code, _, _ := strings.Cut(strings.TrimPrefix(mark, "D;"), ";")
			marks = append(marks, "D;"+code)
		} else {
			marks = append(marks, mark[:1])
		}
	}
	return marks
}

// enter types line and waits for the next prompt's end.
func (s *shellRun) enter(t *testing.T, line string) {
	t.Helper()
	n := strings.Count(s.output(), "\x1b]133;B")
	if _, err := s.p.Write([]byte(line + "\r")); err != nil {
		t.Fatal(err)
	}
	wait.Until(t, "the prompt after "+line, func() bool { return strings.Count(s.output(), "\x1b]133;B") > n })
}

func TestShellIntegrationShells(t *testing.T) {
	cases := shellCases()
	if len(cases) == 0 {
		t.Skip("no shell to integrate is installed")
	}
	loadLib(t)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			for name, content := range c.files {
				path := filepath.Join(home, name)
				if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			sub := filepath.Join(home, "a b")
			if err := os.Mkdir(sub, 0o700); err != nil {
				t.Fatal(err)
			}
			env := []string{"HOME=" + home, "SHLVL=0"}
			for _, key := range []string{"ZDOTDIR", "ENV", "BASH_ENV", "PROMPT_COMMAND", "XDG_CONFIG_HOME", "XDG_DATA_HOME"} {
				env = append(env, key+"=")
			}
			o := pty.Options{Path: c.path, Args: c.args, Dir: home, Env: environment(env), Cols: 200, Rows: 50}
			o.Env = slices.DeleteFunc(o.Env, func(kv string) bool { return strings.HasSuffix(kv, "=") && !strings.HasPrefix(kv, "HOME=") })
			dir, _, err := integrate(&o, nil)
			if err != nil {
				t.Fatal(err)
			}
			if dir != "" {
				defer os.RemoveAll(dir)
			}
			p, err := pty.Start(o)
			if err != nil {
				t.Fatal(err)
			}
			s := &shellRun{p: p}
			read := make(chan struct{})
			go func() {
				defer close(read)
				buf := make([]byte, 4096)
				asked := 0
				for {
					n, err := p.Read(buf)
					s.mu.Lock()
					s.out = append(s.out, buf[:n]...)
					// PSReadLine asks where the cursor is, as a terminal would answer.
					for ; strings.Count(string(s.out), "\x1b[6n") > asked; asked++ {
						p.Write([]byte("\x1b[1;1R"))
					}
					s.mu.Unlock()
					if err != nil {
						return
					}
				}
			}()
			defer func() {
				p.Close()
				<-read
				p.Wait() // it writes its history before exit
				if t.Failed() {
					t.Logf("output: %q", s.output())
				}
			}()
			wait.Until(t, "the first prompt", func() bool { return slices.Contains(marks(s.output()), "B") })
			if strings.Contains(s.output(), "unbound variable") {
				t.Fatal("the integration read an unset variable")
			}
			if c.files != nil && strings.Count(s.output(), "startup-ok") != 1 {
				t.Fatal("the startup files did not run exactly once")
			}
			s.enter(t, `cd "a b"`)
			cdDir := lastDir(t, s.output())
			if c.fail != "" {
				s.enter(t, c.fail)
			}
			want := []string{"A", "B", "C", "D;0", "A", "B", "C", "D;7", "A", "B"}
			if c.failAlone != "" {
				s.enter(t, c.failAlone)
				want = append(want, "C", "D;1", "A", "B")
			}
			if c.resource != "" {
				s.enter(t, c.resource)
				s.enter(t, "cd ..")
				want = append(want, "C", "D;0", "A", "B", "C", "D;0", "A", "B")
			}
			if !c.commands {
				want = []string{"A", "B", "A", "B"}
			}
			got := marks(s.output())
			// zsh ends a command at its first prompt, which none started.
			if i := slices.Index(got, "C"); i > 0 {
				head := slices.DeleteFunc(slices.Clone(got[:i]), func(m string) bool { return strings.HasPrefix(m, "D") })
				got = append(head, got[i:]...)
			}
			if !slices.Equal(got, want) {
				t.Fatalf("marks = %q, want %q", got, want)
			}
			if !sameDir(cdDir, sub) {
				t.Fatalf("after cd, Dir() = %q, want %q", cdDir, sub)
			}
			if c.nested == "" {
				return
			}
			before := len(marks(s.output()))
			if _, err := p.Write([]byte(c.nested + "\r")); err != nil {
				t.Fatal(err)
			}
			wait.Until(t, "the nested prompt", func() bool { return strings.Contains(s.output(), c.nestedPrompt) })
			s.enter(t, "exit")
			if nested := marks(s.output())[before:]; !slices.Equal(nested, []string{"C", "D;0", "A", "B"}) {
				t.Fatalf("the nested shell's marks = %q, want the outer command's alone", nested)
			}
		})
	}
}

// lastDir returns the directory the shell's output reported last, as Dir
// reads it.
func lastDir(t *testing.T, out string) string {
	term, err := New(Options{Conn: newPipe()})
	if err != nil {
		t.Fatal(err)
	}
	defer term.Close()
	term.Feed([]byte(out))
	return term.Dir()
}

func sameDir(a, b string) bool {
	sa, err := os.Stat(a)
	if err != nil {
		return false
	}
	sb, err := os.Stat(b)
	return err == nil && os.SameFile(sa, sb)
}

func TestShellIntegrationZshReportsDir(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("requires a Unix zsh PTY")
	}
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh is not installed")
	}
	loadLib(t)
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	sub := filepath.Join(root, "odd dir", "中文 %#?")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SHELL", zsh)
	t.Setenv("HOME", t.TempDir()) // no user configuration that reports it
	changes := make(chan string, 16)
	term, err := New(Options{Dir: root, ShellIntegration: true, OnDirChange: func(dir string) { changes <- dir }})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		term.Close()
		wait.For(t, "zsh exit", term.Done()) // it writes its history first
	}()
	term.Resize(100, 24)
	next := func(what string) string {
		select {
		case dir := <-changes:
			return dir
		case <-wait.Context(t).Done():
			t.Fatalf("%s: no directory change (Dir %q): %q", what, term.Dir(), term.Text())
			return ""
		}
	}
	if got := next("the first prompt"); got != root {
		t.Fatalf("the first prompt reported %q, want %q", got, root)
	}
	// Reported on chpwd, while the command after cd still runs. A glob
	// names the directory: a line editor without a UTF-8 locale would
	// mangle typed text.
	term.Send([]byte("cd odd\\ dir/* && read -r\r"))
	if got := next("cd"); got != sub {
		t.Fatalf("cd reported %q, want %q", got, sub)
	}
	if got := term.Dir(); got != sub {
		t.Fatalf("Dir is %q, want %q", got, sub)
	}
	term.Send([]byte("\r"))
	// A subshell, a command substitution and redirected output change
	// nothing; the marker shows they ran.
	term.Send([]byte("(cd /); x=$(cd / && pwd); cd / >/dev/null; cd - >/dev/null; print -r -- done-$x\r"))
	wait.Until(t, "the commands", func() bool { return strings.Contains(term.Text(), "done-/") })
	term.Send([]byte("cd ..\r"))
	if got := next("cd .."); got != filepath.Dir(sub) {
		t.Fatalf("cd .. reported %q, want %q", got, filepath.Dir(sub))
	}
	select {
	case dir := <-changes:
		t.Fatalf("an extra directory change was reported: %q", dir)
	default:
	}
}
