package components

import (
	"slices"
	"testing"
	"time"

	"github.com/auron-labs/mygo/ui"
)

func TestCatalogFollowsWindowLanguage(t *testing.T) {
	day := ui.NewSignal(time.Date(2026, 10, 9, 12, 30, 0, 0, time.UTC))
	count := ui.NewSignal(0.0)
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			Calendar(day)
			NumberInput(count, 0, 10, 1).Label("数量")
		})
	}, 500, 500)
	tt.SetLocale("zh-Hans")
	for _, want := range []string{"2026年10月", "今天", "一", "下个月", "增加数量"} {
		if _, ok := tt.Find(want); !ok && !tt.HasText(want) {
			t.Errorf("zh-Hans: missing %q in %q", want, tt.Texts())
		}
	}
	tt.SetLocale("en")
	if _, ok := tt.Find("Next month"); !ok || !tt.HasText("October 2026") {
		t.Fatalf("en: %q", tt.Texts())
	}
}

func TestLocalizedWidgetsBuildWithoutUntrackedReads(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Children(func() {
			TagInput(ui.NewSignalFunc([]string{"a"}, slices.Equal))
			NumberInput(ui.NewSignal(1.0), 0, 10, 1)
			TimePicker(ui.NewSignal(time.Now()))
			Calendar(ui.NewSignal(time.Now()))
			Settings(&SettingsState{}, settingsFixture(), SettingsOptions{})
		})
	}, 600, 600)
	if u := tt.Untracked(); len(u) > 0 {
		t.Fatalf("untracked reads while building: %v", u)
	}
}
