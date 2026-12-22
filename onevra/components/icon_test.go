package components_test

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestIconSources(t *testing.T) {
	wide := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="24" viewBox="0 0 48 24"><path d="M2 2h44v20H2z" fill="currentColor"/></svg>`))
	for _, svg := range []*ui.SVG{lucide.Search(), wide, nil} {
		for _, dark := range []bool{false, true} {
			for _, scale := range []float32{1, 2} {
				t.Run(fmt.Sprintf("%p/%v/%g", svg, dark, scale), func(t *testing.T) {
					build := func(icon func() ui.Element) *ui.Tester {
						tt := ui.NewTester(func() {
							c := ui.Current()
							c.SetTheme(theme.Palette(dark))
							ui.Row().Style(s.FontSize(24), s.TextColor(s.Palette.Accent)).Children(func() {
								icon().Label("inherited")
								icon().Style(s.Width(32), s.Height(32), s.TextColor(s.Palette.TextMuted)).Label("explicit")
							})
						}, 160, 80)
						tt.SetScale(scale)
						return tt
					}
					want := build(func() ui.Element { return ui.Icon(svg) })
					for _, create := range []func() ui.Element{
						func() ui.Element { return components.Icon(svg) },
						func() ui.Element { return components.Icon(func() *ui.SVG { return svg }) },
					} {
						got := build(create)
						if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
							t.Fatal("Icon changed SVG rendering or style inheritance")
						}
						for _, label := range []string{"inherited", "explicit"} {
							g, gok := got.Find(label)
							w, wok := want.Find(label)
							if !gok || !wok || g != w {
								t.Fatalf("%s bounds %v, want %v", label, g, w)
							}
						}
					}
				})
			}
		}
	}
}

func TestIconAccessorFollowsSignal(t *testing.T) {
	revealed := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		components.Icon(func() *ui.SVG {
			if revealed.Get() {
				return lucide.EyeOff()
			}
			return lucide.Eye()
		}).Label("reveal")
	}, 100, 100)
	want := func(svg *ui.SVG) *ui.Tester {
		return ui.NewTester(func() { ui.Icon(svg).Label("reveal") }, 100, 100)
	}
	if !bytes.Equal(tt.Image().Pix, want(lucide.Eye()).Image().Pix) {
		t.Fatal("initial icon does not match Eye")
	}
	revealed.Set(true)
	tt.Frame()
	if !bytes.Equal(tt.Image().Pix, want(lucide.EyeOff()).Image().Pix) {
		t.Fatal("icon did not update to EyeOff after the signal changed")
	}
	revealed.Set(false)
	tt.Frame()
	if !bytes.Equal(tt.Image().Pix, want(lucide.Eye()).Image().Pix) {
		t.Fatal("icon did not return to Eye after the signal changed back")
	}
}

func TestIconAccessor(t *testing.T) {
	calls, builds := 0, 0
	var empty func() *ui.SVG
	tt := ui.NewTester(func() {
		builds++
		ui.Row().Children(func() {
			components.Icon(func() *ui.SVG { calls++; return lucide.Search() }).Label("search")
			components.Icon(empty).Style(s.Width(20), s.Height(20)).Label("empty")
			components.Icon(lucide.Settings).Style(s.Width(20), s.Height(20))
		})
	}, 100, 50)
	if calls != builds || calls == 0 {
		t.Fatalf("accessor called %d times for %d builds", calls, builds)
	}
	if r, ok := tt.Find("empty"); !ok || r.W != 20 || r.H != 20 {
		t.Fatalf("nil accessor lost element geometry: %v", r)
	}
}
