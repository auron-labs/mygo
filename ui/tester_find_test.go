package ui

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/auron-labs/mygo/style"
)

// Click clicks the button a user means, not a toast above it showing the
// same words, which Find, looking at the layers on top first, finds.
func TestTesterClickPrefersWhatTakesClicks(t *testing.T) {
	var ctx *Context
	saved := 0
	tt := NewTester(func() {
		ctx = cur()
		Button("Save").OnClick(func() { saved++ })
	}, 400, 300)
	ctx.Toast("Save")
	tt.Frame()
	toast, _ := tt.Find("Save")
	if toast.Y < 200 {
		t.Fatalf("Find found %v, not the toast near the bottom", toast)
	}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if saved != 1 {
		t.Error("Click clicked the toast, not the button")
	}
	// A text that takes no clicks is clicked when nothing covers it.
	if err := tt.Click("Save"); err != nil || saved != 2 {
		t.Errorf("clicked %d times: %v", saved, err)
	}
}

// Click returns an error, clicking nothing, when what shows s is covered.
func TestTesterClickCovered(t *testing.T) {
	clicks := 0
	tt := NewTester(func() {
		Box().Style(style.Width(200), style.Height(200)).Children(func() {
			Button("Under").Style(style.Position(style.Absolute), style.Left(10), style.Top(10)).OnClick(func() { clicks++ })
			Box().Style(style.Position(style.Absolute), style.Width(200), style.Height(200)).OnClick(func() {})
		})
	}, 300, 300)
	if err := tt.Click("Under"); err == nil || clicks != 0 {
		t.Errorf("clicked a covered button: %v, %d clicks", err, clicks)
	}
}

// Find gives the box an element shows in, posed: moved by its Pose, by a
// Draggable's offset, and on its way in, by its Enter. Click clicks
// there.
func TestTesterFindPosed(t *testing.T) {
	offset := NewSignal(Point{})
	in := NewSignal(false)
	clicks := 0
	tt := NewTester(func() {
		Box().Label("posed").Style(style.Width(40), style.Height(40), style.Translate(100, 50))
		Box().Label("card").Style(style.Width(40), style.Height(40)).Draggable(offset, DraggableOptions{}).OnClick(func() { clicks++ })
		Show(in.Get, func() {
			Box().Label("entering").Style(style.Width(40), style.Height(40), style.Enter(style.X(200)),
				Animate(&Transition{Animation: Animation{Duration: 100 * time.Millisecond, Ease: Linear}}))
		})
	}, 400, 400)
	if r := box(t, tt, "posed"); r.X != 100 || r.Y != 50 {
		t.Errorf("the posed box at %v, not moved by its Pose", r)
	}
	in.Set(true)
	tt.Frame()
	r := box(t, tt, "entering")
	if r.X <= 0 {
		t.Errorf("the box on its way in at %v, not where its Enter shows it", r)
	}
	tt.Advance(time.Second)
	if r := box(t, tt, "entering"); r.X != 0 {
		t.Errorf("the box in at %v, not where it rests", r)
	}
	offset.Set(Point{150, 200})
	tt.Advance(time.Second)
	if r := box(t, tt, "card"); abs32(r.X-150) > 0.5 || abs32(r.Y-240) > 0.5 {
		t.Errorf("the dragged card at %v, not moved by its offset", r)
	}
	if err := tt.Click("card"); err != nil || clicks != 1 {
		t.Errorf("Click on the dragged card: %v, %d clicks", err, clicks)
	}
}

// HasText matches part of a text or a label, as before 1.0, and not a
// placeholder; HasExactText a whole one.
func TestTesterHasText(t *testing.T) {
	q := NewSignal("")
	tt := NewTester(func() {
		Text("Deleted 3 items")
		Text("page /a/b")
		TextInput(q).Placeholder("Search mail")
		TextInput(q).Label("Subject")
		Box().Label("Drop zone").Style(style.Width(20), style.Height(20))
		Button("Send")
	}, 300, 200)
	if !tt.HasText("3 items") || !tt.HasText("page /a") || tt.HasText("4 items") {
		t.Error("HasText missed part of a text, or matched none")
	}
	if !tt.HasText("Subject") || !tt.HasText("Drop") || tt.HasText("Search mail") {
		t.Errorf("HasText missed a label, or matched a placeholder: %q", tt.Texts())
	}
	if !tt.HasExactText("Deleted 3 items") || tt.HasExactText("3 items") || tt.HasExactText("page /a") {
		t.Error("HasExactText matched part of a text, or missed a whole one")
	}
	want := []string{"Deleted 3 items", "page /a/b", "Subject", "Drop zone", "Send"}
	if got := tt.Texts(); !slices.Equal(got, want) {
		t.Errorf("Texts %q, want %q", got, want)
	}
}

// An input the app labels as its placeholder reads is named by the app,
// whichever it was given first: Texts lists its label, as before 1.0,
// and a placeholder that changes leaves it.
func TestLabelLikeThePlaceholder(t *testing.T) {
	hint := NewSignal("Search")
	tt := NewTester(func() {
		TextInput(NewSignal("")).Placeholder("Name").Label("Name")
		mail := TextInput(NewSignal(""))
		mail.Label("Mail")
		mail.Placeholder("Mail")
		search := TextInput(NewSignal(""))
		search.Label("Search")
		search.Placeholder(hint.Get)
		TextInput(NewSignal("")).Placeholder("Phone")
	}, 300, 200)
	if got, want := tt.Texts(), []string{"Name", "Mail", "Search"}; !slices.Equal(got, want) {
		t.Errorf("Texts %q, want %q", got, want)
	}
	hint.Set("Search 3 items")
	tt.Frame()
	if _, ok := tt.AccessByRole(RoleTextField, "Search"); !ok {
		t.Errorf("a changed placeholder renamed the input the app labeled: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(RoleTextField, "Phone"); !ok {
		t.Error("an input without a label is not named by its placeholder")
	}
}

// A timer asks for no frame until it is due: FrameRequested is false
// while one waits, which NextTimer tells of. Every step moves the clock
// on by a frame of 16 ms.
func TestTesterTimers(t *testing.T) {
	var ctx *Context
	ran := false
	tt := NewTester(func() { ctx = cur() }, 100, 100)
	if _, ok := tt.NextTimer(); ok {
		t.Fatal("a timer before any was set")
	}
	ctx.After(time.Second, func() { ran = true })
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("a timer waiting asked for a frame")
	}
	d, ok := tt.NextTimer()
	if !ok || d != time.Second-16*time.Millisecond {
		t.Fatalf("NextTimer = %v, %v; want a second less the frame", d, ok)
	}
	// Advance(x) moves the clock on by x and a frame: 16 ms short of
	// the timer, then the frame after reaches it.
	tt.Advance(d - 32*time.Millisecond)
	if ran {
		t.Fatal("the timer ran early")
	}
	tt.Frame()
	if !ran || tt.Timers() != 0 {
		t.Errorf("the timer due did not run: ran %v, %d timers", ran, tt.Timers())
	}
}

// shownTexts returns the texts the window shows, in tree order, without
// the labels Texts lists with them.
func shownTexts(tt *Tester) []string {
	var out []string
	e := tt.e
	var walk func(nodeID)
	walk = func(id nodeID) {
		n := e.n(id)
		if n.flags&(flagHidden|flagExiting) != 0 {
			return
		}
		if n.kind == kindText {
			out = append(out, e.texts[id])
		}
		for c := n.first; c != 0; c = e.n(c).next {
			walk(c)
		}
	}
	walk(e.root)
	for _, l := range e.layers {
		walk(l.root)
	}
	return out
}

// Focus takes the field named by its placeholder, not the text label
// showing the same words first, and prefers a text input among matches.
func TestTesterFocusPrefersTextInput(t *testing.T) {
	v := NewSignal("")
	tt := NewTester(func() {
		Column().Children(func() {
			Text("Username")
			TextInput(v).Placeholder("Username")
		})
	}, 390, 400)
	if err := tt.Focus("Username"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Username") || tt.e.focused == 0 || tt.e.n(tt.e.focused).flags&flagTextInput == 0 {
		t.Error("Focus did not focus the text input")
	}

	tt2 := NewTester(func() {
		Column().Children(func() {
			Button("Search")
			TextInput(NewSignal("")).Placeholder("Search")
		})
	}, 390, 400)
	if err := tt2.Focus("Search"); err != nil {
		t.Fatal(err)
	}
	if tt2.e.focused == 0 || tt2.e.n(tt2.e.focused).flags&flagTextInput == 0 {
		t.Error("Focus chose a button over a text input")
	}
}

// Focus takes the first match that takes the focus when no match is a
// text input, skipping matches that take none.
func TestTesterFocusPicksFocusableMatch(t *testing.T) {
	tt := NewTester(func() {
		Column().Children(func() {
			Text("Sign in")
			Button("Sign in").OnClick(func() {})
		})
	}, 390, 400)
	if err := tt.Focus("Sign in"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Sign in") || tt.e.focused == 0 || tt.e.n(tt.e.focused).flags&flagFocusable == 0 {
		t.Error("Focus did not focus the button")
	}
}

// Focus picks a button named as its Router page's title, not the page
// that holds it.
func TestTesterFocusSkipsRouterPage(t *testing.T) {
	r := NewRouter("/signin")
	tt := NewTester(func() {
		r.View(func(rt *Route) {
			rt.Title("Sign in")
			Button("Sign in").OnClick(func() {})
		})
	}, 400, 300)
	if err := tt.Focus("Sign in"); err != nil {
		t.Fatal(err)
	}
	if f := tt.e.focused; f == 0 || tt.e.ext[f] == nil || tt.e.ext[f].role != RoleButton {
		t.Fatalf("Focus focused %v, not the button", f)
	}
	if !tt.Focused("Sign in") {
		t.Error("Focused does not report the button")
	}
}

// Focus fails with the existing errors when no match is shown, or when
// the matches take no focus.
func TestTesterFocusErrors(t *testing.T) {
	tt := NewTester(func() {
		Text("Username")
	}, 390, 400)
	if err := tt.Focus("Missing"); err == nil || !strings.Contains(err.Error(), `no element labeled "Missing"`) {
		t.Errorf("Focus unknown label: %v", err)
	}
	if err := tt.Focus("Username"); err == nil || !strings.Contains(err.Error(), `"Username" does not take the focus`) {
		t.Errorf("Focus label without a focus target: %v", err)
	}
}

// Click clicks a control named like a text in a focusable row, before or
// after it, and with or without the row taking the focus: the text's
// press goes to the row, not the control.
func TestTesterClickPrefersControlOverSameNamedText(t *testing.T) {
	for _, tc := range []struct {
		name      string
		focusable bool
		textFirst bool
	}{
		{"plain/text-first", false, true},
		{"plain/text-after", false, false},
		{"focusable/text-first", true, true},
		{"focusable/text-after", true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clicks := 0
			tt := NewTester(func() {
				col := Column()
				if tc.focusable {
					col.Focusable()
				}
				col.Children(func() {
					if tc.textFirst {
						Text("Ops Slack")
					}
					Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("Ops Slack").OnClick(func() { clicks++ })
					if !tc.textFirst {
						Text("Ops Slack")
					}
				})
			}, 390, 200)
			if err := tt.Click("Ops Slack"); err != nil {
				t.Fatal(err)
			}
			if clicks != 1 {
				t.Errorf("the switch got %d clicks, want 1", clicks)
			}
		})
	}
}

// Click reaches a control named like the Router page that holds it, and
// like a text in that page whose press the page takes.
func TestTesterClickSkipsRouterPage(t *testing.T) {
	t.Run("page like button", func(t *testing.T) {
		clicks := 0
		r := NewRouter("/signin")
		tt := NewTester(func() {
			r.View(func(rt *Route) {
				rt.Title("Sign in")
				Button("Sign in").OnClick(func() { clicks++ })
			})
		}, 400, 300)
		if err := tt.Click("Sign in"); err != nil {
			t.Fatal(err)
		}
		if clicks != 1 {
			t.Errorf("the button got %d clicks, want 1", clicks)
		}
	})
	t.Run("page like text and switch", func(t *testing.T) {
		clicks := 0
		r := NewRouter("/settings")
		tt := NewTester(func() {
			r.View(func(rt *Route) {
				rt.Title("Settings")
				Text("Ops Slack")
				Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("Ops Slack").OnClick(func() { clicks++ })
			})
		}, 400, 300)
		if err := tt.Click("Ops Slack"); err != nil {
			t.Fatal(err)
		}
		if clicks != 1 {
			t.Errorf("the switch got %d clicks, want 1", clicks)
		}
	})
}

// Click on a row with OnClick whose text names a switch clicks the
// switch, not the row around it.
func TestTesterClickRowHoldingItsControl(t *testing.T) {
	rows, switches := 0, 0
	tt := NewTester(func() {
		Row().Style(style.Width(200), style.Height(40)).OnClick(func() { rows++ }).Children(func() {
			Text("Wi-Fi")
			Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("Wi-Fi").OnClick(func() { switches++ })
		})
	}, 390, 200)
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	if rows != 0 || switches != 1 {
		t.Errorf("row got %d clicks and switch %d, want 0 and 1", rows, switches)
	}
}

// Click prefers a switch with OnClick to selectable text showing the
// same name.
func TestTesterClickPrefersOnClickToSelectableText(t *testing.T) {
	switches := 0
	tt := NewTester(func() {
		Column().Children(func() {
			Text("Wi-Fi").Selectable()
			Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("Wi-Fi").OnClick(func() { switches++ })
		})
	}, 390, 200)
	if err := tt.Click("Wi-Fi"); err != nil {
		t.Fatal(err)
	}
	if switches != 1 {
		t.Errorf("the switch got %d clicks, want 1", switches)
	}
}

// When a switch named like a text in a focusable column cannot be
// reached, Click reports it instead of clicking the column through the
// text.
func TestTesterClickUnreachableControlUnderFocusableText(t *testing.T) {
	t.Run("covered", func(t *testing.T) {
		clicks, cover := 0, 0
		tt := NewTester(func() {
			Column().Focusable().Children(func() {
				Text("Ops Slack")
				Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("Ops Slack").OnClick(func() { clicks++ })
				Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(20), style.Width(100), style.Height(60)).
					OnClick(func() { cover++ })
			})
		}, 300, 200)
		if err := tt.Click("Ops Slack"); err == nil {
			t.Error("Click on the covered switch returned nil")
		}
		if clicks != 0 || cover != 0 {
			t.Errorf("the rejected click reached switch %d times and cover %d", clicks, cover)
		}
	})
	t.Run("off-window", func(t *testing.T) {
		clicks := 0
		tt := NewTester(func() {
			Column().Focusable().Children(func() {
				Text("Ops Slack")
				Row().Style(style.Translate(1000, 0)).Children(func() {
					Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("Ops Slack").OnClick(func() { clicks++ })
				})
			})
		}, 300, 200)
		if err := tt.Click("Ops Slack"); err == nil {
			t.Error("Click on the switch off the window returned nil")
		}
		if clicks != 0 {
			t.Errorf("the rejected click reached the switch %d times", clicks)
		}
	})
}

// When a switch named like a plain text cannot be reached, Click still
// clicks the text when nothing else covers it, as before.
func TestTesterClickPlainTextBesideUnreachableControl(t *testing.T) {
	clicks, cover := 0, 0
	tt := NewTester(func() {
		Column().Children(func() {
			Text("Ops Slack")
			Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("Ops Slack").OnClick(func() { clicks++ })
			Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(20), style.Width(100), style.Height(60)).
				OnClick(func() { cover++ })
		})
	}, 300, 200)
	if err := tt.Click("Ops Slack"); err != nil {
		t.Errorf("Click on the plain text: %v", err)
	}
	if clicks != 0 || cover != 0 {
		t.Errorf("the click reached switch %d times and cover %d", clicks, cover)
	}
}

// A control that only has an interactive role, with no handler and no
// focus, cannot be clicked, even beside text of the same name or under a
// focusable ancestor.
func TestTesterClickRoleOnlyControlErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		build func()
	}{
		{"plain column", func() {
			Column().Children(func() {
				Text("Continue")
				Box().Style(style.Width(80), style.Height(30)).Role(RoleButton).Label("Continue")
			})
		}},
		{"focusable column", func() {
			Column().Focusable().Children(func() {
				Text("Continue")
				Box().Style(style.Width(80), style.Height(30)).Role(RoleButton).Label("Continue")
			})
		}},
		{"focusable column control alone", func() {
			Column().Focusable().Children(func() {
				Box().Style(style.Width(80), style.Height(30)).Role(RoleSwitch).Label("Continue")
			})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := NewTester(tc.build, 300, 200)
			if err := tt.Click("Continue"); err == nil || !strings.Contains(err.Error(), `no element labeled "Continue" handles clicks`) {
				t.Errorf("Click on a role-only control: %v", err)
			}
		})
	}
	t.Run("router page", func(t *testing.T) {
		r := NewRouter("/continue")
		tt := NewTester(func() {
			r.View(func(rt *Route) {
				rt.Title("Continue")
				Box().Style(style.Width(80), style.Height(30)).Role(RoleButton).Label("Continue")
			})
		}, 300, 200)
		if err := tt.Click("Continue"); err == nil || !strings.Contains(err.Error(), `no element labeled "Continue" handles clicks`) {
			t.Errorf("Click on a role-only control in a Router page: %v", err)
		}
	})
}

// Click in an overlay reaches its list row rather than a button on the
// page below with the same label, even though the row takes pointers and
// the button has OnClick.
func TestTesterClickOverlayRowBeatsButtonBelow(t *testing.T) {
	t.Run("list", func(t *testing.T) {
		sel := NewSignal("")
		clicks := 0
		tt := NewTester(func() {
			Button("Apple").Style(style.Position(style.Absolute), style.Left(240), style.Top(140)).
				OnClick(func() { clicks++ })
			Overlay(func() {
				List([]string{"Pear", "Apple"}, func(s string) string { return s }, func(s string, r ListRow) {
					Text(s)
				}).Select(sel).Style(style.Position(style.Absolute), style.Left(20), style.Top(20),
					style.Width(120), style.Height(120))
			})
		}, 400, 300)
		if err := tt.Click("Apple"); err != nil {
			t.Fatal(err)
		}
		if sel.Get() != "Apple" || clicks != 0 {
			t.Errorf("selected %q and the button got %d clicks, want the overlay row and 0", sel.Get(), clicks)
		}
	})
	t.Run("pointer box", func(t *testing.T) {
		clicks, boxes := 0, 0
		tt := NewTester(func() {
			Button("Apple").Style(style.Position(style.Absolute), style.Left(240), style.Top(140)).
				OnClick(func() { clicks++ })
			Overlay(func() {
				Box().Label("Apple").Style(style.Position(style.Absolute), style.Left(20), style.Top(20),
					style.Width(120), style.Height(120)).OnPointer(func(ev PointerEvent) {
					if ev.Kind == PointerPress {
						boxes++
					}
				})
			})
		}, 400, 300)
		if err := tt.Click("Apple"); err != nil {
			t.Fatal(err)
		}
		if boxes != 1 || clicks != 0 {
			t.Errorf("the overlay box got %d presses and the button %d clicks, want 1 and 0", boxes, clicks)
		}
	})
}

// An OnClick row is not held by a control inside it that cannot be
// clicked: disabled, selectable text, or zero-size.
func TestTesterClickRowIgnoresUnclickableInnerMatch(t *testing.T) {
	t.Run("disabled control", func(t *testing.T) {
		rows, switches := 0, 0
		tt := NewTester(func() {
			Row().Style(style.Width(200), style.Height(40)).OnClick(func() { rows++ }).Children(func() {
				Text("Wi-Fi")
				Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("Wi-Fi").
					Disabled(true).OnClick(func() { switches++ })
			})
		}, 390, 200)
		if err := tt.Click("Wi-Fi"); err != nil {
			t.Fatal(err)
		}
		if rows != 1 || switches != 0 {
			t.Errorf("row got %d clicks and disabled switch %d, want 1 and 0", rows, switches)
		}
	})
	t.Run("selectable text", func(t *testing.T) {
		rows := 0
		tt := NewTester(func() {
			Row().Label("Wi-Fi").Style(style.Width(300), style.Height(40)).
				OnClick(func() { rows++ }).Children(func() {
				Text("Wi-Fi").Selectable()
			})
		}, 400, 200)
		if err := tt.Click("Wi-Fi"); err != nil {
			t.Fatal(err)
		}
		if rows != 1 {
			t.Errorf("row got %d clicks, want 1", rows)
		}
	})
	t.Run("zero-size control", func(t *testing.T) {
		rows, boxes := 0, 0
		tt := NewTester(func() {
			Row().Label("Wi-Fi").Style(style.Width(300), style.Height(40)).
				OnClick(func() { rows++ }).Children(func() {
				Box().Label("Wi-Fi").Style(style.Width(0), style.Height(0)).OnClick(func() { boxes++ })
			})
		}, 400, 200)
		if err := tt.Click("Wi-Fi"); err != nil {
			t.Fatal(err)
		}
		if rows != 1 || boxes != 0 {
			t.Errorf("row got %d clicks and zero-size box %d, want 1 and 0", rows, boxes)
		}
	})
}

// An unreachable control does not yield to a reachable focus-only match
// of the same name: Click reports the miss instead.
func TestTesterClickUnreachableControlNotFocusOnlyMatch(t *testing.T) {
	switches, covers := 0, 0
	tt := NewTester(func() {
		Box().Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Width(50), style.Height(30)).
			Role(RoleSwitch).Label("Ops Slack").OnClick(func() { switches++ })
		Box().Style(style.Position(style.Absolute), style.Left(100), style.Top(0), style.Width(50), style.Height(30)).
			Focusable().Label("Ops Slack")
		Box().Style(style.Position(style.Absolute), style.Left(-5), style.Top(-5), style.Width(60), style.Height(40)).
			OnClick(func() { covers++ })
	}, 300, 200)
	if err := tt.Click("Ops Slack"); err == nil {
		t.Error("Click on the covered switch returned nil")
	}
	if switches != 0 || covers != 0 {
		t.Errorf("the rejected click reached switch %d times and cover %d", switches, covers)
	}
}

// A static list item with no handler is still clicked as content, not
// reported as a control that handles no clicks.
func TestTesterClickStaticListItem(t *testing.T) {
	tt := NewTester(func() {
		Column().Children(func() {
			Row().Role(RoleListItem).Label("Inbox").Children(func() {
				Text("Inbox")
			})
		})
	}, 300, 200)
	if err := tt.Click("Inbox"); err != nil {
		t.Errorf("Click on a list item: %v", err)
	}
	if err := tt.RightClick("Inbox"); err != nil {
		t.Errorf("RightClick on a list item: %v", err)
	}
}

// Click still clicks a lone text under a focusable ancestor: it takes no
// click handler, but nothing else handles the press.
func TestTesterClickLoneTextInFocusableColumn(t *testing.T) {
	tt := NewTester(func() {
		Column().Focusable().Children(func() {
			Text("Ops Slack")
		})
	}, 390, 200)
	if err := tt.Click("Ops Slack"); err != nil {
		t.Errorf("Click on the lone text: %v", err)
	}
}

// Click ranks a web view taking the press with the handlers in its layer
// and Find's order: an earlier same-named button still gets the click,
// rather than a later box holding a web view.
func TestTesterClickWebViewRankedInFindOrder(t *testing.T) {
	page := newTestWebView()
	for _, tc := range []struct {
		name         string
		webViewFirst bool
		wantClicks   int
	}{
		{"button before web view", false, 1},
		{"web view before button", true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clicks := 0
			tt := NewTester(func() {
				Column().Children(func() {
					button := func() {
						Button("Preview").Style(style.Height(32)).OnClick(func() { clicks++ })
					}
					view := func() {
						Box().Label("Preview").Style(style.Width(200), style.Height(100)).Children(func() {
							WebView(page).Style(style.Width(style.Fill), style.Height(style.Fill))
						})
					}
					if tc.webViewFirst {
						view()
						button()
					} else {
						button()
						view()
					}
				})
			}, 300, 200)
			if err := tt.Click("Preview"); err != nil {
				t.Fatal(err)
			}
			if clicks != tc.wantClicks {
				t.Errorf("the button got %d clicks, want %d", clicks, tc.wantClicks)
			}
		})
	}
}

// Within a layer, a later control with OnClick does not beat an earlier
// handler of another kind, as a list row or a field: Find's order holds.
func TestTesterClickEarlierHandlerBeforeSameNamedButton(t *testing.T) {
	t.Run("list row", func(t *testing.T) {
		sel := NewSignal("")
		clicks := 0
		tt := NewTester(func() {
			Column().Children(func() {
				List([]string{"Inbox", "Settings"}, func(s string) string { return s }, func(s string, r ListRow) {
					Text(s)
				}).Select(sel).Style(style.Width(200), style.Height(120))
				Button("Settings").OnClick(func() { clicks++ })
			})
		}, 300, 200)
		if err := tt.Click("Settings"); err != nil {
			t.Fatal(err)
		}
		if sel.Get() != "Settings" || clicks != 0 {
			t.Errorf("selected %q and the button got %d clicks, want the list row and 0", sel.Get(), clicks)
		}
	})
	t.Run("text field", func(t *testing.T) {
		value := NewSignal("")
		clicks := 0
		tt := NewTester(func() {
			Column().Children(func() {
				TextInput(value).Label("Search").Style(style.Width(200), style.Height(32))
				Button("Search").OnClick(func() { clicks++ })
			})
		}, 300, 200)
		if err := tt.Click("Search"); err != nil {
			t.Fatal(err)
		}
		if !tt.Focused("Search") || clicks != 0 {
			t.Errorf("focused=%v and the button got %d clicks, want the field and 0", tt.Focused("Search"), clicks)
		}
	})
}

// RightClick does not inherit Click's newer errors: it still reaches a
// role-only control, and focusable text beside a role-only control or a
// handler off the window.
func TestTesterRightClickIgnoresClickRankingErrors(t *testing.T) {
	t.Run("role-only control", func(t *testing.T) {
		tt := NewTester(func() {
			Box().Style(style.Width(50), style.Height(30)).Role(RoleButton).Label("A")
		}, 300, 200)
		if err := tt.RightClick("A"); err != nil {
			t.Errorf("RightClick on a role-only control: %v", err)
		}
	})
	t.Run("focusable text beside role-only control", func(t *testing.T) {
		tt := NewTester(func() {
			Column().Focusable().Children(func() {
				Text("A")
				Box().Style(style.Width(50), style.Height(30)).Role(RoleTreeItem).Label("A")
			})
		}, 300, 200)
		if err := tt.RightClick("A"); err != nil {
			t.Errorf("RightClick on focusable text beside a role-only control: %v", err)
		}
	})
	t.Run("focusable text beside off-window handler", func(t *testing.T) {
		clicks := 0
		tt := NewTester(func() {
			Column().Focusable().Children(func() {
				Text("A")
				Row().Style(style.Translate(1000, 0)).Children(func() {
					Box().Style(style.Width(50), style.Height(30)).Role(RoleSwitch).Label("A").OnClick(func() { clicks++ })
				})
			})
		}, 300, 200)
		if err := tt.RightClick("A"); err != nil {
			t.Errorf("RightClick on focusable text beside an off-window handler: %v", err)
		}
		if clicks != 0 {
			t.Errorf("RightClick clicked the off-window handler %d times", clicks)
		}
	})
}

// A Selectable element with its own handler is a real handler, not
// selection-only, so it keeps its place before a same-named button.
func TestTesterClickSelectableWithOwnHandlerKeepsFindOrder(t *testing.T) {
	for _, tc := range []struct {
		name  string
		first func(*int) Element
	}{
		{"box OnPointer", func(presses *int) Element {
			return Box().Style(style.Width(50), style.Height(30)).Label("A").Selectable().
				OnPointer(func(ev PointerEvent) {
					if ev.Kind == PointerPress {
						*presses++
					}
				})
		}},
		{"box OnPress", func(presses *int) Element {
			return Box().Style(style.Width(50), style.Height(30)).Label("A").Selectable().
				OnPress(func(down bool) {
					if down {
						*presses++
					}
				})
		}},
		{"text OnPointer", func(presses *int) Element {
			return Text("A").Selectable().OnPointer(func(ev PointerEvent) {
				if ev.Kind == PointerPress {
					*presses++
				}
			})
		}},
		{"text OnPress", func(presses *int) Element {
			return Text("A").Selectable().OnPress(func(down bool) {
				if down {
					*presses++
				}
			})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			presses, clicks := 0, 0
			tt := NewTester(func() {
				Column().Children(func() {
					tc.first(&presses)
					Button("A").OnClick(func() { clicks++ })
				})
			}, 300, 200)
			if err := tt.Click("A"); err != nil {
				t.Fatal(err)
			}
			if presses != 1 || clicks != 0 {
				t.Errorf("the first element got %d presses and the button got %d clicks, want 1 and 0", presses, clicks)
			}
		})
	}
}

// A Selectable container whose widget is another's, as a List's, is
// still selection-only: a same-named button takes the click.
func TestTesterClickSelectableListYieldsToButton(t *testing.T) {
	clicks := 0
	tt := NewTester(func() {
		Column().Children(func() {
			List([]string{"A"}, func(s string) string { return s }, func(s string, r ListRow) {
				Text(s)
			}).Selectable().Style(style.Width(200), style.Height(120))
			Button("A").OnClick(func() { clicks++ })
		})
	}, 300, 200)
	if err := tt.Click("A"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("the button got %d clicks, want 1", clicks)
	}
}

// Selectable text in an overlay does not beat a real button on the page
// below: selection-only matches come after handlers in every layer.
func TestTesterClickButtonBeforeSelectableOverlayText(t *testing.T) {
	clicks := 0
	tt := NewTester(func() {
		Button("A").Style(style.Position(style.Absolute), style.Left(240), style.Top(140)).
			OnClick(func() { clicks++ })
		Overlay(func() {
			Text("A").Selectable().Style(style.Position(style.Absolute), style.Left(20), style.Top(20))
		})
	}, 400, 300)
	if err := tt.Click("A"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("the button got %d clicks, want 1", clicks)
	}
}
