package uimigrate

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"io/fs"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOnevraSignalPointerTODOs(t *testing.T) {
	t.Parallel()
	const source = `package p

import (
	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/onevra/components/chat"
	"github.com/auron-labs/mygo/ui"
)

func view(c *ui.Context) {
	on := false
	draft := ""
	components.Switch(c, &on, "x")
	components.Checkbox(&on, "already without the context")
	components.Switch(c.Key("settings"), &on, "keyed")
	chat.Composer(c, &draft, chat.ComposerOptions{})
}
`
	got, err := File("view.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	text := string(got.Source)
	for _, want := range []string{
		"// TODO(mygo 1.0): Switch takes a *ui.Signal[T] in 1.0, not a pointer: keep on in a signal and pass it",
		"// TODO(mygo 1.0): Checkbox takes a *ui.Signal[T] in 1.0, not a pointer: keep on in a signal and pass it",
		"// TODO(mygo 1.0): Composer takes a *ui.Signal[T] in 1.0, not a pointer: keep draft in a signal and pass it",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	if !strings.Contains(text, "components.Switch(&on, \"x\")") {
		t.Errorf("the old context argument was not removed:\n%s", text)
	}

	again, err := File("view.go", got.Source)
	if err != nil {
		t.Fatal(err)
	}
	if count := bytes.Count(again.Source, []byte("Switch takes a *ui.Signal[T]")); count != 2 {
		t.Errorf("second migration wrote %d Switch TODOs, want the original two:\n%s", count, again.Source)
	}
}

func TestOnevraSignalPointerTODOsNegative(t *testing.T) {
	t.Parallel()
	const source = `package p

import (
	"github.com/auron-labs/mygo/onevra/components"
	other "example.com/other"
	"github.com/auron-labs/mygo/ui"
)

func view(c *ui.Context) {
	on := false
	components.Unknown(&on)
	components.Switch(c, &struct{ on bool }{}, "x")
	other.Switch(c, &on, "x")
}
`
	got, err := File("view.go", []byte(source))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got.Source), "*ui.Signal[T]") {
		t.Errorf("unexpected Onevra signal TODO:\n%s", got.Source)
	}
}

// TestOnevraSignalParams keeps the migration's data table complete without
// importing Onevra (which would invert the repository's dependency order).
func TestOnevraSignalParams(t *testing.T) {
	t.Parallel()
	root := filepath.Join("..", "..", "onevra")
	got := map[string][]int{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		pkg := onevraPath
		if rel != "." {
			pkg += "/" + filepath.ToSlash(rel)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil || !fn.Name.IsExported() {
				continue
			}
			position := 0
			for _, field := range fn.Type.Params.List {
				count := len(field.Names)
				if count == 0 {
					count = 1
				}
				var typeText bytes.Buffer
				if err := printer.Fprint(&typeText, fset, field.Type); err != nil {
					return err
				}
				if strings.HasPrefix(typeText.String(), "*ui.Signal[") {
					key := pkg + "." + fn.Name.Name
					for i := 0; i < count; i++ {
						got[key] = append(got[key], position+i)
					}
				}
				position += count
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, onevraSignalParams) {
		for key, positions := range got {
			if !reflect.DeepEqual(positions, onevraSignalParams[key]) {
				t.Errorf("%s signal parameters %v, table has %v", key, positions, onevraSignalParams[key])
			}
		}
		for key, positions := range onevraSignalParams {
			if _, ok := got[key]; !ok {
				t.Errorf("table has stale %s %v", key, positions)
			}
		}
	}
}
