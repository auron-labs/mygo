package terminal

import (
	"slices"
	"strings"
	"testing"
)

func osc133(mark string) string { return "\x1b]133;" + mark + "\a" }

func feedOSC133(p *promptTracker, parts ...string) []commandEvent {
	var events []commandEvent
	for _, part := range parts {
		events = append(events, p.feed([]byte(part), nil, nil)...)
	}
	return events
}

func TestOSC133Commands(t *testing.T) {
	for _, tc := range []struct {
		name  string
		parts []string
		want  []commandEvent
	}{
		{
			name:  "fragmented BEL",
			parts: []string{"\x1b]13", "3;C;cmdline=echo\\ h", "i\aoutput", "\x1b]133;D;", "7\a"},
			want: []commandEvent{
				{running: true, line: "echo hi"},
				{line: "echo hi", exitCode: 7},
			},
		},
		{
			name:  "ST terminator",
			parts: []string{"\x1b]133;C;cmdline_url=echo%20hi\x1b\\out\x1b]133;D;0\x1b\\"},
			want: []commandEvent{
				{running: true, line: "echo hi"},
				{line: "echo hi", exitCode: 0},
			},
		},
		{
			name:  "bare markers",
			parts: []string{osc133("C"), osc133("D")},
			want: []commandEvent{
				{running: true},
				{exitCode: -1},
			},
		},
		{
			name: "several in one read",
			parts: []string{
				osc133("C;cmdline=one") + "out" + osc133("D;0") +
					osc133("C;cmdline_url=two%20words") + osc133("D;7"),
			},
			want: []commandEvent{
				{running: true, line: "one"},
				{line: "one"},
				{running: true, line: "two words"},
				{line: "two words", exitCode: 7},
			},
		},
		{
			name:  "a later start replaces the command",
			parts: []string{osc133("C;cmdline=one") + osc133("C;cmdline=two") + osc133("D;5")},
			want: []commandEvent{
				{running: true, line: "one"},
				{running: true, line: "two"},
				{line: "two", exitCode: 5},
			},
		},
		{
			name:  "a bare repeated start keeps the command line",
			parts: []string{osc133("C;cmdline=one") + osc133("C") + osc133("D;5")},
			want: []commandEvent{
				{running: true, line: "one"},
				{running: true, line: "one"},
				{line: "one", exitCode: 5},
			},
		},
		{
			name:  "a malformed repeated start does not keep the command line",
			parts: []string{osc133("C;cmdline=one") + osc133("C;cmdline_url=%2") + osc133("D;5")},
			want: []commandEvent{
				{running: true, line: "one"},
				{running: true},
				{exitCode: 5},
			},
		},
		{
			name:  "unmatched and repeated finishes are ignored",
			parts: []string{osc133("D;3") + osc133("C") + osc133("D;0") + osc133("D;2")},
			want: []commandEvent{
				{running: true},
				{},
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p promptTracker
			if got := feedOSC133(&p, tc.parts...); !slices.Equal(got, tc.want) {
				t.Fatalf("events = %#v, want %#v", got, tc.want)
			}
		})
	}

	t.Run("byte at a time", func(t *testing.T) {
		data := osc133("C;cmdline_url=echo%20hi") + "out" + osc133("D;7")
		var p promptTracker
		var got []commandEvent
		for i := range len(data) {
			got = append(got, p.feed([]byte{data[i]}, nil, nil)...)
		}
		want := []commandEvent{
			{running: true, line: "echo hi"},
			{line: "echo hi", exitCode: 7},
		}
		if !slices.Equal(got, want) {
			t.Fatalf("events = %#v, want %#v", got, want)
		}
	})
}

func TestOSC133ExitCodes(t *testing.T) {
	for _, tc := range []struct {
		mark string
		want int
	}{
		{"D", -1},
		{"D;", -1},
		{"D;none", -1},
		{"D;7x", -1},
		{"D;999999999999999999999999", -1},
		{"D;0", 0},
		{"D;7", 7},
		{"D;-7", -7},
		{"D;+7", 7},
		{"D;7;aid=other", 7},
	} {
		var p promptTracker
		got := feedOSC133(&p, osc133("C")+osc133(tc.mark))
		if len(got) != 2 || got[1].exitCode != tc.want {
			t.Errorf("%s: events = %#v, want exit code %d", tc.mark, got, tc.want)
		}
	}
}

func TestOSC133CommandLineURL(t *testing.T) {
	for _, tc := range []struct {
		name  string
		value string
		want  string
	}{
		{"percent decoding", "echo+hi%20there%3Bx", "echo+hi there;x"},
		{"UTF-8", "%e4%b8%96%e7%95%8c", "世界"},
		{"invalid percent", "echo%2", ""},
		{"invalid UTF-8", "%ff", ""},
		{"empty", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var p promptTracker
			got := feedOSC133(&p, osc133("C;cmdline_url="+tc.value))
			if len(got) != 1 || got[0].line != tc.want {
				t.Fatalf("events = %#v, want line %q", got, tc.want)
			}
		})
	}

	t.Run("first parameter wins and runs to the end", func(t *testing.T) {
		var p promptTracker
		got := feedOSC133(&p, osc133("C;cmdline_url=;cmdline=ls"))
		if len(got) != 1 || got[0].line != ";cmdline=ls" {
			t.Fatalf("events = %#v", got)
		}
	})
}

func TestOSC133CommandLineShellQuoting(t *testing.T) {
	for _, tc := range []struct {
		quoted string
		want   string
	}{
		{`echo\ hi`, "echo hi"},
		{`'echo hi'`, "echo hi"},
		{`"echo hi"`, "echo hi"},
		{`echo\ 'hi there'`, "echo hi there"},
		{`$'line\nbreak'`, "line\nbreak"},
		{`line$'\n'break`, "line\nbreak"},
		{`$'tab\tbell\aescape\e'`, "tab\tbell\aescape\x1b"},
		{`$'hex\x41 unicode\u4e16 wide\U0001f600'`, "hexA unicode世 wide😀"},
		{`$'octal\101\0'`, "octalA\x00"},
		{`$'control\cx'`, "control\x18"},
		{`$'unknown\q'`, "unknownq"},
		{`unquoted words`, "unquoted"},
		{`""`, ""},
		{`'unterminated`, ""},
		{`"unterminated`, ""},
		{`$'unterminated`, ""},
		{`trailing\`, ""},
		{`$'trailing\'`, ""},
		{`$'trailing\x'`, ""},
		{"invalid\xffutf8", ""},
	} {
		t.Run(tc.quoted, func(t *testing.T) {
			var p promptTracker
			got := feedOSC133(&p, osc133("C;cmdline="+tc.quoted))
			if len(got) != 1 || got[0].line != tc.want {
				t.Fatalf("events = %#v, want line %q", got, tc.want)
			}
		})
	}
}

func TestOSC133Bounds(t *testing.T) {
	t.Run("overlong command still starts without a line", func(t *testing.T) {
		var p promptTracker
		long := osc133("C;cmdline_url=" + strings.Repeat("a", maxOSCPayload))
		got := feedOSC133(&p, long+osc133("D;0"))
		want := []commandEvent{{running: true}, {}}
		if !slices.Equal(got, want) {
			t.Fatalf("events = %#v, want %#v", got, want)
		}
		if len(p.body) > maxOSCPayload {
			t.Fatalf("OSC body length = %d", len(p.body))
		}
	})

	t.Run("decoded command line is bounded", func(t *testing.T) {
		var p promptTracker
		got := feedOSC133(&p, osc133("C;cmdline_url="+strings.Repeat("a", maxCommandLine+1)))
		if len(got) != 1 || got[0].line != "" {
			t.Fatalf("events = %#v, want a start without a line", got)
		}
	})

	t.Run("overlong prompt mark is ignored", func(t *testing.T) {
		var p promptTracker
		p.feed([]byte(osc133("C")), nil, nil)
		p.feed([]byte(osc133("A;"+strings.Repeat("x", maxOSCPayload))), nil, nil)
		if p.atPrompt {
			t.Fatal("overlong prompt mark was accepted")
		}
	})

	t.Run("the payload cap is exact", func(t *testing.T) {
		payload := "A;" + strings.Repeat("x", maxOSCPayload-len("133;A;"))
		var p promptTracker
		p.feed([]byte(osc133(payload)), nil, nil)
		if !p.atPrompt {
			t.Fatal("a payload at the cap was ignored")
		}
		p.atPrompt = false
		p.feed([]byte(osc133(payload+"x")), nil, nil)
		if p.atPrompt {
			t.Fatal("a payload past the cap was accepted")
		}
	})

	t.Run("a command line at the decoded cap is kept", func(t *testing.T) {
		line := strings.Repeat("a", maxCommandLine)
		var p promptTracker
		got := feedOSC133(&p, osc133("C;cmdline_url="+line))
		if len(got) != 1 || got[0].line != line {
			t.Fatalf("events = %#v, want the full line", got)
		}
	})
}

func TestOSC133OpaqueAndCancellation(t *testing.T) {
	for _, start := range []string{"\x1bP", "\x1b_", "\x1b^", "\x1bX"} {
		var p promptTracker
		got := feedOSC133(&p, start+osc133("C;cmdline=hidden")+"\x1b\\")
		if len(got) != 0 {
			t.Fatalf("%q: opaque string produced %#v", start, got)
		}
	}
	for _, cancel := range []byte{0x18, 0x1a} {
		var p promptTracker
		got := feedOSC133(&p, "\x1b]133;C;cmdline=hidden"+string(cancel)+"rest\a")
		if len(got) != 0 {
			t.Fatalf("cancel %#x produced %#v", cancel, got)
		}
	}
}

func TestOSC133MirrorAid(t *testing.T) {
	var p promptTracker
	p.atPrompt = true
	got := feedOSC133(&p, osc133("C;redraw=1;"+mirrorAID)+osc133("D;0;"+mirrorAID))
	if len(got) != 0 {
		t.Fatalf("mirror marks produced %#v", got)
	}
	if p.atPrompt {
		t.Fatal("mirror marks lost their prompt semantics")
	}
	got = feedOSC133(&p, osc133("C;cmdline=echo\\ hi")+osc133("C;"+mirrorAID)+osc133("D;0;"+mirrorAID))
	want := []commandEvent{{running: true, line: "echo hi"}}
	if !slices.Equal(got, want) {
		t.Fatalf("mirror marks during a command produced %#v, want %#v", got, want)
	}
}
