package flow

import (
	"encoding/json"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
)

// sheet is a flow's screenshots, in the contact sheet of its device.
type sheet struct {
	// dir is the device's and flow the flow's directory under it.
	dir, flow string
	run       sheetFlow
}

// sheetFlow is what flow.json holds of a flow's last run, from which the
// device's index.html is written, the flows of other test binaries included.
type sheetFlow struct {
	Name   string      `json:"name"`
	Device string      `json:"device"`
	Passed bool        `json:"passed"`
	Steps  []sheetStep `json:"steps"`
}

type sheetStep struct {
	Name string `json:"name"`
	File string `json:"file"`
}

// sheets guards the index, which parallel flows rewrite.
var sheets sync.Mutex

func newSheet(output, device, name string) (*sheet, error) {
	s := &sheet{dir: filepath.Join(output, slug(device)), flow: slug(name), run: sheetFlow{Name: name, Device: device}}
	// The last run's screenshots go, so none passes for this one's.
	if err := os.RemoveAll(filepath.Join(s.dir, s.flow)); err != nil {
		return nil, err
	}
	return s, os.MkdirAll(filepath.Join(s.dir, s.flow), 0o755)
}

func (s *sheet) add(name string, png []byte) error {
	file := fmt.Sprintf("%02d-%s.png", len(s.run.Steps)+1, slug(name))
	if err := os.WriteFile(filepath.Join(s.dir, s.flow, file), png, 0o644); err != nil {
		return err
	}
	s.run.Steps = append(s.run.Steps, sheetStep{Name: name, File: file})
	return nil
}

func (s *sheet) index() string { return filepath.Join(s.dir, "index.html") }

// write records how the flow ended and writes the device's index anew.
func (s *sheet) write(passed bool) error {
	s.run.Passed = passed
	b, err := json.MarshalIndent(s.run, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(s.dir, s.flow, "flow.json"), b, 0o644); err != nil {
		return err
	}
	sheets.Lock()
	defer sheets.Unlock()
	manifests, err := filepath.Glob(filepath.Join(s.dir, "*", "flow.json"))
	if err != nil {
		return err
	}
	type entry struct {
		Dir string
		sheetFlow
	}
	var flows []entry
	for _, m := range manifests {
		b, err := os.ReadFile(m)
		if err != nil {
			return err
		}
		e := entry{Dir: filepath.Base(filepath.Dir(m))}
		if err := json.Unmarshal(b, &e.sheetFlow); err != nil {
			return fmt.Errorf("%s: %w", m, err)
		}
		flows = append(flows, e)
	}
	var page strings.Builder
	if err := indexPage.Execute(&page, map[string]any{"Device": s.run.Device, "Flows": flows}); err != nil {
		return err
	}
	return os.WriteFile(s.index(), []byte(page.String()), 0o644)
}

var indexPage = template.Must(template.New("index").Parse(`<!doctype html>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Flows on {{.Device}}</title>
<style>
body { font: 14px/1.4 system-ui, sans-serif; margin: 24px; background: #f4f4f5; color: #18181b; }
ol { display: flex; flex-wrap: wrap; gap: 20px; padding: 0; list-style: none; }
img { display: block; width: 260px; border: 1px solid #d4d4d8; background: #fff; }
.failed { color: #b91c1c; }
</style>
<h1>{{.Device}}</h1>
{{range $f := .Flows}}<h2>{{$f.Name}}{{if not $f.Passed}} <span class="failed">failed</span>{{end}}</h2>
<ol>
{{range $f.Steps}}<li><a href="{{$f.Dir}}/{{.File}}"><img src="{{$f.Dir}}/{{.File}}" alt="{{.Name}}"></a>{{.Name}}</li>
{{end}}</ol>
{{end}}`))

// slug is name as a file's.
func slug(name string) string {
	out := strings.FieldsFunc(strings.ToLower(name), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	return strings.Join(out, "-")
}
