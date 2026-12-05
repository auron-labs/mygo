package generator

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed all:_template all:_native all:_native_sidebar
var projectTemplate embed.FS

// Module is the Go module that holds MyGo and the framework, and Version the
// release generated applications require from it.
const (
	Module  = "github.com/auron-labs/mygo"
	Version = "v0.11.1-auron.1" // x-release-please-version
)

// FrameworkModule is the import path prefix of the framework packages.
const FrameworkModule = Module + "/framework"

// ProjectConfig selects the parent directory and new project name.
type ProjectConfig struct {
	Dir    string
	Name   string
	Native bool
	// Shell selects the native starter's Onevra shell: "plain" (the default)
	// or "sidebar". It is only valid with Native.
	Shell string
}

// Native shells a project can be created with.
const (
	ShellPlain   = "plain"
	ShellSidebar = "sidebar"
)

// ProjectResult reports the created project directory and file count.
type ProjectResult struct {
	Path  string
	Files int
}

// CreateProject creates a web or native MyGo application template.
func CreateProject(ctx context.Context, config ProjectConfig) (_ ProjectResult, err error) {
	if ctx == nil {
		return ProjectResult{}, errors.New("create project: context is required")
	}
	if err := ctx.Err(); err != nil {
		return ProjectResult{}, fmt.Errorf("create project: %w", err)
	}
	if config.Shell != "" && !config.Native {
		return ProjectResult{}, errors.New("create project: a shell requires a native project")
	}
	if config.Shell != "" && config.Shell != ShellPlain && config.Shell != ShellSidebar {
		return ProjectResult{}, fmt.Errorf("create project: unknown shell %q (use %s or %s)", config.Shell, ShellPlain, ShellSidebar)
	}
	name, err := parseScaffoldName(config.Name)
	if err != nil {
		return ProjectResult{}, err
	}
	parent := config.Dir
	if parent == "" {
		parent = "."
	}
	slug := strings.ReplaceAll(name.Snake, "_", "-")
	target := filepath.Join(parent, slug)
	if err := os.Mkdir(target, 0o750); err != nil {
		if errors.Is(err, os.ErrExist) {
			return ProjectResult{}, fmt.Errorf("refuse to overwrite existing project %s", slug)
		}
		return ProjectResult{}, fmt.Errorf("create project directory %s: %w", slug, err)
	}
	keep := false
	defer func() {
		if !keep {
			_ = os.RemoveAll(target) // #nosec G703 -- target is a newly created child derived from a validated name.
		}
	}()

	title := titleFromSnake(name.Snake)
	replacer := strings.NewReplacer(
		"__MYGO_VERSION__", Version,
		"__PROJECT_TITLE__", title,
		"__PROJECT_SLUG__", slug,
		"__PROJECT_IDENTIFIER__", "com.example."+strings.ReplaceAll(name.Snake, "_", ""),
		"mygo-framework-notes", slug,
		"mygo-framework-native", slug,
		"MyGo Framework Notes", title,
		"mygoframeworknotes", strings.ReplaceAll(name.Snake, "_", ""),
		"mygo-framework", slug,
	)

	files := 0
	roots := []string{"_template"}
	if config.Native {
		roots = append(roots, "_native")
	}
	// The sidebar variant is an overlay: its files replace the starter's files
	// at the same path and add the rest.
	overridden := map[string]bool{}
	if config.Shell == ShellSidebar {
		err = fs.WalkDir(projectTemplate, "_native_sidebar", func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr == nil && !entry.IsDir() {
				overridden[strings.TrimPrefix(path, "_native_sidebar/")] = true
			}
			return walkErr
		})
		if err != nil {
			return ProjectResult{}, fmt.Errorf("walk sidebar template: %w", err)
		}
		roots = append(roots, "_native_sidebar")
	}
	for _, root := range roots {
		err = fs.WalkDir(projectTemplate, root, func(path string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return fmt.Errorf("walk project template: %w", walkErr)
			}
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("create project: %w", err)
			}
			relative := strings.TrimPrefix(path, root+"/")
			if path == root {
				return nil
			}
			if root == "_native" && overridden[relative] {
				return nil
			}
			if config.Native && root == "_template" {
				switch relative {
				case ".gitignore", "database", "database/migrations", "database/migrations/migrations.go":
				default:
					if entry.IsDir() {
						return fs.SkipDir
					}
					return nil
				}
			}
			relative = strings.TrimSuffix(relative, ".tmpl")
			destination := filepath.Join(target, filepath.FromSlash(relative))
			if entry.IsDir() {
				if err := os.MkdirAll(destination, 0o750); err != nil {
					return fmt.Errorf("create project directory %s: %w", relative, err)
				}
				return nil
			}
			content, err := fs.ReadFile(projectTemplate, path)
			if err != nil {
				return fmt.Errorf("read project template %s: %w", relative, err)
			}
			rendered := []byte(replacer.Replace(string(content)))
			if strings.HasSuffix(relative, ".go") {
				rendered, err = format.Source(rendered)
				if err != nil {
					return fmt.Errorf("format project file %s: %w", relative, err)
				}
			}
			if err := writeNewFile(destination, rendered); err != nil {
				return fmt.Errorf("write project file %s: %w", relative, err)
			}
			files++
			return nil
		})
		if err != nil {
			return ProjectResult{}, fmt.Errorf("create project from template: %w", err)
		}
	}
	command := exec.CommandContext(ctx, "git", "init", "--quiet", "--initial-branch=main")
	command.Dir = target
	if output, commandErr := command.CombinedOutput(); commandErr != nil {
		return ProjectResult{}, fmt.Errorf("initialize project Git repository: %w: %s", commandErr, strings.TrimSpace(string(output)))
	}
	keep = true
	return ProjectResult{Path: target, Files: files}, nil
}

func titleFromSnake(value string) string {
	parts := strings.Split(value, "_")
	for index, part := range parts {
		parts[index] = strings.ToUpper(part[:1]) + part[1:]
	}
	return strings.Join(parts, " ")
}
