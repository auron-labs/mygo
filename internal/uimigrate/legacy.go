package uimigrate

import (
	"go/parser"
	"go/token"
	"sort"
	"strconv"
	"strings"
)

// legacyModulePrefixes are the module paths migrate-ui cannot rewrite: the
// predecessors of this module, Onevra and the framework. Their imports must
// be rewritten to the current module paths before the UI migration can see
// the files as MyGo UI code.
var legacyModulePrefixes = []string{
	"github.com/egoist/mygo",
	"github.com/oneo-me/onevra/source",
	"github.com/auron-labs/mygo-framework",
}

// LegacyImports returns the legacy module paths imported by sources. It looks
// at import declarations alone, never comments or string literals.
func LegacyImports(sources map[string][]byte) (map[string][]string, error) {
	found := map[string]map[string]bool{}
	for name, source := range sources {
		f, err := parser.ParseFile(token.NewFileSet(), name, source, parser.ImportsOnly)
		if err != nil {
			return nil, err
		}
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				continue
			}
			for _, prefix := range legacyModulePrefixes {
				if path == prefix || strings.HasPrefix(path, prefix+"/") {
					if found[path] == nil {
						found[path] = map[string]bool{}
					}
					found[path][name] = true
				}
			}
		}
	}
	result := map[string][]string{}
	for path, names := range found {
		files := make([]string, 0, len(names))
		for name := range names {
			files = append(files, name)
		}
		sort.Strings(files)
		result[path] = files
	}
	return result, nil
}

// LegacyImportPaths returns the sorted legacy module paths of files, for
// diagnostics. It is a convenience wrapper of LegacyImports.
func LegacyImportPaths(files map[string][]string) []string {
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	return paths
}
