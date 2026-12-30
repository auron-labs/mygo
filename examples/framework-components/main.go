// Framework Components shows Onevra components at work together: a list whose
// selection brings up a bulk action bar, deletions that can be undone while a
// toast counts down, an activity timeline of what was done, and a tour of the
// window.
//
//	go run ./examples/framework-components
package main

import (
	"fmt"
	"log"
	"slices"
	"strconv"
	"time"

	"github.com/auron-labs/mygo"
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/icons/lucide"
	"github.com/auron-labs/mygo/onevra/shells/plain"
	"github.com/auron-labs/mygo/onevra/theme"
	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

const appName = "Framework Components"

type document struct {
	id           int
	name, folder string
}

var folders = []string{"Clients", "Finance", "Archive"}

// screen is the window's state. now tells the time, which a test sets.
type screen struct {
	now       func() time.Time
	documents *ui.Signal[[]document]
	selection *ui.Set[any]
	activity  *ui.Signal[[]components.TimelineEvent]
	touring   *ui.Signal[bool]
	tour      struct{ list, activity, help ui.Element }
}

func newScreen(now func() time.Time) *screen {
	sc := &screen{now: now, selection: ui.NewSet[any](), touring: ui.NewSignal(false)}
	var docs []document
	for i, name := range []string{"Quarterly report", "Studio lease", "Brand guidelines", "Invoice 0042", "Interview notes", "Launch plan", "Travel policy", "Supplier contract"} {
		docs = append(docs, document{id: i + 1, name: name, folder: folders[i%2]})
	}
	sc.documents = ui.NewSignalFunc(docs, nil)
	start := now()
	sc.activity = ui.NewSignalFunc([]components.TimelineEvent{
		{ID: "import", At: start.Add(-26 * time.Hour), Title: "Imported 8 documents", Description: "From the shared drive", Icon: lucide.Upload(), Tone: components.BadgeAccent,
			Detail: documentNames(docs)},
		{ID: "created", At: start.Add(-75 * time.Hour), Title: "Workspace created", Description: "By Ana"},
	}, nil)
	return sc
}

// documentNames builds an event's detail: the documents it was about.
func documentNames(docs []document) func() {
	return func() {
		for _, d := range docs {
			components.Text(d.name).Style(s.TextColor(s.Palette.TextMuted))
		}
	}
}

func (sc *screen) record(event components.TimelineEvent) {
	list := sc.activity.Peek()
	event.ID, event.At = "event-"+strconv.Itoa(len(list)), sc.now()
	sc.activity.Set(slices.Insert(slices.Clone(list), 0, event))
}

func (sc *screen) selected(d document) bool { return sc.selection.PeekHas(d.id) }

func plural(n int) string {
	if n == 1 {
		return "1 document"
	}
	return fmt.Sprintf("%d documents", n)
}

func (sc *screen) moveSelected(folder string) {
	docs := slices.Clone(sc.documents.Peek())
	var moved []document
	for i, d := range docs {
		if sc.selected(d) {
			docs[i].folder = folder
			moved = append(moved, d)
		}
	}
	sc.documents.Set(docs)
	sc.selection.Clear()
	sc.record(components.TimelineEvent{Title: "Moved " + plural(len(moved)), Description: "To " + folder, Icon: lucide.Folder(), Detail: documentNames(moved)})
}

func (sc *screen) deleteSelected() {
	before := sc.documents.Peek()
	var kept, deleted []document
	for _, d := range before {
		if sc.selected(d) {
			deleted = append(deleted, d)
		} else {
			kept = append(kept, d)
		}
	}
	sc.documents.Set(kept)
	sc.selection.Clear()
	sc.record(components.TimelineEvent{Title: "Deleted " + plural(len(deleted)), Icon: lucide.Trash(), Tone: components.BadgeDanger, Detail: documentNames(deleted)})
	ui.Current().AddToast(ui.Toast{
		Title: "Deleted " + plural(len(deleted)), Timeout: 8 * time.Second, Action: "Undo",
		OnAction: func() {
			docs := append(slices.Clone(sc.documents.Peek()), deleted...)
			slices.SortFunc(docs, func(a, b document) int { return a.id - b.id })
			sc.documents.Set(docs)
			sc.record(components.TimelineEvent{Title: "Restored " + plural(len(deleted)), Icon: lucide.Undo2(), Tone: components.BadgeSuccess, Detail: documentNames(deleted)})
		},
	})
}

func (sc *screen) view() {
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			components.Text("Documents").Style(s.FontSize(20), s.FontWeight(s.Bold), s.Grow(1))
			components.Button("Take the tour", components.ButtonSecondary).OnClick(func() { sc.touring.Set(true) }).Ref(&sc.tour.help)
		})
		ui.Row().Style(s.Grow(1), s.MinHeight(0), s.Align(s.Stretch), s.Gap(20)).Children(func() {
			ui.Column().Style(s.Position(s.Relative), s.Grow(1), s.Basis(0), s.MinWidth(0)).Children(sc.list).Ref(&sc.tour.list)
			ui.ScrollView().Style(s.Width(320), s.NoShrink(true)).Children(func() {
				components.ActivityTimeline(sc.activity, components.ActivityTimelineOptions{Label: "Activity", Now: sc.now})
			}).Ref(&sc.tour.activity)
		})
	})
	components.CoachMarks(sc.touring, []components.CoachStep{
		{Target: func() ui.Element { return sc.tour.list }, Title: "Choose documents", Text: "Click one, or hold Shift or Ctrl to choose several. What you can do with them shows at the bottom.", Side: ui.SideRight},
		{Target: func() ui.Element { return sc.tour.activity }, Title: "See what happened", Text: "Open an event to see its documents.", Side: ui.SideLeft},
		{Target: func() ui.Element { return sc.tour.help }, Title: "Come back any time", Text: "The tour is always here."},
	}, components.CoachMarksOptions{})
}

func (sc *screen) list() {
	at := func(i int) document { return sc.documents.Peek()[i] }
	count := func() int { return len(sc.documents.Get()) }
	components.List(&components.ListState{
		Selection: sc.selection,
		Key:       func(i int) any { return at(i).id },
		Label:     func(i int) string { return at(i).name },
	}, count, func(i int) {
		id := at(i).id
		folder := func() string {
			for _, d := range sc.documents.Get() {
				if d.id == id {
					return d.folder
				}
			}
			return ""
		}
		ui.Row().Style(s.Padding(8, 10), s.Gap(8), s.Align(s.Center)).Children(func() {
			components.Icon(lucide.FileText).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.TextMuted))
			ui.Text(at(i).name).Style(s.Grow(1), s.SingleLine(true))
			components.Badge(folder)
		})
	}).Style(s.Grow(1), s.MinHeight(0), s.Padding(0, 0, 64)).Label("Documents")
	components.BulkActionBar(sc.selection.Len, components.BulkActionBarOptions{
		Floating: true,
		Total:    count,
		OnClear:  func() { sc.selection.Clear() },
		OnSelectAll: func() {
			for _, d := range sc.documents.Peek() {
				sc.selection.Add(d.id)
			}
		},
		Actions: []components.BulkAction{
			{Label: "Move", Icon: lucide.Folder(), Menu: func(m *components.Menu) {
				for _, folder := range folders {
					m.Item(folder).OnClick(func() { sc.moveSelected(folder) })
				}
			}},
			{Label: "Delete", Icon: lucide.Trash(), Destructive: true, Run: sc.deleteSelected},
		},
	})
}

func main() {
	sc := newScreen(time.Now)
	mygo.App.SetName(appName)
	mygo.App.WhenReady(func() {
		shell := plain.NewShell(plain.ShellOptions{
			Title: appName, Width: 960, Height: 640, MinWidth: 720, MinHeight: 420,
			Theme: theme.Onevra, Content: sc.view, Toasts: components.ToastOptions{Countdown: true}, Hidden: true,
		})
		win := shell.Window()
		win.OnClosed(func() { mygo.App.Quit() })
		win.OnReadyToShow(win.Show)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
