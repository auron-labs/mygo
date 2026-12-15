package terminal

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/auron-labs/mygo/plugins/terminal/internal/pty"
)

// Ghostty's C API preserves prompts by default. zsh instead redraws the
// whole prompt on SIGWINCH; the final C leaves the initial screen unmarked.
const promptRedraw = "\x1b]133;A;redraw=1\a\x1b]133;C\a"

// shellName is the name ShellIntegrationExcept knows the shell at path by.
func shellName(path string) string {
	return strings.TrimSuffix(strings.ToLower(filepath.Base(path)), ".exe")
}

// integrate makes the shell o starts report its directory, prompts and
// commands (Options.ShellIntegration). It returns the temporary directory
// of the scripts it wrote, if any, and whether the shell redraws its
// prompt on a resize. bash and PowerShell are integrated through their
// arguments, so only when the app gave none of its own.
func integrate(o *pty.Options, except []string) (dir string, redraws bool, err error) {
	name := shellName(o.Path)
	if slices.Contains(except, name) {
		return "", false, nil
	}
	ownArgs := len(o.Args) > 1
	switch name {
	case "zsh":
		o.Env, dir, err = zshEnvironment(o.Env)
		return dir, err == nil, err
	case "bash":
		// System32's bash.exe is WSL's, whose bash cannot read a Windows path.
		if ownArgs || runtime.GOOS == "windows" && strings.HasPrefix(strings.ToLower(o.Path), strings.ToLower(os.Getenv("SystemRoot")+`\`)) {
			return "", false, nil
		}
		dir, err = bashLaunch(o)
	case "fish":
		o.Env, dir, err = fishEnvironment(o.Env)
	case "pwsh", "powershell":
		if !ownArgs {
			// The command runs after the profiles; scripts in files would
			// be subject to the execution policy.
			o.Args = append(o.Args, "-NoExit", "-EncodedCommand", powerShellEncode(pwshIntegration))
		}
	case "cmd":
		o.Env = cmdEnvironment(o.Env)
	}
	return dir, false, err
}

// writeScript writes content to name in a new temporary directory, which
// it returns.
func writeScript(name, content string) (string, error) {
	dir, err := os.MkdirTemp("", "mygo-shell-")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		os.RemoveAll(dir)
		return "", err
	}
	return dir, nil
}

// lookupEnv returns the value of key in env, and whether it is set.
func lookupEnv(env []string, key string) (string, bool) {
	for _, kv := range slices.Backward(env) {
		if k, v, _ := strings.Cut(kv, "="); sameEnvKey(k, key) {
			return v, true
		}
	}
	return "", false
}

// setenv sets kv ("KEY=value") in env.
func setenv(env []string, kv string) []string {
	key, _, _ := strings.Cut(kv, "=")
	for i, e := range env {
		if k, _, _ := strings.Cut(e, "="); sameEnvKey(k, key) {
			env[i] = kv
			return env
		}
	}
	return append(env, kv)
}

// sameEnvKey reports whether a and b name the same variable: Windows
// ignores their case.
func sameEnvKey(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func zshEnvironment(env []string) ([]string, string, error) {
	dir, err := writeScript(".zshenv", zshIntegration)
	if err != nil {
		return nil, "", err
	}
	clean := make([]string, 0, len(env)+1)
	var original string
	var hadOriginal bool
	for _, entry := range env {
		if value, ok := strings.CutPrefix(entry, "ZDOTDIR="); ok {
			original, hadOriginal = value, true
		} else if !strings.HasPrefix(entry, "MYGO_TERMINAL_ZDOTDIR=") {
			clean = append(clean, entry)
		}
	}
	if hadOriginal {
		clean = append(clean, "MYGO_TERMINAL_ZDOTDIR="+original)
	}
	return append(clean, "ZDOTDIR="+dir), dir, nil
}

// Restore ZDOTDIR before sourcing any user configuration. Install hooks at
// the first precmd, after startup files and prompt themes have loaded. P10k
// emits its own markers when asked, including asynchronous prompt updates.
const zshIntegration = `if (( ${+MYGO_TERMINAL_ZDOTDIR} )); then
  export ZDOTDIR=$MYGO_TERMINAL_ZDOTDIR
  unset MYGO_TERMINAL_ZDOTDIR
else
  unset ZDOTDIR
fi
[[ ! -r ${ZDOTDIR-$HOME}/.zshenv ]] || source -- "${ZDOTDIR-$HOME}/.zshenv"
[[ -o interactive ]] || return

typeset -gi __p9k_force_term_shell_integration=1
typeset -gi __p9k_use_osc133_c_cmdline=1

_mygo_report_dir() {
  emulate -L zsh -o extended_glob
  # Not from a subshell, a command substitution or redirected output.
  (( ZSH_SUBSHELL == 0 )) && [[ -t 1 ]] || return 0
  local LC_ALL=C
  printf '\e]7;file://%s%s\a' "$HOST" "${PWD//(#m)[^A-Za-z0-9\/._~:-]/%${(l:2::0:)$(([##16]#MATCH))}}"
}
_mygo_mark_prompt() {
  local code=$?
  emulate -L zsh
  if (( ${+_p9k__iterm_cmd} && _p9k__iterm_cmd == 1 )) && ! zle; then
    typeset -gi _p9k__iterm_cmd=0
  fi
  if (( ! ${+_p9k__iterm_cmd} )) && ! zle; then
    # Without a code when no command ran: at the first prompt, and after
    # an empty or interrupted line.
    if (( _mygo_command_ran )); then
      printf '\e]133;D;%d\a' $code
    else
      printf '\e]133;D\a'
    fi
    _mygo_command_ran=0
  fi
  zle || _mygo_report_dir
  [[ -o promptpercent ]] || return
  local start=$'%{\e]133;A;cl=line;redraw=1\a%}' input=$'%{\e]133;B\a%}'
  local continuation=$'%{\e]133;P;k=s\a%}'
  if [[ $PS1 != *$'\e]133;'* ]]; then
    PS1=$start${PS1//$'\n'/$'\n'$continuation}$input
  fi
  [[ $PS2 == *$'\e]133;'* ]] || PS2=$continuation$PS2$input
}
typeset -gi _mygo_command_ran=0
_mygo_command_start() {
  (( ${+_p9k__iterm_cmd} )) && return
  _mygo_command_ran=1
  printf '\e]133;C;cmdline=%q\a' "$1"
}
_mygo_install_marks() {
  emulate -L zsh
  autoload -Uz add-zsh-hook
  add-zsh-hook -d precmd _mygo_install_marks
  add-zsh-hook precmd _mygo_mark_prompt
  add-zsh-hook preexec _mygo_command_start
  add-zsh-hook chpwd _mygo_report_dir
  _mygo_mark_prompt
}
typeset -ga precmd_functions
precmd_functions+=(_mygo_install_marks)
`

// bashLaunch makes o start bash with bashIntegration, which it writes to
// a temporary directory that it returns. A login shell reads it as ENV in
// POSIX mode, the one startup file a login shell can be given; but
// Apple's /bin/bash ignores ENV there, so it starts as a non-login shell
// with --rcfile, as other shells do, and the script reads the login
// shell's files.
func bashLaunch(o *pty.Options) (string, error) {
	dir, err := writeScript("integration.bash", bashIntegration)
	if err != nil {
		return "", err
	}
	script := filepath.Join(dir, "integration.bash")
	login := strings.HasPrefix(o.Args[0], "-")
	if login && !(runtime.GOOS == "darwin" && o.Path == "/bin/bash") {
		if env, ok := lookupEnv(o.Env, "ENV"); ok {
			o.Env = setenv(o.Env, "MYGO_TERMINAL_ENV="+env)
		}
		o.Env = setenv(o.Env, "ENV="+script)
		o.Args = []string{o.Args[0], "--posix"}
	} else {
		// Git Bash reads a Windows path with forward slashes.
		o.Args = []string{strings.TrimPrefix(o.Args[0], "-"), "--rcfile", filepath.ToSlash(script)}
	}
	flag := ""
	if login {
		flag = "login"
	}
	o.Env = setenv(o.Env, "MYGO_TERMINAL_BASH="+flag)
	return dir, nil
}

// bashIntegration restores what starting bash this way changed and reads
// the user's startup files as bash would have, then marks the prompt (A,
// B) in PS1, reports the directory (OSC 7) and the end of the last command
// (D) first in PROMPT_COMMAND, so as to read its status, and the start of
// one (C) in PS0, or a DEBUG trap before bash 4.4, which has none,
// chained to the user's. PS1 and PS0 are marked again whenever the user's
// PROMPT_COMMAND or files set them, and PROMPT_COMMAND's hooks are added
// again when a file sourced at the prompt, such as a startup file, assigns
// it outright. Like zsh's, it ends a command at every prompt: the terminal
// ignores an end that follows no start, as after an empty line. Git Bash
// reports its MSYS directories as Windows paths.
const bashIntegration = `__mygo_login=${MYGO_TERMINAL_BASH-}
builtin unset MYGO_TERMINAL_BASH
if builtin shopt -oq posix; then
  # Started in POSIX mode to read this file as ENV.
  builtin unset ENV
  [[ -z ${MYGO_TERMINAL_ENV+x} ]] || builtin export ENV=$MYGO_TERMINAL_ENV
  builtin unset MYGO_TERMINAL_ENV
  builtin set +o posix
  builtin shopt -u inherit_errexit 2>/dev/null
  [[ $HISTFILE != "$HOME/.sh_history" ]] || HISTFILE=$HOME/.bash_history
fi
if [[ $__mygo_login == login ]]; then
  [[ ! -r /etc/profile ]] || builtin source /etc/profile
  for __mygo_file in "$HOME/.bash_profile" "$HOME/.bash_login" "$HOME/.profile"; do
    [[ ! -r $__mygo_file ]] || { builtin source "$__mygo_file"; break; }
  done
else
  [[ ! -r $HOME/.bashrc ]] || builtin source "$HOME/.bashrc"
fi
builtin unset __mygo_login __mygo_file

__mygo_started=
__mygo_ready=
__mygo_dir=
__mygo_url=
__mygo_cygpath=
[[ $OSTYPE != msys && $OSTYPE != cygwin ]] || ! builtin type -P cygpath >/dev/null || __mygo_cygpath=1
__mygo_ps0=$'\e]133;C\a'

__mygo_report_dir() {
  local LC_ALL=C dir=$PWD url=file://$HOSTNAME c i
  if [[ -n $__mygo_cygpath ]]; then
    # A drive's path (C:/x), or a share's (//server/x).
    dir=$(cygpath -m "$PWD")
    [[ $dir == //* ]] && url=file:// || url=file:///
  fi
  for (( i = 0; i < ${#dir}; i++ )); do
    c=${dir:i:1}
    case $c in
      [-/._~:A-Za-z0-9]) url+=$c ;;
      *) builtin printf -v c '%%%02X' "'$c"; url+=$c ;;
    esac
  done
  __mygo_url=$url
}
__mygo_precmd() {
  local code=$?
  [[ -z $__mygo_started ]] || builtin printf '\e]133;D;%d\a' "$code"
  __mygo_started=1
  if [[ $PWD != "$__mygo_dir" ]]; then
    __mygo_dir=$PWD
    __mygo_report_dir
  fi
  builtin printf '\e]7;%s\a' "$__mygo_url"
  return $code
}
__mygo_prompt() {
  local code=$?
  [[ ${PS1-} == *'133;A'* ]] || PS1='\[\e]133;A\a\]'${PS1-}'\[\e]133;B\a\]'
  if [[ -n $__mygo_ps0 ]]; then
    [[ ${PS0-} == *'133;C'* ]] || PS0=$__mygo_ps0${PS0-}
  else
    __mygo_ready=1
  fi
  return $code
}
# The status it returns is the one the user's trap sees; the trap's is its
# last command's, which with extdebug skips the command when not 0. With
# functrace (set -T, extdebug) the trap runs in functions and subshells
# too: only the command line's own commands start one.
__mygo_preexec() {
  local code=$?
  if [[ -n $__mygo_ready && -z ${COMP_LINE-} ]] && (( ${#FUNCNAME[@]} == 1 && BASH_SUBSHELL == 0 )); then
    __mygo_ready=
    builtin printf '\e]133;C\a'
  fi
  return $code
}
if (( BASH_VERSINFO[0] < 4 || BASH_VERSINFO[0] == 4 && BASH_VERSINFO[1] < 4 )); then
  __mygo_ps0=
  __mygo_trap=$(builtin trap -p DEBUG)
  __mygo_trap=${__mygo_trap:-"trap -- ':' DEBUG"}
  __mygo_trap=${__mygo_trap#"trap -- '"}
  builtin eval "builtin trap -- '__mygo_preexec; $__mygo_trap"
  builtin unset __mygo_trap
fi
__mygo_hook() {
  [[ ${PROMPT_COMMAND[*]-} != *__mygo_precmd* ]] || return 0
  if (( BASH_VERSINFO[0] > 5 || BASH_VERSINFO[0] == 5 && BASH_VERSINFO[1] >= 1 )); then
    # Assigning a string to the array replaces only its first command.
    local cmd cmds=()
    for cmd in "${PROMPT_COMMAND[@]}"; do
      [[ $cmd == __mygo_prompt ]] || cmds+=("$cmd")
    done
    PROMPT_COMMAND=(__mygo_precmd "${cmds[@]}" __mygo_prompt)
  else
    PROMPT_COMMAND=__mygo_precmd$'\n'${PROMPT_COMMAND:+$PROMPT_COMMAND$'\n'}__mygo_prompt
  fi
}
__mygo_hook
# Runs as each sourced file returns; functions don't inherit it.
[[ -n $(builtin trap -p RETURN) ]] || builtin trap __mygo_hook RETURN
`

// fishEnvironment adds fishIntegration to the vendor configuration fish
// reads, through XDG_DATA_DIRS, in a temporary directory that it returns.
func fishEnvironment(env []string) ([]string, string, error) {
	dir, err := writeScript(filepath.Join("fish", "vendor_conf.d", "mygo-shell-integration.fish"), fishIntegration)
	if err != nil {
		return nil, "", err
	}
	dirs, _ := lookupEnv(env, "XDG_DATA_DIRS")
	env = setenv(env, "MYGO_TERMINAL_XDG_DATA_DIRS="+dirs)
	if dirs == "" {
		dirs = "/usr/local/share:/usr/share" // the default, which setting it replaces
	}
	return setenv(env, "XDG_DATA_DIRS="+dir+":"+dirs), dir, nil
}

// fishIntegration restores XDG_DATA_DIRS. fish 4 reports its directory and
// marks prompts and commands itself, but for the end of the prompt (B),
// which follows the user's fish_prompt, wrapped again whenever it is
// defined anew.
const fishIntegration = `if test -n "$MYGO_TERMINAL_XDG_DATA_DIRS"
    set -gx XDG_DATA_DIRS $MYGO_TERMINAL_XDG_DATA_DIRS
else
    set -e XDG_DATA_DIRS
end
set -e MYGO_TERMINAL_XDG_DATA_DIRS

if status is-interactive
    if test (string split . -- $version)[1] -lt 4
        function __mygo_report_dir --on-variable PWD
            printf '\e]7;file://%s%s\a' $hostname (string escape --style=url -- $PWD)
        end
        function __mygo_prompt_start --on-event fish_prompt
            printf '\e]133;A\a'
            __mygo_report_dir
        end
        function __mygo_preexec --on-event fish_preexec
            printf '\e]133;C;cmdline_url=%s\a' (string escape --style=url -- $argv)
        end
        function __mygo_postexec --on-event fish_postexec
            printf '\e]133;D;%d\a' $status
        end
    end
    function __mygo_wrap_prompt --on-event fish_prompt
        functions -q fish_prompt; or return
        functions fish_prompt | string match -q '*__mygo_user_prompt*'; and return
        functions -e __mygo_user_prompt
        functions -c fish_prompt __mygo_user_prompt
        function fish_prompt
            __mygo_user_prompt
            printf '\e]133;B\a'
        end
    end
end
`

// powerShellEncode encodes script for -EncodedCommand: UTF-16LE in base64.
func powerShellEncode(script string) string {
	units := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(units))
	for i, u := range units {
		b[2*i], b[2*i+1] = byte(u), byte(u>>8)
	}
	return base64.StdEncoding.EncodeToString(b)
}

// pwshIntegration wraps the prompt function, to report the directory (OSC
// 7) and the end of the last command (D), and to mark the prompt (A, B),
// with an alias, which PowerShell runs before a function of the same name:
// a prompt that a profile sourced again defines stays wrapped. It wraps
// PSReadLine's PSConsoleHostReadLine to mark a command's start (C) as it
// is accepted. A failed command's status is $LASTEXITCODE unless it added
// an error record, which a native command doesn't but a cmdlet does,
// leaving $LASTEXITCODE as it was: then 1. The user's prompt sees $? as it
// was; a profile's strict mode would make an unset $LASTEXITCODE an error. Windows PowerShell has no ` + "`e" + `.
const pwshIntegration = `$global:__mygo_running = $false
$global:__mygo_error = $null
function global:__mygo_prompt {
	$ok = $global:?
	Set-StrictMode -Off
	$code = $global:LASTEXITCODE
	$e = [char]27
	$bel = [char]7
	$marks = ''
	if ($global:__mygo_running) {
		$global:__mygo_running = $false
		$failed = $Error.Count -and -not [object]::ReferenceEquals($Error[0], $global:__mygo_error)
		$exit = if ($ok) { 0 } elseif ($code -and -not $failed) { $code } else { 1 }
		$marks += "$e]133;D;$exit$bel"
	}
	$loc = $ExecutionContext.SessionState.Path.CurrentLocation
	if ($loc.Provider.Name -eq 'FileSystem') {
		# A share's server goes in the path: the host is the shell's machine.
		$uri = [Uri]::new($loc.ProviderPath)
		$url = if ($uri.IsUnc) { 'file:////' + $uri.AbsoluteUri.Substring(7) } else { $uri.AbsoluteUri }
		$marks += "$e]7;$url$bel"
	}
	if (-not $ok) { Write-Error failure -ErrorAction Ignore }
	$user = $function:prompt.Invoke()
	"$marks$e]133;A$bel$user$e]133;B$bel"
}
Set-Alias prompt __mygo_prompt -Scope Global
if (Test-Path Function:\PSConsoleHostReadLine) {
	$global:__mygo_readline = $function:PSConsoleHostReadLine
	function global:PSConsoleHostReadLine {
		$line = [string]$global:__mygo_readline.Invoke()
		if ($line.Trim()) {
			$global:__mygo_running = $true
			$global:__mygo_error = if ($Error.Count) { $Error[0] }
			$cmdline = if ($line.Length -le 4096) { ';cmdline_url=' + [Uri]::EscapeDataString($line) } else { '' }
			[Console]::Write("$([char]27)]133;C$cmdline$([char]7)")
		}
		$line
	}
}
`

// cmdEnvironment sets PROMPT, which cmd.exe reads at its start, to report
// the directory as Windows Terminal's OSC 9;9 (a path, which OSC 7's URL
// cannot be made of) and mark the prompt (A, B). cmd runs nothing before
// a command nor reads its status at the prompt: it marks no commands.
func cmdEnvironment(env []string) []string {
	prompt, _ := lookupEnv(env, "PROMPT")
	if strings.Contains(prompt, "133;A") {
		return env
	}
	if prompt == "" {
		prompt = "$P$G"
	}
	return setenv(env, `PROMPT=$E]9;9;$P$E\$E]133;A$E\`+prompt+`$E]133;B$E\`)
}
