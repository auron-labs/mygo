package terminal

import (
	"bytes"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	// OSC payloads are untrusted input. Keep enough for a command line of
	// maxCommandLine after shell quoting or percent encoding, and no more.
	maxOSCPayload  = 16 << 10
	maxCommandLine = 4 << 10

	mirrorAID = "aid=mygo-mirror"
)

// ShellPhase is the shell activity reported by OSC 133 markers.
type ShellPhase uint8

const (
	ShellUnknown ShellPhase = iota // no marker has reported activity yet
	ShellIdle                      // at a prompt or a command has finished
	ShellRunning                   // a command started and has not finished
)

// ShellStatus is the last reported shell activity and result. A running
// command leaves the previous result available. HasExitCode is false
// until the shell reports a result, and when a command ends without a
// valid code or the terminal resets.
type ShellStatus struct {
	Phase       ShellPhase
	ExitCode    int
	HasExitCode bool
}

// commandEvent is a command start or finish marked with OSC 133.
type commandEvent struct {
	running  bool
	line     string
	exitCode int
}

// Track OSC 133 and optionally OSC 7501 across read boundaries. Other
// control strings are opaque and OSC payloads are bounded; a TUI's text must not mark a prompt
// or a command.
type promptTracker struct {
	state    byte
	body     []byte
	length   int
	atPrompt bool
	running  bool
	line     string
	// inCommand is set from a command's start (C) until the next prompt
	// (A, N) that resume took, unlike running, which D ends.
	inCommand bool
	status    ShellStatus
	programs  *programTracker
}

const (
	trackNormal byte = iota
	trackEscape
	trackOSC
	trackOSCEscape
	trackString
	trackStringEscape
)

// feed calls resume at the byte after a new prompt following a command.
// A resume that returns false leaves the command pending.
// query answers a program status query at its position in the stream.
func (p *promptTracker) feed(data []byte, resume func(int) bool, query func(int)) []commandEvent {
	var events []commandEvent
	for i := 0; i < len(data); i++ {
		if p.state == trackNormal {
			// Skip ordinary text up to the next escape, as win32InputMode does.
			n := bytes.IndexByte(data[i:], 0x1b)
			if n < 0 {
				return events
			}
			i += n
			p.state = trackEscape
			continue
		}
		b := data[i]
		if b == 0x18 || b == 0x1a { // CAN / SUB
			p.state, p.length = trackNormal, 0
			p.body = p.body[:0]
			continue
		}
		switch p.state {
		case trackEscape:
			p.escape(b)
		case trackOSC:
			switch b {
			case 7:
				p.finish(&events, i+1, resume, query)
				p.state = trackNormal
			case 0x1b:
				p.state = trackOSCEscape
			default:
				p.length++
				if p.length <= maxOSCPayload {
					p.body = append(p.body, b)
				}
			}
		case trackOSCEscape:
			if b == '\\' {
				p.finish(&events, i+1, resume, query)
				p.state = trackNormal
			} else {
				p.escape(b) // ESC aborted the previous OSC.
			}
		case trackString:
			if b == 0x1b {
				p.state = trackStringEscape
			}
		case trackStringEscape:
			if b == '\\' {
				p.state = trackNormal
			} else if b != 0x1b {
				p.state = trackString
			}
		}
	}
	return events
}

func (p *promptTracker) escape(b byte) {
	p.state = trackNormal
	switch b {
	case ']':
		p.state, p.length, p.body = trackOSC, 0, p.body[:0]
	case 'P', '_', '^', 'X': // DCS, APC, PM, SOS
		p.state = trackString
	case 'c': // RIS
		p.atPrompt = false
		p.inCommand = false
		p.status = ShellStatus{}
		if p.programs != nil {
			clear(p.programs.records)
			p.programs.dirty = true
		}
	case 0x1b:
		p.state = trackEscape
	}
}

func (p *promptTracker) finish(events *[]commandEvent, end int, resume func(int) bool, query func(int)) {
	if p.programs != nil && bytes.HasPrefix(p.body, []byte(programPrefix)) {
		// Count ESC ] and either BEL or the two bytes of ST.
		size := len(p.body) + 3
		if p.state == trackOSCEscape {
			size++
		}
		if size > maxProgramSequence {
			return
		}
		report := string(p.body[len(programPrefix):])
		if report == "?" {
			query(end)
		} else {
			p.programs.report(report)
		}
		return
	}
	overlong := p.length > maxOSCPayload
	if len(p.body) < len("133;") || !bytes.Equal(p.body[:len("133;")], []byte("133;")) {
		return
	}
	mark := p.body[len("133;"):]
	if len(mark) == 0 || len(mark) > 1 && mark[1] != ';' {
		return
	}
	// An overlong OSC is not a complete payload. C still means that a
	// command started, merely without its line; other kinds are ignored.
	if overlong && mark[0] != 'C' {
		return
	}
	rest := ""
	if len(mark) > 1 {
		rest = string(mark[1:])
	}
	switch mark[0] {
	case 'A', 'N':
		if mark[0] == 'A' && p.programs != nil {
			p.programs.expire()
		}
		p.atPrompt = true
		if p.inCommand && (resume == nil || resume(end)) {
			p.inCommand = false
		}
		p.setPromptStatus()
		return
	case 'B', 'I', 'P':
		p.atPrompt = true
		p.setPromptStatus()
		return
	case 'C', 'D':
		p.atPrompt = false
	default:
		return
	}
	if mirrorMarked(rest) {
		return
	}
	switch mark[0] {
	case 'C':
		p.inCommand = true
		p.status.Phase = ShellRunning
		line := ""
		bare := false
		if !overlong {
			var hasLineParameter bool
			line, hasLineParameter = decodeCommandLine(rest)
			bare = !hasLineParameter
		}
		if bare && p.running {
			line = p.line
		}
		p.running, p.line = true, line
		*events = append(*events, commandEvent{running: true, line: line})
	case 'D':
		p.finishStatus(rest)
		if !p.running {
			return
		}
		line := p.line
		p.running, p.line = false, ""
		*events = append(*events, commandEvent{line: line, exitCode: commandExitCode(rest)})
	}
}

func (p *promptTracker) setPromptStatus() {
	if p.status.Phase == ShellRunning {
		// This prompt ended a command whose result never arrived.
		p.status = ShellStatus{}
	}
	p.status.Phase = ShellIdle
}

// finishStatus applies a D mark whose parameters are rest.
func (p *promptTracker) finishStatus(rest string) {
	code, hasCode := strings.CutPrefix(rest, ";")
	if !hasCode && p.status.Phase != ShellRunning {
		// An empty or interrupted line: the last command's result stays.
		p.status.Phase = ShellIdle
		return
	}
	p.status = ShellStatus{Phase: ShellIdle}
	code, _, _ = strings.Cut(code, ";") // options may follow
	if n, err := strconv.Atoi(code); err == nil {
		p.status.ExitCode, p.status.HasExitCode = n, true
	}
}

// mirrorMarked reports whether a C or D mark is a Mirror's synthetic row
// mark. Once cmdline starts, its value runs to the end of the OSC, so an
// aid after it is part of the command line, not an option.
func mirrorMarked(rest string) bool {
	for strings.HasPrefix(rest, ";") {
		next := strings.IndexByte(rest[1:], ';')
		end := len(rest)
		if next >= 0 {
			end = next + 1
		}
		param := rest[1:end]
		if param == mirrorAID {
			return true
		}
		if strings.HasPrefix(param, "cmdline=") || strings.HasPrefix(param, "cmdline_url=") {
			return false
		}
		if next < 0 {
			return false
		}
		rest = rest[end:]
	}
	return false
}

// commandExitCode parses D's first parameter. A missing or malformed code
// is -1 rather than success.
func commandExitCode(rest string) int {
	if !strings.HasPrefix(rest, ";") {
		return -1
	}
	code, _, _ := strings.Cut(rest[1:], ";")
	if code == "" {
		return -1
	}
	n, err := strconv.Atoi(code)
	if err != nil {
		return -1
	}
	return n
}

// decodeCommandLine decodes the first cmdline_url or cmdline parameter of
// a C mark. Its value runs to the end of the OSC, as kitty reads it. The
// second result reports whether the mark had such a parameter, even one
// whose malformed or oversized value decodes to no line.
func decodeCommandLine(rest string) (string, bool) {
	kind, value, ok := commandLineValue(rest)
	if !ok {
		return "", false
	}
	var line string
	switch kind {
	case "cmdline_url":
		decoded, err := url.PathUnescape(value)
		if err != nil {
			return "", true
		}
		line = decoded
	case "cmdline":
		decoded, ok := firstShellWord(value)
		if !ok {
			return "", true
		}
		line = decoded
	}
	if len(line) > maxCommandLine || !utf8.ValidString(line) {
		return "", true
	}
	return line, true
}

func commandLineValue(rest string) (kind, value string, ok bool) {
	for strings.HasPrefix(rest, ";") {
		if value, ok := strings.CutPrefix(rest, ";cmdline="); ok {
			return "cmdline", value, true
		}
		if value, ok := strings.CutPrefix(rest, ";cmdline_url="); ok {
			return "cmdline_url", value, true
		}
		next := strings.IndexByte(rest[1:], ';')
		if next < 0 {
			return "", "", false
		}
		rest = rest[next+1:]
	}
	return "", "", false
}

// firstShellWord decodes the first word of shell quoting as printf %q writes
// it: backslash escapes, single and double quotes, and ANSI-C $'...' quoting,
// compatible with kitty's shlex. It reports false for broken quoting.
func firstShellWord(src string) (string, bool) {
	const (
		normal = iota
		word
		single
		double
		ansi
	)
	state := normal
	allowEmpty := false
	var out []byte
	var prev byte
	for i := 0; i < len(src); i++ {
		ch := src[i]
		switch state {
		case normal:
			switch {
			case shellSpace(ch):
			case ch == '\'':
				state = single
			case ch == '"':
				state = double
			case ch == '\\':
				i++
				if i >= len(src) {
					return "", false
				}
				out = append(out, src[i])
				state = word
			default:
				state = word
				out = append(out, ch)
				prev = ch
			}
		case word:
			switch {
			case shellSpace(ch):
				if len(out) > 0 || allowEmpty {
					return string(out), true
				}
				state = normal
				prev = 0
			case ch == '"':
				state = double
				prev = 0
			case ch == '\'':
				// prev is '$' only when the byte immediately before the quote
				// was an unquoted, unescaped dollar: then this is ANSI-C quoting.
				if prev == '$' && len(out) > 0 {
					out = out[:len(out)-1]
					state = ansi
				} else {
					state = single
				}
				prev = 0
			case ch == '\\':
				i++
				if i >= len(src) {
					return "", false
				}
				out = append(out, src[i])
				prev = 0
			default:
				out = append(out, ch)
				prev = ch
			}
		case single:
			if ch == '\'' {
				state = word
				allowEmpty = true
			} else {
				out = append(out, ch)
			}
		case double:
			switch ch {
			case '"':
				state = word
				allowEmpty = true
			case '\\':
				i++
				if i >= len(src) {
					return "", false
				}
				out = append(out, src[i])
			default:
				out = append(out, ch)
			}
		case ansi:
			switch ch {
			case '\'':
				state = word
				allowEmpty = true
			case '\\':
				var ok bool
				out, i, ok = appendANSIEscape(out, src, i)
				if !ok {
					return "", false
				}
			default:
				out = append(out, ch)
			}
		}
	}
	switch state {
	case word:
		if len(out) > 0 || allowEmpty {
			return string(out), true
		}
	case single, double, ansi:
		return "", false
	}
	return "", false
}

func shellSpace(ch byte) bool {
	return ch == ' ' || ch == '\n' || ch == '\t' || ch == '\r'
}

// appendANSIEscape decodes one ANSI-C escape whose backslash is at src[i].
// It returns the output, the index of the escape's last byte, and whether
// the escape was complete.
func appendANSIEscape(out []byte, src string, i int) ([]byte, int, bool) {
	if i+1 >= len(src) {
		return nil, i, false
	}
	i++
	ch := src[i]
	switch ch {
	case 'a':
		return append(out, '\a'), i, true
	case 'b':
		return append(out, '\b'), i, true
	case 'e', 'E':
		return append(out, 0x1b), i, true
	case 'f':
		return append(out, '\f'), i, true
	case 'n':
		return append(out, '\n'), i, true
	case 'r':
		return append(out, '\r'), i, true
	case 't':
		return append(out, '\t'), i, true
	case 'v':
		return append(out, '\v'), i, true
	case '\\', '\'', '"', '?':
		return append(out, ch), i, true
	case 'c':
		if i+1 >= len(src) {
			return nil, i, false
		}
		i++
		return append(out, src[i]&0x1f), i, true
	case 'x':
		cp, ok := hexEscape(src, &i, 2)
		if !ok {
			return nil, i, false
		}
		return appendCodePoint(out, cp), i, true
	case 'u':
		cp, ok := hexEscape(src, &i, 4)
		if !ok {
			return nil, i, false
		}
		return appendCodePoint(out, cp), i, true
	case 'U':
		cp, ok := hexEscape(src, &i, 8)
		if !ok {
			return nil, i, false
		}
		return appendCodePoint(out, cp), i, true
	case '0', '1', '2', '3', '4', '5', '6', '7':
		cp := uint64(ch - '0')
		for range 2 {
			if i+1 >= len(src) || src[i+1] < '0' || src[i+1] > '7' {
				break
			}
			i++
			cp = cp*8 + uint64(src[i]-'0')
		}
		return appendCodePoint(out, cp), i, true
	default:
		return append(out, ch), i, true
	}
}

func hexEscape(src string, i *int, max int) (uint64, bool) {
	var cp, digits uint64
	for digits < uint64(max) && *i+1 < len(src) {
		ch := src[*i+1]
		var v byte
		switch {
		case '0' <= ch && ch <= '9':
			v = ch - '0'
		case 'a' <= ch && ch <= 'f':
			v = ch - 'a' + 10
		case 'A' <= ch && ch <= 'F':
			v = ch - 'A' + 10
		default:
			return cp, digits > 0
		}
		(*i)++
		cp = cp*16 + uint64(v)
		digits++
	}
	return cp, digits > 0
}

// appendCodePoint encodes as kitty's ANSI-C decoder does. Values beyond the
// Unicode range write nothing; surrogates encode as invalid UTF-8, which the
// command-line decoder then rejects.
func appendCodePoint(out []byte, cp uint64) []byte {
	switch {
	case cp < 0x80:
		return append(out, byte(cp))
	case cp < 0x800:
		return append(out, byte(cp>>6)|0xc0, byte(cp&0x3f)|0x80)
	case cp < 0x10000:
		return append(out, byte(cp>>12)|0xe0, byte((cp>>6)&0x3f)|0x80, byte(cp&0x3f)|0x80)
	case cp < 0x110000:
		return append(out, byte(cp>>18)|0xf0, byte((cp>>12)&0x3f)|0x80, byte((cp>>6)&0x3f)|0x80, byte(cp&0x3f)|0x80)
	default:
		return out
	}
}
