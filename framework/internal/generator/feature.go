package generator

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// FeatureConfig selects the project and feature name for the primary scaffold.
type FeatureConfig struct {
	Dir  string
	Name string
}

// FeatureResult reports hand-written feature files and regenerated framework files.
type FeatureResult struct {
	Files []string
	// Native is set for a native project, which has no framework adapters to regenerate.
	Native    bool
	Generated GenerateResult
}

type featureData struct {
	Name            string
	Snake           string
	ModulePath      string
	FrameworkModule string
	Table           string
	// Var and Title are used by native features only.
	Var   string
	Title string
}

// ScaffoldFeature creates one complete feature skeleton and then regenerates adapters.
func ScaffoldFeature(ctx context.Context, config FeatureConfig) (_ FeatureResult, err error) {
	if ctx == nil {
		return FeatureResult{}, errors.New("scaffold feature: context is required")
	}
	directory := config.Dir
	if directory == "" {
		directory = "."
	}
	name, err := parseScaffoldName(config.Name)
	if err != nil {
		return FeatureResult{}, err
	}
	modulePath, err := appImportPath(directory)
	if err != nil {
		return FeatureResult{}, err
	}
	native, err := isNativeProject(directory)
	if err != nil {
		return FeatureResult{}, err
	}
	render := renderFeatureFiles
	if native {
		render = renderNativeFeatureFiles
	}
	files, err := render(directory, featureData{
		Name:            name.Go,
		Snake:           name.Snake,
		ModulePath:      modulePath,
		FrameworkModule: FrameworkModule,
		Table:           name.Snake + "_records",
	})
	if err != nil {
		return FeatureResult{}, err
	}

	for _, file := range files {
		// #nosec G304 -- file paths are derived from a validated name under fixed project directories.
		_, statErr := os.Lstat(filepath.Join(directory, file.path))
		if statErr == nil {
			return FeatureResult{}, fmt.Errorf("refuse to overwrite existing file %s", file.path)
		}
		if !errors.Is(statErr, os.ErrNotExist) {
			return FeatureResult{}, fmt.Errorf("inspect feature path %s: %w", file.path, statErr)
		}
	}

	created := make([]string, 0, len(files))
	defer func() {
		if err == nil {
			return
		}
		for index := len(created) - 1; index >= 0; index-- {
			_ = os.Remove(filepath.Join(directory, created[index]))
		}
	}()
	for _, file := range files {
		if err = writeNewFile(filepath.Join(directory, file.path), file.content); err != nil {
			return FeatureResult{}, fmt.Errorf("write feature file %s: %w", file.path, err)
		}
		created = append(created, file.path)
	}

	if native {
		return FeatureResult{Files: created, Native: true}, nil
	}
	generated, err := Generate(ctx, GenerateConfig{Dir: directory})
	if err != nil {
		return FeatureResult{}, fmt.Errorf("generate feature adapters: %w", err)
	}
	return FeatureResult{Files: created, Generated: generated}, nil
}

// appImportPath returns the import path of the application in directory: the
// module path of the nearest enclosing go.mod plus the directory's position
// below it, so an application can live inside a larger module.
func appImportPath(directory string) (string, error) {
	absolute, err := filepath.Abs(directory)
	if err != nil {
		return "", fmt.Errorf("resolve application directory: %w", err)
	}
	root := absolute
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("inspect go.mod: %w", err)
		}
		parent := filepath.Dir(root)
		if parent == root {
			return "", fmt.Errorf("open go.mod: no go.mod in %s or any parent directory", absolute)
		}
		root = parent
	}
	modulePath, err := readModuleDirective(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	relative, err := filepath.Rel(root, absolute)
	if err != nil {
		return "", fmt.Errorf("locate application in its module: %w", err)
	}
	if relative == "." {
		return modulePath, nil
	}
	return path.Join(modulePath, filepath.ToSlash(relative)), nil
}

func readModuleDirective(modFile string) (string, error) {
	// #nosec G304 -- modFile is the go.mod found above the selected project directory.
	file, err := os.Open(modFile)
	if err != nil {
		return "", fmt.Errorf("open go.mod: %w", err)
	}
	defer func() { _ = file.Close() }()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "module" {
			return fields[1], nil
		}
	}
	if err := scanner.Err(); err != nil {
		return "", fmt.Errorf("read go.mod: %w", err)
	}
	return "", errors.New("read go.mod: module directive is required")
}

func renderFeatureFiles(directory string, data featureData) ([]generatedFile, error) {
	migrationPath, err := nextMigrationPath(directory, "create_"+data.Snake+"_records")
	if err != nil {
		return nil, err
	}
	templates := []struct {
		path   string
		source string
	}{
		{path: filepath.ToSlash(filepath.Join("app", "models", data.Snake+".go")), source: featureModelTemplate},
		{path: filepath.ToSlash(filepath.Join("app", "requests", data.Snake+".go")), source: featureRequestTemplate},
		{path: filepath.ToSlash(filepath.Join("app", "services", data.Snake+".go")), source: featureServiceTemplate},
		{path: filepath.ToSlash(filepath.Join("app", "bootstrap", data.Snake+".go")), source: featureProviderTemplate},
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

func renderText(source string, data any) ([]byte, error) {
	parsed, err := templateForGeneration(source)
	if err != nil {
		return nil, err
	}
	var output strings.Builder
	if err := parsed.Execute(&output, data); err != nil {
		return nil, fmt.Errorf("execute scaffold template: %w", err)
	}
	return []byte(output.String()), nil
}

const featureModelTemplate = `package models

import "time"

// {{.Name}} is persisted application data.
type {{.Name}} struct {
	ID uint ` + "`gorm:\"primaryKey\" json:\"id\"`" + `
	Name string ` + "`gorm:\"not null\" json:\"name\"`" + `
	CreatedAt time.Time ` + "`gorm:\"not null\" json:\"createdAt\"`" + `
}

// TableName keeps the model aligned with its generated migration.
func ({{.Name}}) TableName() string { return "{{.Table}}" }
`

const featureRequestTemplate = `package requests

// Create{{.Name}}Input is validated at the service boundary.
type Create{{.Name}}Input struct {
	Name string ` + "`json:\"name\" validate:\"required\" jsonschema:\"The {{.Name}} name to store.\"`" + `
}
`

const featureServiceTemplate = `package services

import (
	"context"
	"fmt"
	"strings"

	"{{.ModulePath}}/app/models"
	"{{.ModulePath}}/app/requests"
	"{{.FrameworkModule}}/validation"

	"gorm.io/gorm"
)

// Create{{.Name}}Output is the result of creating one {{.Name}}.
type Create{{.Name}}Output struct {
	{{.Name}} models.{{.Name}} ` + "`json:\"{{.Snake}}\" jsonschema:\"The created {{.Name}}.\"`" + `
}

// {{.Name}} implements the {{.Name}} feature.
type {{.Name}} struct {
	database *gorm.DB
	validator *validation.Validator
}

// New{{.Name}} constructs the service from direct dependencies.
func New{{.Name}}(database *gorm.DB, validator *validation.Validator) *{{.Name}} {
	return &{{.Name}}{database: database, validator: validator}
}

// Create validates and stores one {{.Name}}.
// framework:command {{.Snake}}.create
func (s *{{.Name}}) Create(ctx context.Context, input requests.Create{{.Name}}Input) (Create{{.Name}}Output, error) {
	input.Name = strings.TrimSpace(input.Name)
	if err := s.validator.Struct(input); err != nil {
		return Create{{.Name}}Output{}, fmt.Errorf("validate create {{.Snake}} input: %w", err)
	}

	var output Create{{.Name}}Output
	if err := s.database.WithContext(ctx).Transaction(func(transaction *gorm.DB) error {
		output.{{.Name}} = models.{{.Name}}{Name: input.Name}
		if err := transaction.Create(&output.{{.Name}}).Error; err != nil {
			return fmt.Errorf("insert {{.Snake}}: %w", err)
		}
		return nil
	}); err != nil {
		return Create{{.Name}}Output{}, fmt.Errorf("create {{.Snake}} transaction: %w", err)
	}
	return output, nil
}
`

const featureProviderTemplate = `package bootstrap

import (
	"fmt"

	"{{.ModulePath}}/app/services"
	"{{.FrameworkModule}}/database"
	"{{.FrameworkModule}}/validation"

	"github.com/samber/do/v2"
)

func provide{{.Name}}(injector do.Injector) (*services.{{.Name}}, error) {
	database, err := do.Invoke[*database.Database](injector)
	if err != nil {
		return nil, fmt.Errorf("resolve database for {{.Snake}} service: %w", err)
	}
	validator, err := do.Invoke[*validation.Validator](injector)
	if err != nil {
		return nil, fmt.Errorf("resolve validator for {{.Snake}} service: %w", err)
	}
	return services.New{{.Name}}(database.GORM, validator), nil
}
`

const featureMigrationTemplate = `-- +goose Up
CREATE TABLE {{.Table}} (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
DROP TABLE {{.Table}};
`
