package generator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// rejectNativeWebGeneration rejects generation that writes the framework's
// web adapters or web-layout source files in a native project. Migrations are
// not web-specific and stay scaffoldable.
func rejectNativeWebGeneration(directory, operation string) error {
	native, err := isNativeProject(directory)
	if err != nil {
		return err
	}
	if !native {
		return nil
	}
	return fmt.Errorf("%s is for framework web projects, but this is a native project (it has mygo.json): write direct Go services and views instead, use framework make feature NAME for a native model, store, view and migration, and run go tool mygo generate for locale catalogs", operation)
}

// isNativeProject reports whether directory is a native starter, which has
// mygo.json and no web frontend; the CLI uses the same marker to skip web
// adapter generation.
func isNativeProject(directory string) (bool, error) {
	_, err := os.Stat(filepath.Join(directory, "mygo.json"))
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("inspect MyGo configuration: %w", err)
	}
	return true, nil
}

func renderNativeFeatureFiles(directory string, data featureData) ([]generatedFile, error) {
	migrationPath, err := nextMigrationPath(directory, "create_"+data.Snake+"_records")
	if err != nil {
		return nil, err
	}
	data.Var = strings.ToLower(data.Name[:1]) + data.Name[1:]
	data.Title = titleFromSnake(data.Snake)
	templates := []struct {
		path   string
		source string
	}{
		{path: data.Snake + ".go", source: nativeFeatureTemplate},
		{path: data.Snake + "_test.go", source: nativeFeatureTestTemplate},
	}
	files := make([]generatedFile, 0, len(templates)+1)
	for _, item := range templates {
		content, renderErr := renderGo(item.source, data)
		if renderErr != nil {
			return nil, fmt.Errorf("render feature file %s: %w", item.path, renderErr)
		}
		files = append(files, generatedFile{path: item.path, content: content})
	}
	migration, err := renderText(featureMigrationTemplate, data)
	if err != nil {
		return nil, fmt.Errorf("render feature migration: %w", err)
	}
	return append(files, generatedFile{path: migrationPath, content: migration}), nil
}

const nativeFeatureTemplate = `package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/auron-labs/mygo/onevra/components"
	"github.com/auron-labs/mygo/style"
	"github.com/auron-labs/mygo/ui"
	"gorm.io/gorm"
)

// {{.Name}} is one stored record.
type {{.Name}} struct {
	ID        uint      ` + "`gorm:\"primaryKey\"`" + `
	Name      string    ` + "`gorm:\"not null\"`" + `
	CreatedAt time.Time ` + "`gorm:\"not null\"`" + `
}

// TableName keeps the model aligned with its migration.
func ({{.Name}}) TableName() string { return "{{.Table}}" }

// {{.Name}}Store persists {{.Name}} records.
type {{.Name}}Store struct {
	database *gorm.DB
}

func new{{.Name}}Store(database *gorm.DB) *{{.Name}}Store {
	return &{{.Name}}Store{database: database}
}

// Create stores one record with a trimmed, non-empty name.
func (s *{{.Name}}Store) Create(ctx context.Context, name string) ({{.Name}}, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return {{.Name}}{}, errors.New("name is required")
	}
	record := {{.Name}}{Name: name}
	if err := s.database.WithContext(ctx).Create(&record).Error; err != nil {
		return {{.Name}}{}, fmt.Errorf("insert {{.Snake}}: %w", err)
	}
	return record, nil
}

// List returns the records in creation order.
func (s *{{.Name}}Store) List(ctx context.Context) ([]{{.Name}}, error) {
	var records []{{.Name}}
	if err := s.database.WithContext(ctx).Order("id").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("list {{.Snake}}: %w", err)
	}
	return records, nil
}

// {{.Var}}View is the state of the {{.Name}} list, as signals the view binds to.
// The store is used from the actions that button callbacks run.
type {{.Var}}View struct {
	store   *{{.Name}}Store
	records *ui.Signal[[]{{.Name}}]
	draft   *ui.Signal[string]
	err     *ui.Signal[string]
}

func new{{.Name}}View(store *{{.Name}}Store) *{{.Var}}View {
	return &{{.Var}}View{
		store:   store,
		records: ui.NewSignalFunc([]{{.Name}}(nil), slices.Equal),
		draft:   ui.NewSignal(""),
		err:     ui.NewSignal(""),
	}
}

// load replaces the records with the stored ones.
func (v *{{.Var}}View) load(ctx context.Context) error {
	records, err := v.store.List(ctx)
	if err != nil {
		return err
	}
	v.records.Set(records)
	return nil
}

func (v *{{.Var}}View) add() {
	ctx := context.Background()
	if _, err := v.store.Create(ctx, v.draft.Peek()); err != nil {
		log.Printf("add {{.Snake}}: %v", err)
		v.err.Set("Could not add that. Enter a name and try again.")
		return
	}
	if err := v.load(ctx); err != nil {
		log.Printf("reload {{.Snake}}: %v", err)
		v.err.Set("Could not refresh the list.")
		return
	}
	v.draft.Set("")
	v.err.Set("")
}

func (v *{{.Var}}View) view() {
	ui.Column().Style(style.Width(style.Fill), style.Padding(24), style.Gap(12)).Children(func() {
		components.Text("{{.Title}}").Style(style.FontSize(22), style.FontWeight(style.Bold))
		components.TextBox(v.draft, components.TextBoxOptions{}).Label("New {{.Title}} name")
		components.Button("Add", components.ButtonPrimary).OnClick(v.add)
		ui.Show(func() bool { return v.err.Get() != "" }, func() { ui.Text(v.err) })
		ui.Show(func() bool { return len(v.records.Get()) == 0 }, func() { components.Text("Nothing here yet.") })
		ui.For[{{.Name}}, uint](v.records, func(record {{.Name}}) uint { return record.ID }, func(record {{.Name}}) {
			components.Text(record.Name)
		})
	})
}
`

const nativeFeatureTestTemplate = `package main

import (
	"{{.ModulePath}}/database/migrations"
	"path/filepath"
	"testing"

	"{{.FrameworkModule}}/database"

	"github.com/auron-labs/mygo/onevra/theme"
	"github.com/auron-labs/mygo/ui"
)

func open{{.Name}}TestStore(t *testing.T) *{{.Name}}Store {
	t.Helper()
	db, err := database.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"), migrations.FS())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return new{{.Name}}Store(db.GORM)
}

func Test{{.Name}}StoreCreatesAndListsInOrder(t *testing.T) {
	store := open{{.Name}}TestStore(t)
	for _, name := range []string{"  first ", "second"} {
		created, err := store.Create(t.Context(), name)
		if err != nil || created.ID == 0 {
			t.Fatalf("Create(%q) = %+v, %v", name, created, err)
		}
	}
	records, err := store.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].Name != "first" || records[1].Name != "second" {
		t.Fatalf("records = %+v", records)
	}
	if _, err := store.Create(t.Context(), "   "); err == nil {
		t.Fatal("a blank name was stored")
	}
}

func Test{{.Name}}ViewAddsARecord(t *testing.T) {
	v := new{{.Name}}View(open{{.Name}}TestStore(t))
	v.draft.Set("Example")
	tt := ui.NewTester(func() { theme.Apply(); v.view() }, 640, 480)
	tt.Frame()
	if err := tt.Click("Add"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Example") || v.draft.Peek() != "" {
		t.Fatalf("view = %q, draft = %q", tt.Texts(), v.draft.Peek())
	}
}
`
