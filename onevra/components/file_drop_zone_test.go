package components

import (
	"slices"
	"testing"

	s "github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
)

func TestFileDropZoneFiltersDroppedFiles(t *testing.T) {
	var dropped, rejected [][]string
	tt := ui.NewTester(func() {
		FileDropZone(FileDropZoneOptions{
			Extensions: []string{".png", ".jpg"},
			OnDrop:     func(p []string) { dropped = append(dropped, p) },
			OnReject:   func(p []string) { rejected = append(rejected, p) },
		}).Style(s.Width(300), s.Height(200))
	}, 300, 200)
	at := ui.Point{X: 150, Y: 100}

	if !tt.DropFiles(at, "/a/one.PNG", "/a/two.txt", "/a/three.jpg") {
		t.Fatal("zone did not take the files")
	}
	if len(dropped) != 1 || !slices.Equal(dropped[0], []string{"/a/one.PNG", "/a/three.jpg"}) {
		t.Errorf("dropped %v", dropped)
	}
	if len(rejected) != 1 || !slices.Equal(rejected[0], []string{"/a/two.txt"}) {
		t.Errorf("rejected %v", rejected)
	}

	dropped, rejected = nil, nil
	tt.DropFiles(at, "/a/notes.txt")
	if len(dropped) != 0 || len(rejected) != 1 {
		t.Errorf("all filtered out: dropped %v, rejected %v", dropped, rejected)
	}
	if u := tt.Untracked(); len(u) != 0 {
		t.Errorf("untracked reads: %v", u)
	}
}

func TestFileDropZoneTakesAnyFileWithoutExtensions(t *testing.T) {
	var got []string
	tt := ui.NewTester(func() {
		FileDropZone(FileDropZoneOptions{OnDrop: func(p []string) { got = p }}).Style(s.Width(300), s.Height(200))
	}, 300, 200)
	tt.DropFiles(ui.Point{X: 150, Y: 100}, "/a/x", "/a/y.bin")
	if !slices.Equal(got, []string{"/a/x", "/a/y.bin"}) {
		t.Errorf("dropped %v", got)
	}
}

func TestFileDropZoneDisabledIgnoresInput(t *testing.T) {
	dropped, browsed := false, false
	tt := ui.NewTester(func() {
		FileDropZone(FileDropZoneOptions{
			Title:    "Drop here",
			Disabled: true,
			OnDrop:   func([]string) { dropped = true },
			OnBrowse: func() { browsed = true },
		}).Style(s.Width(300), s.Height(200))
	}, 300, 200)
	tt.DropFiles(ui.Point{X: 150, Y: 100}, "/a/x.png")
	_ = tt.Click("Drop here")
	if dropped || browsed {
		t.Errorf("disabled zone reacted: dropped=%v browsed=%v", dropped, browsed)
	}
}

func TestFileDropZoneBrowse(t *testing.T) {
	browsed := 0
	tt := ui.NewTester(func() {
		FileDropZone(FileDropZoneOptions{Title: "Add images", OnBrowse: func() { browsed++ }})
	}, 300, 200)
	if err := tt.Click("Add images"); err != nil {
		t.Fatal(err)
	}
	if browsed != 1 {
		t.Fatalf("click browsed %d times", browsed)
	}
	if err := tt.Focus("Add images"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeySpace)
	if browsed != 3 {
		t.Errorf("Enter and Space browsed %d times in all", browsed)
	}
}

func TestFileDropZoneHintNeedsBrowse(t *testing.T) {
	var title, hint string
	with := ui.NewTester(func() {
		title, hint = localized().DropFiles, localized().BrowseFiles
		FileDropZone(FileDropZoneOptions{OnBrowse: func() {}})
	}, 300, 200)
	without := ui.NewTester(func() { FileDropZone(FileDropZoneOptions{}) }, 300, 200)
	if !with.HasText(hint) || !with.HasText(title) {
		t.Error("default texts missing with OnBrowse")
	}
	if without.HasText(hint) || !without.HasText(title) {
		t.Error("hint shown without OnBrowse, or title missing")
	}
}

func TestFileDropZoneChildrenTakeDrops(t *testing.T) {
	var got []string
	tt := ui.NewTester(func() {
		FileDropZone(FileDropZoneOptions{
			OnDrop:   func(p []string) { got = p },
			Children: func() { Text("Pane content") },
		}).Style(s.Width(300), s.Height(200))
	}, 300, 200)
	if !tt.HasText("Pane content") {
		t.Error("custom content should replace the default texts")
	}
	tt.DropFiles(ui.Point{X: 20, Y: 150}, "/a/x.png")
	if !slices.Equal(got, []string{"/a/x.png"}) {
		t.Errorf("dropped %v", got)
	}
}
