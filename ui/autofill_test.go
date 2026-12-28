package ui

import (
	"bytes"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/internal/scene"
	"github.com/auron-labs/mygo/internal/surface"
	sty "github.com/auron-labs/mygo/style"
)

// autofillsurface is a surface that records the autofill snapshots, input
// method states and the order in which the content told it each.
type autofillsurface struct {
	testSurface
	native bool
	mu     sync.Mutex
	placed [][]platform.AutofillField
	inputs []platform.TextInputState
	order  []string
}

func (s *autofillsurface) Size() (float64, float64, float64) { return 320, 320, 1 }

func (s *autofillsurface) SetTextInput(t platform.TextInputState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inputs = append(s.inputs, t)
	s.order = append(s.order, "input")
}

func (s *autofillsurface) PlaceAutofill(fields []platform.AutofillField) {
	cp := slices.Clone(fields)
	for i := range cp {
		cp[i].Covers = slices.Clone(cp[i].Covers)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.placed = append(s.placed, cp)
	s.order = append(s.order, "autofill")
}

func (s *autofillsurface) NativeAutofill() bool { return s.native }

func (s *autofillsurface) lastFields() []platform.AutofillField {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.placed) == 0 {
		return nil
	}
	return s.placed[len(s.placed)-1]
}

func (s *autofillsurface) lastInput() (platform.TextInputState, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.inputs) == 0 {
		return platform.TextInputState{}, false
	}
	return s.inputs[len(s.inputs)-1], true
}

func (s *autofillsurface) ops() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.order)
}

// autofillhost is a window host on an autofillsurface.
type autofillhost struct {
	*windowHost
	s *autofillsurface
}

func newAutofillHost(t *testing.T, native bool, view func()) *autofillhost {
	t.Helper()
	t.Setenv("MYGO_GPU", "0")
	s := &autofillsurface{native: native}
	h := &windowHost{conn: &surface.Conn{Surface: s, Post: func(f func()) { f() }}, shown: true}
	h.e = newEngine(h)
	h.view = view
	h.conn.Event = h.event
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
	t.Cleanup(h.detach)
	return &autofillhost{windowHost: h, s: s}
}

func (h *autofillhost) frame() {
	h.event(platform.SurfaceEvent{Kind: platform.SurfaceFrame})
}

func (h *autofillhost) focus(id nodeID, keyboard bool) {
	h.e.handle(func() { h.e.setFocus(id, keyboard) })
	h.frame()
}

func fieldsOf(t *testing.T, h *autofillhost, id nodeID) platform.AutofillField {
	t.Helper()
	for _, f := range h.s.lastFields() {
		if f.Node == uint64(id) {
			return f
		}
	}
	t.Fatalf("no autofill field for node %d in %+v", id, h.s.lastFields())
	return platform.AutofillField{}
}

func TestAutofillReportsMarkedFields(t *testing.T) {
	userSig, passSig := NewSignal("ann"), NewSignal("")
	show := NewSignal(true)
	unmarkedSig, codeSig, nameSig := NewSignal(""), NewSignal(""), NewSignal("")
	var user, pass, plain, code, name Element
	h := newAutofillHost(t, false, func() {
		Column().Children(func() {
			TextInput(userSig).Placeholder("Username").Autofill(AutofillUsername).Label("User").Ref(&user)
			TextInput(passSig).Placeholder("Password").Password(show).
				Autofill(AutofillPassword).ReturnKey(ReturnSend).Label("Pass").Ref(&pass)
			TextInput(unmarkedSig).Label("Plain").Ref(&plain)
			OneTimeCodeInput(codeSig).Label("Code").Ref(&code)
			TextInput(nameSig).Autofill(AutofillName).Label("Name").Ref(&name)
		})
	})
	fields := h.s.lastFields()
	if len(fields) != 2 {
		t.Fatalf("reported %d fields, want 2: %+v", len(fields), fields)
	}
	if fields[0].ID == 1 || fields[1].ID == 1 || fields[0].ID == fields[1].ID || fields[0].ID < 2 {
		t.Errorf("IDs = %d, %d; want distinct starting at 2", fields[0].ID, fields[1].ID)
	}
	uf, pf := fieldsOf(t, h, user.node()), fieldsOf(t, h, pass.node())
	if uf.Label != "User" || uf.Placeholder != "Username" || uf.Value != "ann" || uf.Traits.Autofill != platform.AutofillUsername ||
		uf.Traits.Secure || uf.Focused || uf.Client == nil {
		t.Errorf("user field = %+v", uf)
	}
	if pf.Label != "Pass" || pf.Placeholder != "Password" || pf.Traits.Autofill != platform.AutofillPassword ||
		!pf.Traits.Secure || pf.Traits.ReturnKey != platform.ReturnSend || pf.Client == nil {
		t.Errorf("password field = %+v", pf)
	}
	// The unmarked, one-time code and other-kind fields are not in the snapshot.
	for _, f := range fields {
		if f.Node == uint64(plain.node()) || f.Node == uint64(code.node()) || f.Node == uint64(name.node()) {
			t.Errorf("reported %+v", f)
		}
	}
	idU, idP := uf.ID, pf.ID

	// IDs stay as the focus and values change.
	userSig.Set("bob")
	h.focus(user.node(), true)
	if got := fieldsOf(t, h, user.node()); got.ID != idU || got.Value != "bob" || !got.Focused {
		t.Errorf("after edit and focus: %+v", got)
	}
	if got := fieldsOf(t, h, pass.node()); got.ID != idP || got.Focused {
		t.Errorf("password after user focused: %+v", got)
	}
	// The reveal toggle changes the secure trait.
	passSig.Set("secret")
	h.frame()
	show.Set(false)
	h.frame()
	if got := fieldsOf(t, h, pass.node()); got.Traits.Secure || got.Value != "secret" {
		t.Errorf("revealed password field = %+v", got)
	}
	show.Set(true)
	h.frame()
	if got := fieldsOf(t, h, pass.node()); !got.Traits.Secure || got.Value != "secret" {
		t.Errorf("hidden password field = %+v", got)
	}
}

func TestAutofillFillsAndLimits(t *testing.T) {
	userSig, passSig, limitSig, disabledSig, readOnlySig := NewSignal(""), NewSignal(""), NewSignal(""), NewSignal("keep"), NewSignal("fixed")
	changes := 0
	var user, pass, limit, disabled, readOnly Element
	h := newAutofillHost(t, false, func() {
		Column().Children(func() {
			TextInput(userSig).Autofill(AutofillUsername).OnChange(func() { changes++ }).Label("User").Ref(&user)
			TextInput(passSig).Autofill(AutofillPassword).Label("Pass").Ref(&pass)
			TextInput(limitSig).Autofill(AutofillEmail).MaxLength(3).Label("Limit").Ref(&limit)
			TextInput(disabledSig).Autofill(AutofillUsername).Label("Off").Disabled(true).Ref(&disabled)
			TextInput(readOnlySig).Autofill(AutofillPassword).ReadOnly(true).Label("Read").Ref(&readOnly)
		})
	})
	if got := fieldsOf(t, h, user.node()); got.Disabled || got.Value != "" {
		t.Errorf("user = %+v", got)
	}
	if got := fieldsOf(t, h, disabled.node()); !got.Disabled || got.Value != "keep" {
		t.Errorf("disabled = %+v", got)
	}
	for _, f := range h.s.lastFields() {
		if f.Node == uint64(readOnly.node()) {
			t.Errorf("read-only field was reported: %+v", f)
		}
	}

	// Filling an unfocused input edits it as a user's edit would.
	userField := fieldsOf(t, h, user.node())
	if out := userField.Client.SetText("carol", 7); out != "carol" {
		t.Errorf("fill returned %q", out)
	}
	if userSig.Peek() != "carol" || changes != 1 {
		t.Errorf("signal %q, changes %d", userSig.Peek(), changes)
	}
	h.frame()
	if got := fieldsOf(t, h, user.node()); got.Value != "carol" || got.Seq != 7 || got.Focused {
		t.Errorf("filled snapshot = %+v", got)
	}
	// A stale sequence number does not go back.
	if out := userField.Client.SetText("dave", 3); out != "dave" {
		t.Errorf("second fill returned %q", out)
	}
	h.frame()
	if got := fieldsOf(t, h, user.node()); got.Value != "dave" || got.Seq != 7 {
		t.Errorf("stale seq snapshot = %+v", got)
	}

	// MaxLength cuts the fill, as it cuts an edit.
	limitField := fieldsOf(t, h, limit.node())
	if out := limitField.Client.SetText("abcdef", 1); out != "abc" || limitSig.Peek() != "abc" {
		t.Errorf("limited fill returned %q, signal %q", out, limitSig.Peek())
	}
	// At the limit, typing in the middle is refused as it is in ui,
	// rather than cutting the end of the text.
	if out := limitField.Client.SetText("abXc", 2); out != "abc" || limitSig.Peek() != "abc" {
		t.Errorf("mid-text insert at the limit returned %q, signal %q", out, limitSig.Peek())
	}
	// Disabled and read-only inputs refuse fills.
	offField := fieldsOf(t, h, disabled.node())
	if out := offField.Client.SetText("changed", 2); out != "keep" || disabledSig.Peek() != "keep" {
		t.Errorf("disabled fill returned %q, signal %q", out, disabledSig.Peek())
	}
	for _, f := range h.s.lastFields() {
		if f.Node == uint64(readOnly.node()) {
			t.Errorf("read-only field reported: %+v", f)
		}
	}
}

func TestAutofillUnregisterAndCleanup(t *testing.T) {
	sig := NewSignal("")
	show := NewSignal(true)
	var input *TextInputElement
	h := newAutofillHost(t, false, func() {
		Show(show, func() {
			input = TextInput(sig).Autofill(AutofillUsername)
			input.Label("Field")
		})
	})
	f := fieldsOf(t, h, input.node())
	id := f.ID
	// Marking with another marked kind keeps the ID and changes the traits.
	h.e.handle(func() { input.Autofill(AutofillEmail) })
	h.frame()
	if got := fieldsOf(t, h, input.node()); got.ID != id || got.Traits.Autofill != platform.AutofillEmail {
		t.Errorf("re-marked email: %+v", got)
	}
	// Marking with no kind unregisters it.
	h.e.handle(func() { input.Autofill(AutofillNone) })
	h.frame()
	if fields := h.s.lastFields(); len(fields) != 0 {
		t.Errorf("after AutofillNone: %+v", fields)
	}
	// Marking again registers a new ID.
	h.e.handle(func() { input.Autofill(AutofillUsername) })
	h.frame()
	got := fieldsOf(t, h, input.node())
	if got.ID == id {
		t.Errorf("re-registered with old ID %d", got.ID)
	}
	// When the element goes, so does its field.
	h.e.handle(func() { show.Set(false) })
	h.frame()
	if fields := h.s.lastFields(); len(fields) != 0 {
		t.Errorf("after element removal: %+v", fields)
	}
}

func TestAutofillScrollClipAndCovers(t *testing.T) {
	aSig, bSig := NewSignal("a"), NewSignal("b")
	var a, b Element
	h := newAutofillHost(t, false, func() {
		Column().Children(func() {
			ScrollView().Style(sty.Width(320), sty.Height(40), sty.Overflow(sty.Scroll)).Children(func() {
				Column().Children(func() {
					TextInput(aSig).Autofill(AutofillUsername).Label("A").Style(sty.Height(40)).Ref(&a)
					TextInput(bSig).Autofill(AutofillPassword).Label("B").Style(sty.Height(40)).Ref(&b)
				})
			})
		})
	})
	fields := h.s.lastFields()
	if len(fields) != 2 {
		t.Fatalf("fields = %+v", fields)
	}
	af := fieldsOf(t, h, a.node())
	if af.Clip.W <= 0 || af.Frame.H <= 0 {
		t.Errorf("first clip %+v frame %+v", af.Clip, af.Frame)
	}
	// An unfocused input scrolled out of view stays in the snapshot with an
	// empty clip, so the host can tell it from an input that left the screen.
	bf := fieldsOf(t, h, b.node())
	if bf.Clip != (platform.RectF{}) || bf.Focused {
		t.Errorf("offscreen unfocused field = %+v", bf)
	}
	// A focused input scrolled out of view stays in the snapshot with an
	// empty clip, so the host does not drop its first responder.
	h.e.handle(func() { h.e.setFocus(b.node(), false) })
	h.frame()
	bf = fieldsOf(t, h, b.node())
	if bf.Clip != (platform.RectF{}) || !bf.Focused {
		t.Errorf("offscreen focused field = %+v", bf)
	}

	// A dialog over a field keeps it in the snapshot with its real clip
	// and covers: covers only take the pointer, they do not hide it.
	cover := NewSignal(true)
	passSig := NewSignal("")
	var pass Element
	h2 := newAutofillHost(t, false, func() {
		ZStack().Style(sty.Width(320), sty.Height(320)).Children(func() {
			TextInput(passSig).Autofill(AutofillPassword).Label("Pass").
				Style(sty.Position(sty.Absolute), sty.Left(10), sty.Top(10), sty.Width(300), sty.Height(40)).Ref(&pass)
			Box().Style(sty.Position(sty.Absolute), sty.Left(0), sty.Top(0), sty.Width(320), sty.Height(320), sty.Background(sty.RGBA(0, 0, 0, 0.5))).
				OnClick(func() {}).Hidden(func() bool { return !cover.Get() })
		})
	})
	cover.Set(false)
	h2.frame()
	uncovered := fieldsOf(t, h2, pass.node())
	if len(uncovered.Covers) != 0 {
		t.Errorf("uncovered field covers = %+v", uncovered.Covers)
	}
	cover.Set(true)
	h2.frame()
	pf := fieldsOf(t, h2, pass.node())
	if pf.Clip == (platform.RectF{}) || len(pf.Covers) == 0 {
		t.Errorf("covered field lost its clip or covers: %+v", pf)
	}
	h2.e.handle(func() { h2.e.setFocus(pass.node(), false) })
	h2.frame()
	pf = fieldsOf(t, h2, pass.node())
	if !pf.Focused || pf.Clip == (platform.RectF{}) || len(pf.Covers) == 0 {
		t.Errorf("covered focused field = %+v", pf)
	}
}

func TestAutofillZoom(t *testing.T) {
	sig := NewSignal("")
	var input Element
	h := newAutofillHost(t, false, func() {
		Column().Style(sty.Padding(10)).Children(func() {
			TextInput(sig).Autofill(AutofillUsername).Label("Field").Style(sty.Width(200), sty.Height(40)).Ref(&input)
		})
	})
	before := fieldsOf(t, h, input.node())
	h.e.handle(func() { h.e.ctx.SetZoom(2) })
	h.frame()
	after := fieldsOf(t, h, input.node())
	if after.Frame.X != before.Frame.X*2 || after.Frame.Y != before.Frame.Y*2 ||
		after.Frame.W != before.Frame.W*2 || after.Frame.H != before.Frame.H*2 ||
		after.FontSize != before.FontSize*2 {
		t.Errorf("zoomed field = %+v, before %+v", after, before)
	}
}

func TestAutofillNativeHole(t *testing.T) {
	sig := NewSignal("hello")
	var input *TextInputElement
	h := newAutofillHost(t, true, func() {
		Column().Children(func() {
			input = TextInput(sig).Placeholder("Username").Autofill(AutofillUsername)
			input.Label("User")
		})
	})
	if input == nil {
		t.Fatal("no input")
	}
	holes := 0
	for _, op := range h.last.Ops {
		if op.Kind == scene.OpHole {
			holes++
		}
	}
	if holes == 0 {
		t.Error("no hole painted for the native field")
	}
	if len(h.last.Glyphs) != 0 {
		t.Errorf("%d glyphs painted under the native field", len(h.last.Glyphs))
	}
	if got := fieldsOf(t, h, input.node()); got.Traits.Autofill != platform.AutofillUsername {
		t.Errorf("field = %+v", got)
	}
}

func TestAutofillEditAtMaxLength(t *testing.T) {
	sig := NewSignal("abcde")
	var input Element
	h := newAutofillHost(t, true, func() {
		Column().Children(func() {
			TextInput(sig).Autofill(AutofillPassword).MaxLength(5).Label("Pass").Ref(&input)
		})
	})
	f := fieldsOf(t, h, input.node())
	// Typing a character into the middle of a full input is refused, not
	// shortened at the end.
	if out := f.Client.SetText("aXbcde", 1); out != "abcde" || sig.Peek() != "abcde" {
		t.Errorf("mid-text insert at the limit returned %q, signal %q", out, sig.Peek())
	}
	// Deleting still works at the limit, and typing into the gap does.
	if out := f.Client.SetText("abde", 2); out != "abde" || sig.Peek() != "abde" {
		t.Errorf("delete at the limit returned %q, signal %q", out, sig.Peek())
	}
	if out := f.Client.SetText("abXde", 3); out != "abXde" || sig.Peek() != "abXde" {
		t.Errorf("insert after delete returned %q, signal %q", out, sig.Peek())
	}
	// A whole-value fill still replaces the text, cut to the limit.
	h.e.handle(func() { sig.Set("") })
	h.frame()
	f = fieldsOf(t, h, input.node())
	if out := f.Client.SetText("abcdef", 4); out != "abcde" || sig.Peek() != "abcde" {
		t.Errorf("whole fill returned %q, signal %q", out, sig.Peek())
	}
}

func TestAutofillNativeExitDrawsText(t *testing.T) {
	now := time.Now()
	clock := func() time.Time { return now }
	count := func(h *autofillhost) (fields, holes, glyphs int) {
		fields = len(h.s.lastFields())
		for _, op := range h.last.Ops {
			if op.Kind == scene.OpHole {
				holes++
			}
		}
		return fields, holes, len(h.last.Glyphs)
	}
	checkExit := func(t *testing.T, h *autofillhost) {
		t.Helper()
		fields, holes, _ := count(h)
		if fields != 0 || holes != 0 {
			t.Errorf("exiting field: fields %d, holes %d, want none", fields, holes)
		}
	}
	t.Run("show", func(t *testing.T) {
		show := NewSignal(true)
		var input Element
		h := newAutofillHost(t, true, func() {
			Column().Children(func() {
				Show(show, func() {
					input = TextInput(NewSignal("hello")).Autofill(AutofillUsername).Label("User").
						Style(sty.Width(200), sty.Height(40), Animate(&Transition{Animation: lin100ms}),
							sty.Exit(sty.Opacity(0)))
				})
			})
		})
		h.clock = clock
		h.frame()
		if fields, holes, _ := count(h); fields != 1 || holes != 1 {
			t.Fatalf("shown field: fields %d, holes %d, want 1 and 1", fields, holes)
		}
		show.Set(false)
		h.frame()
		if h.e.n(input.node()).flags&flagExiting == 0 {
			t.Fatal("field did not start exiting")
		}
		checkExit(t, h)
		if _, _, glyphs := count(h); glyphs == 0 {
			t.Error("exiting field drew no text")
		}
		now = now.Add(34 * time.Millisecond)
		h.frame()
		if h.e.n(input.node()).flags&flagExiting == 0 {
			t.Fatal("field stopped exiting early")
		}
		checkExit(t, h)
	})
	t.Run("dialog", func(t *testing.T) {
		now = time.Now()
		open := NewSignal(true)
		var panelEl Element
		h := newAutofillHost(t, true, func() {
			Dialog(open, func(panel Element) {
				panelEl = panel
				panel.Style(sty.Width(220), Animate(&Transition{Pose: true, Animation: lin100ms}),
					sty.Enter(sty.Y(40)), sty.Exit(sty.Y(40)))
				TextInput(NewSignal("hello")).Autofill(AutofillUsername).Label("User").
					Style(sty.Width(200), sty.Height(40))
			})
		})
		h.clock = clock
		h.frame()
		if fields, holes, _ := count(h); fields != 1 || holes != 1 {
			t.Fatalf("field in dialog: fields %d, holes %d, want 1 and 1", fields, holes)
		}
		open.Set(false)
		h.frame()
		if h.e.n(panelEl.node()).flags&flagExiting == 0 {
			t.Fatal("dialog did not start exiting")
		}
		checkExit(t, h)
		now = now.Add(34 * time.Millisecond)
		h.frame()
		checkExit(t, h)
	})
}

func TestAutofillNativeCoveredHolesMatchSnapshot(t *testing.T) {
	userSig, passSig := NewSignal("ann"), NewSignal("secret")
	open := NewSignal(false)
	var user, pass Element
	h := newAutofillHost(t, true, func() {
		Column().Style(sty.Width(320)).Children(func() {
			TextInput(userSig).Placeholder("Username").Autofill(AutofillUsername).Label("User").
				Style(sty.Height(40)).Ref(&user)
			TextInput(passSig).Placeholder("Password").Autofill(AutofillPassword).Password(true).Label("Pass").
				Style(sty.Height(40)).Ref(&pass)
		})
		Dialog(open, func(panel Element) {
			Text("Wrong password").Style(sty.Width(200))
		})
	})
	check := func(t *testing.T) {
		t.Helper()
		fields := h.s.lastFields()
		var holes []scene.Rect
		for _, op := range h.last.Ops {
			if op.Kind == scene.OpHole {
				holes = append(holes, op.Rect)
			}
		}
		if len(holes) != 2 || len(fields) != 2 {
			t.Fatalf("holes = %d, fields = %d: %+v", len(holes), len(fields), fields)
		}
		for _, f := range fields {
			want := scene.Rect{
				X: float32(f.Clip.X), Y: float32(f.Clip.Y),
				W: float32(f.Clip.W), H: float32(f.Clip.H),
			}
			if !slices.Contains(holes, want) {
				t.Errorf("no hole at clip %v of field %+v; holes %v", want, f, holes)
			}
		}
	}
	check(t)
	open.Set(true)
	h.frame()
	check(t)
}

func TestAutofillNativeReadOnly(t *testing.T) {
	sig := NewSignal("locked")
	readOnly := NewSignal(true)
	var input Element
	h := newAutofillHost(t, true, func() {
		Column().Children(func() {
			TextInput(sig).Autofill(AutofillUsername).ReadOnly(readOnly).Label("User").Ref(&input)
		})
	})
	holes := func() int {
		n := 0
		for _, op := range h.last.Ops {
			if op.Kind == scene.OpHole {
				n++
			}
		}
		return n
	}
	// Read-only is drawn by ui as elsewhere, not by the host.
	if len(h.s.lastFields()) != 0 {
		t.Fatalf("read-only field in snapshot: %+v", h.s.lastFields())
	}
	if holes() != 0 || len(h.last.Glyphs) == 0 {
		t.Fatalf("read-only field: holes %d, glyphs %d", holes(), len(h.last.Glyphs))
	}
	h.focus(input.node(), true)
	// As drawn read-only inputs and Tester inputs do, it goes through the
	// input method path with the inactive state read-only gives.
	if h.e.textInput != input.node() {
		t.Errorf("read-only field took the native path: textInput = %d", h.e.textInput)
	}
	if st, ok := h.s.lastInput(); !ok || st.Active {
		t.Errorf("read-only input state = %+v, %v", st, ok)
	}

	// Editable again, the host draws it and ui leaves the hole.
	readOnly.Set(false)
	h.frame()
	if len(h.s.lastFields()) != 1 {
		t.Fatalf("editable field snapshot: %+v", h.s.lastFields())
	}
	if holes() == 0 || len(h.last.Glyphs) != 0 {
		t.Errorf("editable field: holes %d, glyphs %d", holes(), len(h.last.Glyphs))
	}
	if st, _ := h.s.lastInput(); st.Active {
		t.Errorf("native editable field told the input method active: %+v", st)
	}
	if h.e.textInput != 0 {
		t.Errorf("native editable field kept the input method: textInput = %d", h.e.textInput)
	}

	// Read-only again while focused: ui draws it once more.
	readOnly.Set(true)
	h.frame()
	if len(h.s.lastFields()) != 0 {
		t.Fatalf("read-only field back in snapshot: %+v", h.s.lastFields())
	}
	if holes() != 0 || len(h.last.Glyphs) == 0 {
		t.Errorf("read-only again: holes %d, glyphs %d", holes(), len(h.last.Glyphs))
	}
	if h.e.textInput != input.node() {
		t.Errorf("read-only field again took the native path: textInput = %d", h.e.textInput)
	}
}

func TestAutofillNativeFocusAndInput(t *testing.T) {
	drawnSig, userSig := NewSignal(""), NewSignal("")
	submits := 0
	var drawn, user Element
	h := newAutofillHost(t, true, func() {
		Column().Children(func() {
			TextInput(drawnSig).Label("Drawn").Ref(&drawn)
			TextInput(userSig).Autofill(AutofillUsername).OnSubmit(func() { submits++ }).Label("User").Ref(&user)
		})
	})
	// A drawn input takes the keyboard first.
	h.focus(drawn.node(), true)
	if st, ok := h.s.lastInput(); !ok || !st.Active {
		t.Fatalf("drawn input state = %+v, %v", st, ok)
	}
	// Moving the focus to the native field sends the snapshot before the
	// inactive input state.
	h.e.handle(func() { h.e.setFocus(user.node(), false) })
	h.e.event(platform.SurfaceEvent{Kind: platform.PointerMove, X: 1, Y: 1})
	ops := h.s.ops()
	if len(ops) < 2 || !slices.Equal(ops[len(ops)-2:], []string{"autofill", "input"}) {
		t.Fatalf("order = %v, want autofill before inactive input", ops)
	}
	if st, _ := h.s.lastInput(); st.Active {
		t.Errorf("native field told the input method active: %+v", st)
	}
	if got := fieldsOf(t, h, user.node()); !got.Focused {
		t.Errorf("native field not focused: %+v", got)
	}
	if h.e.textInput != 0 || h.e.blink.cancel != nil || h.e.blink.id != 0 {
		t.Errorf("ui still edits or blinks the native field: textInput %d, blink %+v", h.e.textInput, h.e.blink)
	}
	// A tap asks the host to bring the keyboard back.
	h.frame()
	pf := fieldsOf(t, h, user.node())
	show := pf.Show
	cx := float64(pf.Frame.X + pf.Frame.W/2)
	cy := float64(pf.Frame.Y + pf.Frame.H/2)
	h.e.enableTouch()
	h.event(platform.SurfaceEvent{Kind: platform.PointerDown, X: cx, Y: cy, Touch: true, Pointer: platform.PointerTouch, Clicks: 1})
	h.event(platform.SurfaceEvent{Kind: platform.PointerUp, X: cx, Y: cy, Touch: true, Pointer: platform.PointerTouch})
	h.e.runTimers(time.Now().Add(time.Second))
	h.frame()
	if got := fieldsOf(t, h, user.node()); got.Show <= show {
		t.Errorf("tap did not ask to show the keyboard: show %d, was %d", got.Show, show)
	}
	// Enter still submits.
	h.event(platform.SurfaceEvent{Kind: platform.KeyPressed, Key: platform.KeyEnter})
	h.event(platform.SurfaceEvent{Kind: platform.KeyReleased, Key: platform.KeyEnter})
	if submits != 1 {
		t.Errorf("submits = %d, want 1", submits)
	}
}

func TestAutofillFocusKeepsFocusVisible(t *testing.T) {
	sig := NewSignal("")
	var input Element
	h := newAutofillHost(t, false, func() {
		Column().Children(func() {
			TextInput(sig).Autofill(AutofillUsername).Label("User").Ref(&input)
		})
	})
	// A keyboard focus is visible; the host echoing it back must not hide
	// the focus ring.
	h.focus(input.node(), true)
	if !h.e.focusVisible {
		t.Fatal("focus is not visible after keyboard focus")
	}
	f := fieldsOf(t, h, input.node())
	f.Client.Focus()
	if !h.e.focusVisible || h.e.focused != input.node() {
		t.Errorf("host focus echo changed focus: visible %v, focused %d", h.e.focusVisible, h.e.focused)
	}
}

func TestTesterAutofillUnchanged(t *testing.T) {
	image := func(view func()) []byte {
		tt := NewTester(view, 300, 100)
		tt.Frame()
		return bytes.Clone(tt.Image().Pix)
	}
	if a, b := image(func() { TextInput(NewSignal("hello")).Label("Field").AutoFocus() }),
		image(func() {
			TextInput(NewSignal("hello")).Autofill(AutofillUsername).Label("Field").AutoFocus()
		}); !bytes.Equal(a, b) {
		t.Error("a marked text input drew differently in a Tester")
	}
	if a, b := image(func() { TextInput(NewSignal("secret")).Password(true).Label("Pass").AutoFocus() }),
		image(func() {
			TextInput(NewSignal("secret")).Autofill(AutofillPassword).Password(true).Label("Pass").AutoFocus()
		}); !bytes.Equal(a, b) {
		t.Error("a marked password drew differently in a Tester")
	}
	tt := NewTester(func() {
		TextInput(NewSignal("hello")).Autofill(AutofillUsername).Label("Field").AutoFocus()
	}, 300, 100)
	tt.Frame()
	active, off := tt.TextInputActive()
	st := tt.TextInputState()
	if !active || off || st.Traits.Autofill != platform.AutofillUsername || st.Client == nil {
		t.Errorf("marked field in a Tester: active %v off %v state %+v", active, off, st)
	}
	plain := NewTester(func() {
		TextInput(NewSignal("hello")).Label("Field").AutoFocus()
	}, 300, 100)
	plain.Frame()
	active, off = plain.TextInputActive()
	st = plain.TextInputState()
	if !active || off || st.Traits.Autofill != platform.AutofillNone || st.Client == nil {
		t.Errorf("unmarked field in a Tester: active %v off %v state %+v", active, off, st)
	}
	if a, b := image(func() { OneTimeCodeInput(NewSignal("123456")).Label("Code").AutoFocus() }),
		image(func() {
			OneTimeCodeInput(NewSignal("123456")).Autofill(AutofillOneTimeCode).Label("Code").AutoFocus()
		}); !bytes.Equal(a, b) {
		t.Error("a one-time code input drew differently in a Tester")
	}
	code := NewTester(func() {
		OneTimeCodeInput(NewSignal("123456")).Label("Code").AutoFocus()
	}, 300, 100)
	code.Frame()
	active, off = code.TextInputActive()
	st = code.TextInputState()
	if !active || off || st.Traits.Autofill != platform.AutofillOneTimeCode || st.Client == nil {
		t.Errorf("one-time code in a Tester: active %v off %v state %+v", active, off, st)
	}
}
