package uimigrate

import (
	"slices"
	"testing"
)

func TestLegacyImports(t *testing.T) {
	t.Parallel()
	sources := map[string][]byte{
		"old.go": []byte(`package p

import (
	"github.com/egoist/mygo/ui"
	"github.com/oneo-me/onevra/source/components"
	framework "github.com/auron-labs/mygo-framework/framework"
)

var _, _, _ = ui.Box, components.Switch, framework.Version
`),
		"text.go": []byte(`package p

// import "github.com/egoist/mygo/ui"
const s = "github.com/auron-labs/mygo-framework"
`),
		"current.go": []byte(`package p

import "github.com/auron-labs/mygo/ui"

var _ = ui.Box
`),
	}
	got, err := LegacyImports(sources)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"github.com/auron-labs/mygo-framework/framework",
		"github.com/egoist/mygo/ui",
		"github.com/oneo-me/onevra/source/components",
	}
	if paths := LegacyImportPaths(got); !slices.Equal(paths, want) {
		t.Fatalf("paths = %v, want %v", paths, want)
	}
	for path, files := range got {
		if !slices.Equal(files, []string{"old.go"}) {
			t.Errorf("%s files = %v", path, files)
		}
	}
}
