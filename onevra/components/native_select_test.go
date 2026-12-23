package components

import (
	"bytes"
	"math"
	"slices"
	"testing"

	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestNativeSelect(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, disabled := range []bool{false, true} {
			choice, changes := ui.NewSignal(1), 0
			options := []NativeSelectOption[int]{{Value: 1, Label: "Small"}, {Value: 2, Label: "Large"}, {Value: 3, Label: "Unavailable", Disabled: true}}
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				ui.Column().Disabled(disabled).Children(func() {
					NativeSelect(choice, options).OnChange(func() { changes++ }).Trigger.Label("Size")
				})
			}, 280, 200)
			if err := tt.Click("Size"); err != nil {
				t.Fatal(err)
			}
			if disabled {
				if len(tt.Menu()) != 0 {
					t.Fatal("disabled menu opened")
				}
				continue
			}
			if !slices.Equal(tt.Menu(), []string{"Small", "Large", "Unavailable"}) {
				t.Fatal(tt.Menu())
			}
			if err := tt.ChooseMenuItem("Small"); err != nil {
				t.Fatal(err)
			}
			if changes != 0 {
				t.Fatal("same value reported change")
			}
			tt.Key(0, ui.KeyDown)
			if err := tt.ChooseMenuItem("Large"); err != nil {
				t.Fatal(err)
			}
			if choice.Peek() != 2 || changes != 1 || !tt.HasText("Large") {
				t.Fatalf("choice=%d changes=%d", choice.Peek(), changes)
			}
			tt.Key(0, ui.KeyDown)
			_ = tt.ChooseMenuItem("Unavailable")
			if choice.Peek() != 2 || changes != 1 {
				t.Fatal("disabled option changed selection")
			}
			tt.CloseMenu()
			_ = tt.Click("Size")
			tt.CloseMenu()
			if changes != 1 {
				t.Fatal("dismissal changed selection")
			}
		}
	}
}

func TestNativeSelectShort(t *testing.T) {
	choice, changes := ui.NewSignal("harbor-backups"), 0
	options := []NativeSelectOption[string]{
		{Value: "harbor-backups", Label: "harbor-backups · S3", Short: "harbor-backups"},
		{Value: "other", Label: "Other"},
	}
	tt := ui.NewTester(func() {
		NativeSelect(choice, options).OnChange(func() { changes++ })
	}, 320, 100)
	if !tt.HasExactText("harbor-backups") || tt.HasText("harbor-backups · S3") {
		t.Fatalf("trigger texts %q, want only the short label", tt.Texts())
	}
	if _, ok := tt.Find("harbor-backups"); !ok {
		t.Fatalf("trigger is not named by its short label: texts %q", tt.Texts())
	}
	if err := tt.Click("harbor-backups"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tt.Menu(), []string{"harbor-backups · S3", "Other"}) {
		t.Fatalf("menu %v, want full labels", tt.Menu())
	}
	if err := tt.ChooseMenuItem("Other"); err != nil {
		t.Fatal(err)
	}
	if choice.Peek() != "other" || changes != 1 || !tt.HasExactText("Other") || tt.HasText("harbor-backups") {
		t.Fatalf("choice=%q changes=%d texts=%q, want the label of an option without Short", choice.Peek(), changes, tt.Texts())
	}
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("harbor-backups · S3"); err != nil {
		t.Fatal(err)
	}
	if choice.Peek() != "harbor-backups" || changes != 2 || !tt.HasExactText("harbor-backups") || tt.HasText("harbor-backups · S3") {
		t.Fatalf("choice=%q changes=%d texts=%q, want the short label back", choice.Peek(), changes, tt.Texts())
	}
}

func TestNativeSelectEmpty(t *testing.T) {
	choice := ui.NewSignal("unknown")
	tt := ui.NewTester(func() {
		NativeSelect(choice, []NativeSelectOption[string]{}).Trigger.Label("Empty")
	}, 200, 100)
	if err := tt.Click("Empty"); err != nil {
		t.Fatal(err)
	}
	if len(tt.Menu()) != 0 || choice.Peek() != "unknown" {
		t.Fatal("empty select changed")
	}
	row := ui.NewTester(func() {
		NativeSelect(choice, []NativeSelectOption[string]{}).Row().Trigger.Label("Empty row")
	}, 200, 100)
	if err := row.Click("Empty row"); err != nil {
		t.Fatal(err)
	}
	if len(row.Menu()) != 0 || choice.Peek() != "unknown" {
		t.Fatal("empty row select changed")
	}
}

func buildNativeSelect(dark bool, apply func(*NativeSelectParts) *NativeSelectParts) *ui.Tester {
	return ui.NewTester(func() {
		c := ui.Current()
		c.SetTheme(theme.Palette(dark))
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Background(s.Palette.Background)).Children(func() {
			ui.Text("Destination").Style(s.Grow(1), s.MinWidth(0))
			p := NativeSelect(ui.NewSignal("harbor-backups"), []NativeSelectOption[string]{
				{Value: "harbor-backups", Label: "harbor-backups"},
				{Value: "other", Label: "Other"},
			})
			if apply != nil {
				p = apply(p)
			}
			p.Trigger.Label("Destination value")
		})
	}, 320, 100)
}

func nativeSelectGaps(t *testing.T, tt *ui.Tester) (trigger, text ui.Rect, left, right float32) {
	t.Helper()
	var ok bool
	trigger, ok = tt.Find("Destination value")
	if !ok {
		t.Fatal("trigger missing")
	}
	text, ok = tt.Find("harbor-backups")
	if !ok {
		t.Fatal("selected label missing")
	}
	return trigger, text, text.X - trigger.X, trigger.X + trigger.W - (text.X + text.W)
}

func regionHasInk(tt *ui.Tester, r ui.Rect) bool {
	img := tt.Image()
	b := img.Bounds()
	x0, y0 := max(int(r.X+0.5), b.Min.X), max(int(r.Y+0.5), b.Min.Y)
	x1, y1 := min(int(r.X+r.W+0.5), b.Max.X), min(int(r.Y+r.H+0.5), b.Max.Y)
	if x1 <= x0 || y1 <= y0 {
		return false
	}
	first := img.RGBAAt(x0, y0)
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			if img.RGBAAt(x, y) != first {
				return true
			}
		}
	}
	return false
}

func TestNativeSelectChevronVariants(t *testing.T) {
	for _, dark := range []bool{false, true} {
		pal := theme.Palette(dark)
		leftPad, rightPad, hiddenRight := pal.Space(2.5)+1, pal.Space(6)+1, pal.Space(2.5)+1
		images := map[string][]byte{}
		for _, tc := range []struct {
			name   string
			apply  func(*NativeSelectParts) *NativeSelectParts
			right  float32
			ink    bool
			hidden bool
		}{
			{name: "default", right: rightPad, ink: true},
			{name: "hidden", apply: func(p *NativeSelectParts) *NativeSelectParts { return p.HideChevron() }, right: hiddenRight, hidden: true},
			{name: "nil hides", apply: func(p *NativeSelectParts) *NativeSelectParts { return p.Chevron(nil) }, right: hiddenRight, hidden: true},
			{name: "custom", apply: func(p *NativeSelectParts) *NativeSelectParts { return p.Chevron(lucide.ChevronRight()) }, right: rightPad, ink: true},
			{name: "custom then hidden", apply: func(p *NativeSelectParts) *NativeSelectParts { return p.Chevron(lucide.ChevronRight()).HideChevron() }, right: hiddenRight, hidden: true},
			{name: "hidden then custom", apply: func(p *NativeSelectParts) *NativeSelectParts { return p.HideChevron().Chevron(lucide.ChevronRight()) }, right: rightPad, ink: true},
		} {
			tt := buildNativeSelect(dark, tc.apply)
			tr, _, left, right := nativeSelectGaps(t, tt)
			if math.Abs(float64(left-leftPad)) > 0.01 || math.Abs(float64(right-tc.right)) > 0.01 {
				t.Fatalf("dark=%v %s: gaps %v/%v, want %v/%v", dark, tc.name, left, right, leftPad, tc.right)
			}
			slot := ui.Rect{X: tr.X + tr.W - 21, Y: tr.Y + tr.H/2 - 9, W: 18, H: 18}
			if tc.hidden {
				slot = ui.Rect{X: tr.X + tr.W - 9, Y: tr.Y + tr.H/2 - 9, W: 6, H: 18}
			}
			if got := regionHasInk(tt, slot); got != tc.ink {
				t.Fatalf("dark=%v %s: trailing slot ink=%v, want %v", dark, tc.name, got, tc.ink)
			}
			images[tc.name] = slices.Clone(tt.Image().Pix)
		}
		if bytes.Equal(images["default"], images["custom"]) {
			t.Fatalf("dark=%v: custom chevron drew the same as the default", dark)
		}
		if !bytes.Equal(images["custom"], images["hidden then custom"]) {
			t.Fatalf("dark=%v: HideChevron before Chevron changed the result", dark)
		}
		if !bytes.Equal(images["hidden"], images["custom then hidden"]) {
			t.Fatalf("dark=%v: HideChevron after custom Chevron left the icon or its room", dark)
		}
	}
}

func TestNativeSelectRowChevronOrders(t *testing.T) {
	for _, dark := range []bool{false, true} {
		space := theme.Palette(dark).Space
		base := buildNativeSelect(dark, func(p *NativeSelectParts) *NativeSelectParts { return p.Row() })
		baseRect, _, baseLeft, baseRight := nativeSelectGaps(t, base)
		if math.Abs(float64(baseLeft)) > 0.01 || math.Abs(float64(baseRight)) > 0.01 {
			t.Fatalf("dark=%v row gaps %v/%v, want 0/0", dark, baseLeft, baseRight)
		}
		images := map[string][]byte{}
		for _, tc := range []struct {
			name  string
			apply func(*NativeSelectParts) *NativeSelectParts
		}{
			{name: "Row.Chevron", apply: func(p *NativeSelectParts) *NativeSelectParts { return p.Row().Chevron(lucide.ChevronRight()) }},
			{name: "Chevron.Row", apply: func(p *NativeSelectParts) *NativeSelectParts { return p.Chevron(lucide.ChevronRight()).Row() }},
		} {
			tt := buildNativeSelect(dark, tc.apply)
			tr, _, left, right := nativeSelectGaps(t, tt)
			if math.Abs(float64(left)) > 0.01 || math.Abs(float64(right-space(6))) > 0.01 {
				t.Fatalf("dark=%v %s: gaps %v/%v, want 0/%v", dark, tc.name, left, right, space(6))
			}
			if math.Abs(float64(tr.W-baseRect.W-space(6))) > 0.01 {
				t.Fatalf("dark=%v %s: width %v, want %v more than row alone", dark, tc.name, tr.W, space(6))
			}
			img := tt.Image()
			if img.RGBAAt(int(tr.X+tr.W/2), int(tr.Y+3)) != img.RGBAAt(1, 1) {
				t.Fatalf("dark=%v %s: row trigger painted a background", dark, tc.name)
			}
			slot := ui.Rect{X: tr.X + tr.W - 21, Y: tr.Y + tr.H/2 - 9, W: 18, H: 18}
			if !regionHasInk(tt, slot) {
				t.Fatalf("dark=%v %s: trailing chevron missing", dark, tc.name)
			}
			images[tc.name] = slices.Clone(img.Pix)
		}
		if !bytes.Equal(images["Row.Chevron"], images["Chevron.Row"]) {
			t.Fatalf("dark=%v: Row and Chevron call order changed the pixels", dark)
		}
		// Hiding the chevron before or after Row stays hidden as well.
		hidden := buildNativeSelect(dark, func(p *NativeSelectParts) *NativeSelectParts { return p.HideChevron().Row() })
		htr, _, hleft, hright := nativeSelectGaps(t, hidden)
		if math.Abs(float64(hleft)) > 0.01 || math.Abs(float64(hright)) > 0.01 {
			t.Fatalf("dark=%v HideChevron.Row gaps %v/%v, want 0/0", dark, hleft, hright)
		}
		if math.Abs(float64(htr.W-baseRect.W)) > 0.01 || !bytes.Equal(hidden.Image().Pix, base.Image().Pix) {
			t.Fatalf("dark=%v HideChevron.Row drew or sized differently from Row", dark)
		}
		rowHidden := buildNativeSelect(dark, func(p *NativeSelectParts) *NativeSelectParts { return p.Row().HideChevron() })
		rhtr, _, rhleft, rhright := nativeSelectGaps(t, rowHidden)
		if math.Abs(float64(rhleft)) > 0.01 || math.Abs(float64(rhright)) > 0.01 {
			t.Fatalf("dark=%v Row.HideChevron gaps %v/%v, want 0/0", dark, rhleft, rhright)
		}
		if math.Abs(float64(rhtr.W-baseRect.W)) > 0.01 || !bytes.Equal(rowHidden.Image().Pix, base.Image().Pix) {
			t.Fatalf("dark=%v Row.HideChevron drew or sized differently from Row", dark)
		}
		rowIconHidden := buildNativeSelect(dark, func(p *NativeSelectParts) *NativeSelectParts {
			return p.Row().Chevron(lucide.ChevronRight()).HideChevron()
		})
		rihtr, _, rihleft, rihright := nativeSelectGaps(t, rowIconHidden)
		if math.Abs(float64(rihleft)) > 0.01 || math.Abs(float64(rihright)) > 0.01 {
			t.Fatalf("dark=%v Row.Chevron.HideChevron gaps %v/%v, want 0/0", dark, rihleft, rihright)
		}
		if math.Abs(float64(rihtr.W-baseRect.W)) > 0.01 || !bytes.Equal(rowIconHidden.Image().Pix, base.Image().Pix) {
			t.Fatalf("dark=%v Row.Chevron.HideChevron drew or sized differently from Row", dark)
		}
		rowNil := buildNativeSelect(dark, func(p *NativeSelectParts) *NativeSelectParts {
			return p.Row().Chevron(nil)
		})
		rntr, _, rnleft, rnright := nativeSelectGaps(t, rowNil)
		if math.Abs(float64(rnleft)) > 0.01 || math.Abs(float64(rnright)) > 0.01 {
			t.Fatalf("dark=%v Row.Chevron(nil) gaps %v/%v, want 0/0", dark, rnleft, rnright)
		}
		if math.Abs(float64(rntr.W-baseRect.W)) > 0.01 || !bytes.Equal(rowNil.Image().Pix, base.Image().Pix) {
			t.Fatalf("dark=%v Row.Chevron(nil) drew or sized differently from Row", dark)
		}
		// Hiding the chevron and then choosing an icon restores its room and glyph.
		rowHiddenIcon := buildNativeSelect(dark, func(p *NativeSelectParts) *NativeSelectParts {
			return p.Row().HideChevron().Chevron(lucide.ChevronRight())
		})
		rhitr, _, rhiLeft, rhiRight := nativeSelectGaps(t, rowHiddenIcon)
		if math.Abs(float64(rhiLeft)) > 0.01 || math.Abs(float64(rhiRight-space(6))) > 0.01 {
			t.Fatalf("dark=%v Row.HideChevron.Chevron gaps %v/%v, want 0/%v", dark, rhiLeft, rhiRight, space(6))
		}
		if math.Abs(float64(rhitr.W-baseRect.W-space(6))) > 0.01 || !bytes.Equal(rowHiddenIcon.Image().Pix, images["Row.Chevron"]) {
			t.Fatalf("dark=%v Row.HideChevron.Chevron drew or sized differently from Row.Chevron", dark)
		}
	}
}

func TestNativeSelectRowLook(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt := buildNativeSelect(dark, func(p *NativeSelectParts) *NativeSelectParts { return p.Row() })
		tr, _, _, _ := nativeSelectGaps(t, tt)
		img := tt.Image()
		backdrop := img.RGBAAt(1, 1)
		sample := func(r ui.Rect) (x, y int) { return int(r.X + r.W/2), int(r.Y + 3) }
		x, y := sample(tr)
		if got := img.RGBAAt(x, y); got != backdrop {
			t.Fatalf("dark=%v row trigger painted a background or border: %v, want %v", dark, got, backdrop)
		}
		tt.MoveTo(ui.Point{X: tr.X + tr.W/2, Y: tr.Y + tr.H/2})
		img = tt.Image()
		if got := img.RGBAAt(x, y); got != backdrop {
			t.Fatalf("dark=%v row hover painted a background: %v, want %v", dark, got, backdrop)
		}
		tt.PressButton(tr.Center(), 0, 1)
		img = tt.Image()
		pressed := img.RGBAAt(x, y)
		tt.ReleaseButton(tr.Center(), 0)
		tt.CloseMenu()
		if pressed != backdrop {
			t.Fatalf("dark=%v row press painted a background: %v, want %v", dark, pressed, backdrop)
		}
		// The default trigger keeps its surface face and border.
		def := buildNativeSelect(dark, nil)
		dtr, _, _, _ := nativeSelectGaps(t, def)
		dimg := def.Image()
		dx, dy := sample(dtr)
		if got := dimg.RGBAAt(dx, dy); got == backdrop {
			t.Fatalf("dark=%v default trigger lost its surface face", dark)
		}
		// Keyboard focus keeps its visible ring.
		focus := buildNativeSelect(dark, func(p *NativeSelectParts) *NativeSelectParts { return p.Row() })
		before := slices.Clone(focus.Image().Pix)
		focus.Key(0, ui.KeyTab)
		if !focus.Focused("Destination value") {
			t.Fatalf("dark=%v row trigger did not take focus", dark)
		}
		if bytes.Equal(before, focus.Image().Pix) {
			t.Fatalf("dark=%v row trigger lost its focus-visible ring", dark)
		}
	}
}

func TestNativeSelectRowShrinks(t *testing.T) {
	options := []NativeSelectOption[string]{{Value: "value", Label: "harbor-backups-very-long-name"}}
	build := func(width float32) ui.Rect {
		t.Helper()
		tt := ui.NewTester(func() {
			c := ui.Current()
			c.SetTheme(theme.LightPalette())
			ui.Row().Style(s.Width(width), s.Height(60), s.Align(s.Center)).Children(func() {
				ui.Text("Destination").Style(s.Grow(1), s.MinWidth(0))
				NativeSelect(ui.NewSignal("value"), options).Row().Trigger.Label("Destination value")
			})
		}, 400, 100)
		tt.Frame()
		tr, ok := tt.Find("Destination value")
		if !ok {
			t.Fatal("trigger missing")
		}
		return tr
	}
	wide, narrow := build(320), build(120)
	if narrow.W >= wide.W {
		t.Fatalf("narrow row trigger %v not smaller than wide %v", narrow.W, wide.W)
	}
	if narrow.W <= 0 || narrow.X+narrow.W > 120.01 {
		t.Fatalf("narrow row trigger %+v overflows its 120-DIP row", narrow)
	}
}

func TestNativeSelectRowDisabled(t *testing.T) {
	for _, dark := range []bool{false, true} {
		build := func(disabled bool) *ui.Tester {
			return ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				ui.Column().Disabled(disabled).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center), s.Background(s.Palette.Background)).Children(func() {
						ui.Text("Destination").Style(s.Grow(1), s.MinWidth(0))
						NativeSelect(ui.NewSignal("harbor-backups"), []NativeSelectOption[string]{
							{Value: "harbor-backups", Label: "harbor-backups"},
							{Value: "other", Label: "Other"},
						}).Row().Trigger.Label("Destination value")
					})
				})
			}, 320, 100)
		}
		enabled, disabled := build(false), build(true)
		if bytes.Equal(enabled.Image().Pix, disabled.Image().Pix) {
			t.Fatalf("dark=%v: disabled row looks the same as enabled", dark)
		}
		if err := disabled.Click("Destination value"); err != nil {
			t.Fatal(err)
		}
		if len(disabled.Menu()) != 0 {
			t.Fatalf("dark=%v: disabled row opened its menu", dark)
		}
	}
}

func TestNativeSelectRowMenu(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, order := range []string{"Row", "Row.Chevron", "Chevron.Row"} {
			choice, changes := ui.NewSignal("harbor-backups"), 0
			options := []NativeSelectOption[string]{
				{Value: "harbor-backups", Label: "harbor-backups"},
				{Value: "other", Label: "Other"},
				{Value: "locked", Label: "Locked", Disabled: true},
			}
			tt := ui.NewTester(func() {
				c := ui.Current()
				c.SetTheme(theme.Palette(dark))
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Center)).Children(func() {
					ui.Text("Destination").Style(s.Grow(1), s.MinWidth(0))
					p := NativeSelect(choice, options).OnChange(func() { changes++ })
					switch order {
					case "Row":
						p.Row()
					case "Row.Chevron":
						p.Row().Chevron(lucide.ChevronRight())
					case "Chevron.Row":
						p.Chevron(lucide.ChevronRight()).Row()
					}
					p.Trigger.Label("Destination value")
				})
			}, 320, 100)
			if err := tt.Click("Destination value"); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(tt.Menu(), []string{"harbor-backups", "Other", "Locked"}) {
				t.Fatalf("dark=%v %s: menu %v", dark, order, tt.Menu())
			}
			if err := tt.ChooseMenuItem("harbor-backups"); err != nil {
				t.Fatal(err)
			}
			if choice.Peek() != "harbor-backups" || changes != 0 {
				t.Fatalf("dark=%v %s: same value changed or reported: %q/%d", dark, order, choice.Peek(), changes)
			}
			tt.CloseMenu()
			if err := tt.Click("Destination value"); err != nil {
				t.Fatal(err)
			}
			_ = tt.ChooseMenuItem("Locked")
			if choice.Peek() != "harbor-backups" || changes != 0 {
				t.Fatalf("dark=%v %s: disabled option changed selection: %q/%d", dark, order, choice.Peek(), changes)
			}
			tt.CloseMenu()
			if err := tt.Click("Destination value"); err != nil {
				t.Fatal(err)
			}
			if err := tt.ChooseMenuItem("Other"); err != nil {
				t.Fatal(err)
			}
			if choice.Peek() != "other" || changes != 1 || !tt.HasText("Other") || tt.HasText("harbor-backups") {
				t.Fatalf("dark=%v %s: choice %q changes %d texts %q", dark, order, choice.Peek(), changes, tt.Texts())
			}
			if err := tt.Click("Destination value"); err != nil {
				t.Fatal(err)
			}
			if err := tt.ChooseMenuItem("Other"); err != nil {
				t.Fatal(err)
			}
			if changes != 1 {
				t.Fatalf("dark=%v %s: same value reported again: %d", dark, order, changes)
			}
		}
	}
}
