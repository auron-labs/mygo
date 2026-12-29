package mobile

import (
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/auron-labs/mygo/internal/mobile/wire"
	"github.com/auron-labs/mygo/internal/platform"
	"github.com/auron-labs/mygo/internal/wait"
)

type testAutofillClient struct {
	mu       sync.Mutex
	texts    []string
	seqs     []uint64
	focused  int
	setReply func(string) string
}

func (c *testAutofillClient) SetText(s string, seq uint64) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.texts = append(c.texts, s)
	c.seqs = append(c.seqs, seq)
	if c.setReply != nil {
		return c.setReply(s)
	}
	return s
}

func (c *testAutofillClient) Focus() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.focused++
}

func (c *testAutofillClient) got() ([]string, []uint64, int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Clone(c.texts), slices.Clone(c.seqs), c.focused
}

// TestAutofillSnapshot checks the encoding of PlaceAutofill, that the
// host's edits reach the matching field with their sequence number, and
// that focus and submit go to the content.
func TestAutofillSnapshot(t *testing.T) {
	b, h := startBackend(t)
	w, wh := surfaceWindow(t, b, h)
	c2, c3 := &testAutofillClient{setReply: func(s string) string { return s + "!" }}, &testAutofillClient{}
	fields := []platform.AutofillField{
		{
			ID: 2, Node: 42, Traits: platform.TextTraits{Keyboard: platform.KeyboardEmail, ReturnKey: platform.ReturnNext,
				Capitalize: platform.CapitalizeNone, Autocorrect: platform.AutocorrectOff, Autofill: platform.AutofillEmail},
			Value: "a@b.c", Placeholder: "Email", Label: "Email", Disabled: true, Focused: false, Show: 3, Seq: 4,
			Frame: platform.RectF{X: 1, Y: 2, W: 3, H: 4}, Clip: platform.RectF{X: 5, Y: 6, W: 7, H: 8},
			Covers:  []platform.RectF{{X: 9, Y: 10, W: 11, H: 12}},
			Opacity: 0.5, TextColor: platform.Color{R: 1, G: 2, B: 3, A: 4},
			PlaceholderColor: platform.Color{R: 5, G: 6, B: 7, A: 8},
			CaretColor:       platform.Color{R: 9, G: 10, B: 11, A: 12},
			Background:       platform.Color{R: 13, G: 14, B: 15, A: 16},
			FontSize:         17, FontWeight: 600, Align: platform.AutofillAlignCenter, Client: c2,
		},
		{
			ID: 3, Node: 43, Traits: platform.TextTraits{Secure: true, Autofill: platform.AutofillPassword},
			Value: "secret", Placeholder: "Password", Label: "Password", Focused: true, Seq: 1,
			Frame: platform.RectF{X: 20, Y: 30, W: 40, H: 50}, Clip: platform.RectF{X: 20, Y: 30, W: 40, H: 50},
			Opacity: 1, TextColor: platform.Color{R: 255, A: 255},
			PlaceholderColor: platform.Color{R: 128, A: 255},
			CaretColor:       platform.Color{B: 255, A: 255},
			Background:       platform.Color{R: 240, G: 240, B: 240, A: 255},
			FontSize:         20, FontWeight: 400, Align: platform.AutofillAlignRight, Client: c3,
		},
	}
	onMain(b, func() { w.s.PlaceAutofill(fields) })
	wait.Until(t, "the host to hear the fields", func() bool { return h.called(wire.CallSetAutofillFields) })
	if got, want := w.s.NativeAutofill(), runtime.GOOS == "ios"; got != want {
		t.Errorf("NativeAutofill = %v, want %v", got, want)
	}
	h.mu.Lock()
	var msg []byte
	for i := len(h.msgs) - 1; i >= 0; i-- {
		r := wire.Reader{Buf: h.msgs[i]}
		if r.Uvarint() == wire.CallSetAutofillFields {
			msg = h.msgs[i]
			break
		}
	}
	h.mu.Unlock()
	if msg == nil {
		t.Fatal("no SetAutofillFields call")
	}
	r := wire.Reader{Buf: msg}
	r.Uvarint()
	if id := r.Int(); id != w.id {
		t.Errorf("window ID = %d, want %d", id, w.id)
	}
	fr := wire.Reader{Buf: r.Bytes()}
	readColor := func() platform.Color {
		return platform.Color{R: uint8(fr.Int()), G: uint8(fr.Int()), B: uint8(fr.Int()), A: uint8(fr.Int())}
	}
	type gotField struct {
		id, node                               int
		multiline, secure                      bool
		keyboard, ret, caps, correct, autofill string
		value, placeholder, label              string
		disabled, focused                      bool
		show, seq                              int
		opacity                                float64
		frame, clip                            [4]float64
		covers                                 [][4]float64
		text, ph, caret, bg                    platform.Color
		size                                   float64
		weight, align                          int
	}
	var got []gotField
	for fr.Buf != nil && len(fr.Buf) > 0 {
		var f gotField
		f.id, f.node = fr.Int(), fr.Int()
		f.multiline, f.secure = fr.Bool(), fr.Bool()
		f.keyboard, f.ret, f.caps, f.correct, f.autofill = fr.String(), fr.String(), fr.String(), fr.String(), fr.String()
		f.value, f.placeholder, f.label = fr.String(), fr.String(), fr.String()
		f.disabled, f.focused = fr.Bool(), fr.Bool()
		f.show, f.seq, f.opacity = fr.Int(), fr.Int(), fr.Float()
		f.frame = [4]float64{fr.Float(), fr.Float(), fr.Float(), fr.Float()}
		f.clip = [4]float64{fr.Float(), fr.Float(), fr.Float(), fr.Float()}
		for n := fr.Int(); n > 0; n-- {
			f.covers = append(f.covers, [4]float64{fr.Float(), fr.Float(), fr.Float(), fr.Float()})
		}
		f.text, f.ph, f.caret, f.bg = readColor(), readColor(), readColor(), readColor()
		f.size, f.weight, f.align = fr.Float(), fr.Int(), fr.Int()
		got = append(got, f)
	}
	if fr.Err != nil || len(got) != 2 {
		t.Fatalf("%d fields, err %v", len(got), fr.Err)
	}
	if g := got[0]; g.id != 2 || g.node != 42 || g.multiline || g.secure || g.keyboard != "email" || g.ret != "next" ||
		g.caps != "none" || g.correct != "off" || g.autofill != "email" || g.value != "a@b.c" || g.placeholder != "Email" ||
		g.label != "Email" || !g.disabled || g.focused || g.show != 3 || g.seq != 4 || g.opacity != 0.5 ||
		g.frame != [4]float64{1, 2, 3, 4} || g.clip != [4]float64{5, 6, 7, 8} ||
		len(g.covers) != 1 || g.covers[0] != [4]float64{9, 10, 11, 12} ||
		g.text != (platform.Color{R: 1, G: 2, B: 3, A: 4}) || g.ph != (platform.Color{R: 5, G: 6, B: 7, A: 8}) ||
		g.caret != (platform.Color{R: 9, G: 10, B: 11, A: 12}) || g.bg != (platform.Color{R: 13, G: 14, B: 15, A: 16}) ||
		g.size != 17 || g.weight != 600 || g.align != int(platform.AutofillAlignCenter) {
		t.Errorf("first field = %+v", g)
	}
	if g := got[1]; g.id != 3 || g.node != 43 || !g.secure || g.autofill != "password" || g.value != "secret" ||
		!g.focused || g.align != int(platform.AutofillAlignRight) || g.text != (platform.Color{R: 255, A: 255}) {
		t.Errorf("second field = %+v", g)
	}

	// An edit reaches the field of its ID, with its sequence number, and
	// its answer is the resulting text.
	var reply []byte
	h.onUI(func() {
		reply = deliver(encodeEvent(func(wr *wire.Writer) {
			wr.Uvarint(wire.EventAutofillEdited)
			wr.Int(w.id)
			wr.Int(2)
			wr.String("pw")
			wr.Int(7)
		}), true)
	})
	rr := wire.Reader{Buf: reply}
	if text := rr.String(); text != "pw!" {
		t.Errorf("edit reply %q, want pw!", text)
	}
	if texts, seqs, focused := c2.got(); !slices.Equal(texts, []string{"pw"}) || !slices.Equal(seqs, []uint64{7}) || focused != 0 {
		t.Errorf("field 2: %q, %v, focus %d", texts, seqs, focused)
	}
	if texts, _, focused := c3.got(); len(texts) != 0 || focused != 0 {
		t.Errorf("field 3 heard field 2's edit: %q, focus %d", texts, focused)
	}

	// Focus reaches the field of its ID.
	h.onUI(func() {
		deliver(encodeEvent(func(wr *wire.Writer) {
			wr.Uvarint(wire.EventAutofillFocused)
			wr.Int(w.id)
			wr.Int(3)
		}), true)
	})
	wait.Until(t, "the focus event", func() bool {
		_, _, focused := c3.got()
		return focused == 1
	})
	if _, _, focused := c2.got(); focused != 0 {
		t.Errorf("field 2 focus = %d, want 0", focused)
	}

	// Submit takes the existing Enter key path.
	before := wh.kinds(platform.KeyPressed)
	h.onUI(func() {
		deliver(encodeEvent(func(wr *wire.Writer) {
			wr.Uvarint(wire.EventAutofillSubmit)
			wr.Int(w.id)
			wr.Int(3)
		}), true)
	})
	wait.Until(t, "the Enter key", func() bool { return wh.kinds(platform.KeyPressed) == before+1 })
	wh.mu.Lock()
	found := false
	for _, ev := range wh.events {
		if ev.Kind == platform.KeyPressed && ev.Key == platform.KeyEnter {
			found = true
		}
	}
	wh.mu.Unlock()
	if !found {
		t.Error("submit sent no Enter key")
	}
}

// An edit of a field not in the last snapshot answers its text unchanged.
func TestAutofillEditUnknownField(t *testing.T) {
	b, h := startBackend(t)
	w, _ := surfaceWindow(t, b, h)
	var reply []byte
	h.onUI(func() {
		reply = deliver(encodeEvent(func(wr *wire.Writer) {
			wr.Uvarint(wire.EventAutofillEdited)
			wr.Int(w.id)
			wr.Int(9)
			wr.String("kept")
			wr.Int(1)
		}), true)
	})
	rr := wire.Reader{Buf: reply}
	if text := rr.String(); text != "kept" {
		t.Errorf("reply %q, want kept", text)
	}
}
