// Package flow runs a user's journey through a real app, written once as a Go
// test, and keeps a screenshot of each step for a person to review:
//
//	func TestSignInFlow(t *testing.T) {
//		f := flow.Start(t, flow.Options{})
//		f.Tap("Email")
//		f.Type("Email", "ada@example.com")
//		f.Tap("Sign in")
//		f.WaitText("Welcome, Ada")
//		f.Screenshot("signed in")
//	}
//
// The test builds the app with the "flow" tag, whose file calls Install and
// links plugins/automation, runs it headless as a phone (package devices),
// and drives it as a finger would. Each device gets a contact sheet,
// flow-results/<device>/index.html, beside the screenshots.
//
// The same test drives an app already running on a simulator or a device, with
// MYGO_FLOW_ATTACH naming its automation socket: a Unix socket's path, or
// tcp:<host>:<port>. It drives the app in the state it is in, so launch it
// anew for each run, and pass -count=1 to go test, which cannot see the app.
// A screenshot through the socket holds the Go view alone;
// MYGO_FLOW_SCREEN=adb[:serial] or simctl[:udid] takes the system's, with its
// bars and keyboard.
//
// The other variables are MYGO_FLOW_DEVICE, the device to stand in for, or to
// file an attached run under; MYGO_FLOW_STATES, the states covering the
// screen, separated by commas; and MYGO_FLOW_OUTPUT, the directory of the
// results.
package flow

import (
	"bufio"
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/auron-labs/mygo/devices"
	"github.com/auron-labs/mygo/internal/wait"
)

const (
	deviceEnv = "MYGO_FLOW_DEVICE"
	statesEnv = "MYGO_FLOW_STATES"
	attachEnv = "MYGO_FLOW_ATTACH"
	screenEnv = "MYGO_FLOW_SCREEN"
	outputEnv = "MYGO_FLOW_OUTPUT"
)

// defaultDevice is what a flow runs on unless told otherwise.
const defaultDevice = "iPhone 17"

// idleTimeout bounds how long a step waits for the window to stop drawing:
// one that animates for ever, as a spinner, never does, and the step goes on.
const idleTimeout = 2 * time.Second

// Options say how a flow runs its app. The zero value runs the app in the
// test's directory as an iPhone 17.
type Options struct {
	// Device names a profile of package devices; MYGO_FLOW_DEVICE goes
	// before it.
	Device string
	// States cover the device's screen, as a bar of tabs; MYGO_FLOW_STATES
	// goes before them. The keyboard comes and goes with text input.
	States []devices.State
	// Dir is the app's main package, "." by default.
	Dir string
	// Args and Env are the app's arguments and more variables of its
	// environment. Its home and configuration directories are temporary.
	Args []string
	Env  []string
	// Output is the directory of the results, "flow-results" by default;
	// MYGO_FLOW_OUTPUT goes before it.
	Output string
}

// Flow is a journey through a running app. Its steps fail the test when the
// app does not get there.
type Flow struct {
	t    testing.TB
	conn net.Conn
	r    *bufio.Reader
	id   int
	// screen is the emulated phone's, nil when attached.
	screen, keyboard *devices.Screen
	// shooter takes the system's screenshot, nil for the socket's.
	shooter func() ([]byte, error)
	sheet   *sheet
}

// Start runs the app, or reaches the one MYGO_FLOW_ATTACH names, and returns
// the flow through it. The app stops as the test ends.
func Start(t testing.TB, o Options) *Flow {
	t.Helper()
	f := &Flow{t: t}
	states, filed := o.States, ""
	if v := os.Getenv(statesEnv); v != "" {
		// A run over other states than the flow's has a sheet of its own.
		states, filed = parseStates(v), " "+v
	}
	address := os.Getenv(attachEnv)
	device := os.Getenv(deviceEnv)
	if address == "" {
		device = cmp.Or(device, o.Device, defaultDevice)
		profile, screen, err := lookup(device, states)
		if err != nil {
			t.Fatal(err)
		}
		device, f.screen = profile.Name, &screen
		if up, err := profile.Screen(append(slices.Clone(states), devices.Keyboard)...); err == nil {
			f.keyboard = &up
		}
	} else {
		device = cmp.Or(device, "attached")
	}
	shooter, err := shooterFor(os.Getenv(screenEnv))
	if err != nil {
		t.Fatal(err)
	}
	f.shooter = shooter
	f.sheet, err = newSheet(cmp.Or(os.Getenv(outputEnv), o.Output, "flow-results"), device+filed, t.Name())
	if err != nil {
		t.Fatal(err)
	}
	var app *process
	if address == "" {
		app = run(t, o, device, states)
		address = app.socket
	}
	f.connect(address, app)
	t.Cleanup(func() {
		if t.Failed() {
			if err := f.shoot("failure"); err != nil {
				t.Log("flow: no screenshot of the failure:", err)
			}
			if app != nil {
				t.Logf("flow: the app's output:\n%s", app.output.String())
			}
		}
		if err := f.sheet.write(!t.Failed()); err != nil {
			t.Error(err)
		} else {
			t.Log("flow: screenshots in", f.sheet.index())
		}
		f.conn.Close()
	})
	return f
}

// Node is an element of the app's window, as assistive technology reads it.
type Node struct {
	ID, Role, Label, Value, Placeholder string
	// States are those of the automation protocol, as "checked" and
	// "disabled", and Actions what can be done to it, as "press".
	States, Actions []string
	// Selection is set for text fields.
	Selection *[2]int
	Bounds    struct{ X, Y, Width, Height float64 }
}

// Has reports whether the element is in the state.
func (n Node) Has(state string) bool { return slices.Contains(n.States, state) }

type tree struct {
	Focus string
	Nodes []Node
}

// find returns the element labeled label: one that can be pressed and is in
// view before others.
func (tr tree) find(label string) (Node, bool) {
	var best Node
	score := -1
	for _, n := range tr.Nodes {
		if n.Label != label && n.Placeholder != label {
			continue
		}
		s := 0
		if !n.Has("disabled") {
			s += 4
		}
		if slices.Contains(n.Actions, "press") || n.Selection != nil {
			s += 2
		}
		if !n.Has("offscreen") {
			s++
		}
		if s > score {
			best, score = n, s
		}
	}
	return best, score >= 0
}

func (tr tree) has(text string) bool {
	return slices.ContainsFunc(tr.Nodes, func(n Node) bool {
		return strings.Contains(n.Label, text) || strings.Contains(n.Value, text)
	})
}

// labels are what the window says, for a failure to show what was there.
func (tr tree) labels() string {
	var out []string
	for _, n := range tr.Nodes {
		if n.Label != "" {
			out = append(out, fmt.Sprintf("%q", n.Label))
		}
	}
	return strings.Join(out, ", ")
}

// Find returns the element labeled label, once the window settled.
func (f *Flow) Find(label string) (Node, bool) {
	f.t.Helper()
	return f.tree().find(label)
}

// Wait waits until cond returns true, checking it each time the window
// settles. what says what is waited for.
func (f *Flow) Wait(what string, cond func() bool) {
	f.t.Helper()
	wait.Until(f.t, what, func() bool {
		f.idle()
		return cond()
	})
}

// WaitText waits until an element says text, in its label or its value.
func (f *Flow) WaitText(text string) {
	f.t.Helper()
	var last tree
	if !wait.Poll(func() bool {
		last = f.tree()
		return last.has(text)
	}) {
		f.t.Fatalf("flow: the text %q never showed; on screen: %s", text, last.labels())
	}
}

// waitNode waits for the element labeled label to be there and enabled.
func (f *Flow) waitNode(label string) Node {
	f.t.Helper()
	var last tree
	var node Node
	var found bool
	if !wait.Poll(func() bool {
		last = f.tree()
		node, found = last.find(label)
		return found && !node.Has("disabled")
	}) {
		if found {
			f.t.Fatalf("flow: %q stayed disabled", label)
		}
		f.t.Fatalf("flow: nothing labeled %q showed; on screen: %s", label, last.labels())
	}
	return node
}

// Tap taps the element labeled label with a finger, scrolling to it first
// where it is out of view. Headless, it fails where the element stays under
// the system's bars, cutout or keyboard, where no finger reaches it.
func (f *Flow) Tap(label string) {
	f.t.Helper()
	n := f.waitNode(label)
	if (n.Has("offscreen") || f.covered(n) != "") && slices.Contains(n.Actions, "scrollIntoView") {
		f.must("act", map[string]any{"id": n.ID, "action": "scrollIntoView"}, nil)
		n = f.waitNode(label)
	}
	if why := f.covered(n); why != "" {
		f.t.Fatalf("flow: cannot tap %q: it is %s", label, why)
	}
	x, y := n.center()
	f.input(
		map[string]any{"type": "pointerDown", "x": x, "y": y, "touch": true},
		map[string]any{"type": "pointerUp", "x": x, "y": y, "touch": true},
	)
}

func (n Node) center() (x, y float64) {
	return n.Bounds.X + n.Bounds.Width/2, n.Bounds.Y + n.Bounds.Height/2
}

// shown is the emulated phone's screen as it is now, with the keyboard up
// while a text field has the focus; nil when attached.
func (f *Flow) shown() *devices.Screen {
	f.t.Helper()
	if f.keyboard != nil {
		tr := f.tree()
		if slices.ContainsFunc(tr.Nodes, func(n Node) bool { return n.ID == tr.Focus && n.Selection != nil }) {
			return f.keyboard
		}
	}
	return f.screen
}

// covered says what keeps a finger from the middle of n, or "".
func (f *Flow) covered(n Node) string {
	f.t.Helper()
	s := f.shown()
	if s == nil {
		return ""
	}
	cx, cy := n.center()
	x, y := float32(cx), float32(cy)
	switch {
	case x < 0 || y < 0 || x > s.Width || y > s.Height:
		return "off the screen"
	case y < s.Insets.Top:
		return "under the system's bar or cutout at the top"
	case y > s.Height-s.Insets.Bottom:
		if s == f.keyboard {
			return "under the keyboard"
		}
		return "under the system's bar or gesture area at the bottom"
	case x < s.Insets.Left || x > s.Width-s.Insets.Right:
		return "under the cutout or a bar at a side"
	}
	return ""
}

// Type taps the text field labeled label and types text in place of what it
// holds.
func (f *Flow) Type(label, text string) {
	f.t.Helper()
	f.Tap(label)
	f.input(map[string]any{"type": "key", "key": "CmdOrCtrl+A"}, map[string]any{"type": "text", "text": text})
}

// Press presses a key of the keyboard, written as a menu's accelerator, as
// "Enter" or "Escape".
func (f *Flow) Press(key string) {
	f.t.Helper()
	f.input(map[string]any{"type": "key", "key": key})
}

// Screenshot keeps what the screen shows as the step named name.
func (f *Flow) Screenshot(name string) {
	f.t.Helper()
	if err := f.shoot(name); err != nil {
		f.t.Fatalf("flow: screenshot %q: %v", name, err)
	}
}

func (f *Flow) shoot(name string) error {
	if _, err := f.call("idle", map[string]any{"timeout": idleTimeout.Milliseconds()}); err != nil && !isTimeout(err) {
		return err
	}
	if f.shooter != nil {
		// The host animates what the app cannot tell of, as a page coming
		// in: take the screen until it holds still.
		png, err := f.shooter()
		for range 4 {
			if err != nil {
				return err
			}
			next, nerr := f.shooter()
			if nerr == nil && bytes.Equal(png, next) {
				break
			}
			png, err = next, nerr
		}
		if err != nil {
			return err
		}
		return f.sheet.add(name, png)
	}
	res, err := f.call("capture", nil)
	if err != nil {
		return err
	}
	var shot struct{ PNG []byte }
	if err := json.Unmarshal(res, &shot); err != nil {
		return err
	}
	return f.sheet.add(name, shot.PNG)
}

func (f *Flow) input(events ...map[string]any) {
	f.t.Helper()
	f.idle()
	f.must("input", map[string]any{"events": events}, nil)
}

func (f *Flow) tree() tree {
	f.t.Helper()
	f.idle()
	var tr tree
	f.must("tree", nil, &tr)
	return tr
}

func (f *Flow) idle() {
	f.t.Helper()
	if _, err := f.call("idle", map[string]any{"timeout": idleTimeout.Milliseconds()}); err != nil && !isTimeout(err) {
		f.t.Fatal("flow:", err)
	}
}

// protocolError is a request the app refused.
type protocolError struct{ Code, Message string }

func (e *protocolError) Error() string { return e.Code + ": " + e.Message }

func isTimeout(err error) bool {
	e, ok := errors.AsType[*protocolError](err)
	return ok && e.Code == "timeout"
}

// call makes a request of plugins/automation's protocol.
func (f *Flow) call(method string, params any) (json.RawMessage, error) {
	f.id++
	line, err := json.Marshal(map[string]any{"id": f.id, "method": method, "params": params})
	if err != nil {
		return nil, err
	}
	// A hung app fails the flow rather than stalling it.
	f.conn.SetDeadline(time.Now().Add(wait.Guard))
	if _, err := f.conn.Write(append(line, '\n')); err != nil {
		return nil, fmt.Errorf("%s: %w", method, err)
	}
	answer, err := f.r.ReadBytes('\n')
	if err != nil {
		return nil, fmt.Errorf("%s: %w", method, err)
	}
	var res struct {
		Result json.RawMessage
		Error  *protocolError
	}
	if err := json.Unmarshal(answer, &res); err != nil {
		return nil, fmt.Errorf("%s: %w", method, err)
	}
	if res.Error != nil {
		return nil, fmt.Errorf("%s: %w", method, res.Error)
	}
	return res.Result, nil
}

func (f *Flow) must(method string, params, v any) {
	f.t.Helper()
	res, err := f.call(method, params)
	if err == nil && v != nil {
		err = json.Unmarshal(res, v)
	}
	if err != nil {
		f.t.Fatal("flow:", err)
	}
}

// windowShown reports whether the app shows a window: one that stays
// hidden has nothing on the screen for a finger.
func (f *Flow) windowShown() (bool, error) {
	res, err := f.call("windows", nil)
	if err != nil {
		return false, err
	}
	var v struct{ Windows []struct{ Visible bool } }
	err = json.Unmarshal(res, &v)
	return slices.ContainsFunc(v.Windows, func(w struct{ Visible bool }) bool { return w.Visible }), err
}

// connect dials the app at address and waits for its window.
func (f *Flow) connect(address string, app *process) {
	f.t.Helper()
	network := "unix"
	if rest, ok := strings.CutPrefix(address, "tcp:"); ok {
		network, address = "tcp", rest
	}
	var last error
	exited := false
	ok := wait.Poll(func() bool {
		if app != nil {
			select {
			case <-app.exited:
				exited = true
				return true
			default:
			}
		}
		if f.conn == nil {
			c, err := net.Dial(network, address)
			if err != nil {
				last = err
				return false
			}
			f.conn, f.r = c, bufio.NewReader(c)
		}
		shown, err := f.windowShown()
		if err != nil {
			// A port forwarded to an app not listening yet closes at once.
			if _, refused := errors.AsType[*protocolError](err); !refused {
				f.conn.Close()
				f.conn = nil
			}
			last = err
			return false
		}
		if !shown {
			last = errors.New("the app shows no window")
		}
		return shown
	})
	if exited {
		f.t.Fatalf("flow: the app ended before the flow reached it; is its main package built with a file that imports plugins/automation and calls flow.Install?\n%s", app.output.String())
	}
	if !ok {
		out := ""
		if app != nil {
			out = "\n" + app.output.String()
		}
		f.t.Fatalf("flow: no window to drive at %s: %v%s", address, last, out)
	}
}

// process is the app a flow runs.
type process struct {
	socket string
	exited chan struct{}
	output lockedBuffer
}

type lockedBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (b *lockedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.Write(p)
}

func (b *lockedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.b.String()
}

// run builds the app with the "flow" tag and runs it as device.
func run(t testing.TB, o Options, device string, states []devices.State) *process {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "app")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	build := exec.Command("go", "build", "-tags", "flow", "-o", bin, ".")
	build.Dir = cmp.Or(o.Dir, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("flow: building the app: %v\n%s", err, out)
	}
	// A socket's path is short on macOS and Windows, a test's directory not.
	dir, err := os.MkdirTemp("", "flow")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	p := &process{socket: filepath.Join(dir, "app.sock"), exited: make(chan struct{})}
	cmd := exec.Command(bin, o.Args...)
	cmd.Dir = build.Dir
	// Nothing of the user's own app: its data, logs and settings. Nor what
	// instances of an app share, as the single instance lock, which is in
	// the runtime or temporary folder: flows running side by side would
	// find each other's app there and end.
	home, runtimeDir, temp := filepath.Join(dir, "home"), filepath.Join(dir, "run"), filepath.Join(dir, "tmp")
	for _, d := range []string{runtimeDir, temp} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cmd.Env = append(os.Environ(),
		"HOME="+home, "USERPROFILE="+home, "APPDATA="+home, "LOCALAPPDATA="+home,
		"XDG_CONFIG_HOME="+filepath.Join(home, "config"), "XDG_DATA_HOME="+filepath.Join(home, "data"),
		"XDG_CACHE_HOME="+filepath.Join(home, "cache"), "XDG_STATE_HOME="+filepath.Join(home, "state"),
		"XDG_RUNTIME_DIR="+runtimeDir, "TMPDIR="+temp, "TMP="+temp, "TEMP="+temp)
	cmd.Env = append(cmd.Env, o.Env...)
	var names []string
	for _, s := range states {
		names = append(names, string(s))
	}
	cmd.Env = append(cmd.Env, deviceEnv+"="+device, statesEnv+"="+strings.Join(names, ","), "MYGO_AUTOMATION="+p.socket)
	cmd.Stdout, cmd.Stderr = &p.output, &p.output
	if err := cmd.Start(); err != nil {
		t.Fatalf("flow: starting the app: %v", err)
	}
	go func() {
		cmd.Wait()
		close(p.exited)
	}()
	t.Cleanup(func() {
		cmd.Process.Kill()
		<-p.exited
	})
	return p
}

// shooterFor returns what takes the screen of MYGO_FLOW_SCREEN's device.
func shooterFor(spec string) (func() ([]byte, error), error) {
	kind, id, _ := strings.Cut(spec, ":")
	var args []string
	switch kind {
	case "":
		return nil, nil
	case "adb":
		args = []string{"adb"}
		if id != "" {
			args = append(args, "-s", id)
		}
		args = append(args, "exec-out", "screencap", "-p")
	case "simctl":
		args = []string{"xcrun", "simctl", "io", cmp.Or(id, "booted"), "screenshot", "--type=png", "-"}
	default:
		return nil, fmt.Errorf("flow: %s is adb[:serial] or simctl[:udid], not %q", screenEnv, spec)
	}
	return func() ([]byte, error) {
		out, err := exec.Command(args[0], args[1:]...).Output()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", strings.Join(args, " "), err)
		}
		return out, nil
	}, nil
}

// lookup returns the profile named name and its screen with states.
func lookup(name string, states []devices.State) (devices.Profile, devices.Screen, error) {
	p, err := devices.Find(name)
	if err != nil {
		return devices.Profile{}, devices.Screen{}, err
	}
	s, err := p.Screen(states...)
	return p, s, err
}

func parseStates(s string) []devices.State {
	var out []devices.State
	for v := range strings.SplitSeq(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, devices.State(v))
		}
	}
	return out
}
