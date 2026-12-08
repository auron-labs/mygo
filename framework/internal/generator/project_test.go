package generator

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestCreateProjectWritesPinnedSupportedTemplate(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()

	result, err := CreateProject(context.Background(), ProjectConfig{Dir: parent, Name: "AcmeNotes"})
	if err != nil {
		t.Fatal(err)
	}
	if result.Path != filepath.Join(parent, "acme-notes") || result.Files < 40 {
		t.Fatalf("result = %+v", result)
	}
	checks := map[string][]string{
		"go.mod":                                     {"module acme-notes", "github.com/auron-labs/mygo " + Version, "gorm.io/gorm v1.31.2", "tool (", "github.com/auron-labs/mygo/framework/cmd/framework"},
		"package.json":                               {`"name": "acme-notes"`, `"packageManager": "bun@1.4.2"`, `"dev:ios": "go tool mygo dev -platform ios"`, `"dev:android": "go tool mygo dev -platform android"`},
		"mygo.config.ts":                             {`name: "Acme Notes"`, `identifier: "com.example.acmenotes"`, `ios: { team: "ABCDE12345"`, `android: { keystore: "upload.jks"`},
		"app/desktop/error_reporting.go":             {"func (*ErrorReporting) DSN", "func ReportCallPanics", "errorreport.RecoverAndRepanicWithTags(call.Method, \"ipc\")"},
		"src/framework/errorReporting.ts":            {"startErrorReporting"},
		"app/profile/profile.go":                     {`Name`, `"Acme Notes"`, `databaseFilename`},
		"app/bootstrap/bootstrap.go":                 {`"acme-notes/app/services"`, "registerGeneratedServices"},
		"app/mcp/runtime.go":                         {`net.JoinHostPort("127.0.0.1"`, "Stateless:", "NewCrossOriginProtection", "requireBearerToken", "Shutdown(ctx context.Context)"},
		"app/mcp/support.go":                         {"jsonschema.For", "problem.FromError", "StructuredContent"},
		"app/ui/notes.go":                            {"mygo.NewEvent", `"notes:changed"`, "NewNoteChangedCallback"},
		"main.go":                                    {"MYGO_MCP_ENABLED", "MYGO_MCP_PORT", "MYGO_MCP_DISCLOSE", "PageOptions{PinchZoom: true, ZoomControl: true}", "keepCrashLog()", "mygo.App.SetPath(mygo.PathLogs, paths.LogDirectory)", "mygo.Intercept(desktop.ReportCallPanics)"},
		"cmd/appctl/main.go":                         {`"acme-notes/internal/appctl"`, "migrations.FS()"},
		"internal/appctl/database.go":                {"InspectMigrations", "Migrate"},
		"internal/appctl/root.go":                    {"data-directory"},
		"database/migrations/00001_create_notes.sql": {"-- +goose Up", "CREATE TABLE notes"},
		"database/migrations/00002_create_mygo_framework_settings.sql": {"-- +goose Up", "CREATE TABLE mygo_framework_settings"},
		"src/framework/form.ts":           {"export const createForm"},
		".github/workflows/release.yml":   {"go tool mygo build", "framework/errorreport.buildDSN"},
		"internal/appctl/support.go":      {"support-bundle"},
		"src/main.ts":                     {"events.notesChanged.on", "stopNoteChanges"},
		"AGENTS.md":                       {"go tool framework make feature NAME", "Never hand-edit"},
		"framework_bindings_generated.go": {generatedHeader, `"acme-notes/app/bootstrap"`},
		".git/HEAD":                       {"ref: refs/heads/main"},
	}
	for path, expected := range checks {
		assertFileContainsAll(t, result.Path, path, expected...)
	}
	assertReleaseWorkflowRejectsEmptySentryDSN(t, result.Path)

	if _, err := os.Stat(filepath.Join(result.Path, "pdfreport")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("web starter includes the native-only pdfreport package: %v", err)
	}
	if goMod, err := os.ReadFile(filepath.Join(result.Path, "go.mod")); err != nil || strings.Contains(string(goMod), "gopdf") {
		t.Errorf("web starter go.mod depends on the PDF library: %v", err)
	}

	err = filepath.WalkDir(result.Path, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		// #nosec G304,G122 -- path comes from walking the newly created temporary project, which contains no symlinks.
		content, readErr := os.ReadFile(path)
		if readErr != nil {
			return fmt.Errorf("read created project file: %w", readErr)
		}
		if strings.Contains(string(content), "mygo-framework") {
			t.Errorf("%s retains the template module name", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateProjectRefusesExistingTarget(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	target := filepath.Join(parent, "existing-app")
	if err := os.Mkdir(target, 0o750); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(target, "keep.txt")
	if err := os.WriteFile(sentinel, []byte("keep\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := CreateProject(context.Background(), ProjectConfig{Dir: parent, Name: "ExistingApp"})
	if err == nil || !strings.Contains(err.Error(), "refuse to overwrite") {
		t.Fatalf("error = %v", err)
	}
	// #nosec G304 -- sentinel is inside the temporary project.
	content, readErr := os.ReadFile(sentinel)
	if readErr != nil || string(content) != "keep\n" {
		t.Fatalf("existing project changed: %q, %v", content, readErr)
	}
}

func TestCreateProjectRejectsInvalidNameAndCancellation(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	if _, err := CreateProject(context.Background(), ProjectConfig{Dir: parent, Name: "../escape"}); err == nil {
		t.Fatal("unsafe project name succeeded")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := CreateProject(ctx, ProjectConfig{Dir: parent, Name: "CanceledApp"})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled error = %v", err)
	}
	if _, statErr := os.Stat(filepath.Join(parent, "canceled-app")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("canceled project exists: %v", statErr)
	}
}

func assertFileContainsAll(t *testing.T, directory, path string, expected ...string) {
	t.Helper()
	// #nosec G304 -- path is fixed by the test under the temporary project.
	content, err := os.ReadFile(filepath.Join(directory, filepath.FromSlash(path)))
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range expected {
		if !strings.Contains(string(content), value) {
			t.Errorf("%s does not contain %q", path, value)
		}
	}
}

func assertReleaseWorkflowRejectsEmptySentryDSN(t *testing.T, directory string) {
	t.Helper()
	// #nosec G304 -- the workflow path is fixed under the temporary project.
	content, err := os.ReadFile(filepath.Join(directory, ".github", "workflows", "release.yml"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(content)
	guard := strings.Index(text, "name: Check error reporting configuration")
	build := strings.Index(text, "name: Build and upload")
	if guard < 0 || build < 0 || guard > build {
		t.Errorf("release workflow does not check SENTRY_DSN before the build:\n%s", text)
	}
	for _, want := range []string{"SENTRY_DSN: ${{ secrets.SENTRY_DSN }}", "set the SENTRY_DSN repository secret", "framework/errorreport.buildDSN=${{ secrets.SENTRY_DSN }}"} {
		if !strings.Contains(text, want) {
			t.Errorf("release workflow lacks %q", want)
		}
	}
}

func TestCreateSidebarNativeProject(t *testing.T) {
	t.Parallel()
	result, err := CreateProject(t.Context(), ProjectConfig{Dir: t.TempDir(), Name: "AcmeSide", Native: true, Shell: ShellSidebar})
	if err != nil {
		t.Fatal(err)
	}
	for path, expected := range map[string][]string{
		"main.go":                  {`"github.com/auron-labs/mygo/onevra/shells/sidebar"`, "sidebar.NewShell", "s.shellOptions()", `"acme-side"`, "OnClose", "PreventDefault", "mygo.KeepState(&s.kept)", "newLifecycleHelper", "AttachWindow", "WasOpenedAtLogin", "OnActivate", "mygo.App.SetPath(mygo.PathLogs, logDir)"},
		"sidebar.go":               {`StateKey: "main"`, "MinWidth: minWidth", "LeftToolbar: s.footer", "s.updateView()"},
		"layout.go":                {"railBreakpoint", "SetLeftWidth", "followRail"},
		"pages.go":                 {"homePage", "importPage", "settingsPage"},
		"page_home.go":             {"func homePage(s *screen)"},
		"page_import.go":           {"func importPage"},
		"page_settings.go":         {"func settingsPage"},
		"sidebar_test.go":          {"TestNavigationSelectsPages", "TestSidebarBecomesARailBelowTheBreakpointAndKeepsTheDraggedWidth"},
		"mcp.go":                   {"nativeFixture", "theme.Apply(); s.view()"},
		"mcp_test.go":              {"Go to Settings"},
		".github/workflows/ci.yml": {"ubuntu-latest", "windows-latest", "golangci-lint run", "go tool mygo generate", "CGO_ENABLED", "git diff --exit-code"},
		"locales/en.json":          {"compactSpacing", "closeToTray", "openAtLogin", "navHome"},
		"locales/catalog_gen.go":   {"func CompactSpacing()", "func CloseToTray()", "func OpenAtLogin()", "func NavHome()"},
		// Files the variant does not replace come from the plain starter.
		"mygo.json":      {`"minimumSystemVersion": "17.0"`, `"minSdk": 26`, `"webview": false`},
		"desktop.go":     {"support-bundle"},
		"updates.go":     {"checkForUpdates"},
		"importjob.go":   {"sampleImport"},
		"preferences.go": {"native.compact", "native.close_to_tray", "CloseToTray"},
		"trayicon.go":    {"trayIconPNG", "png.Encode"},
	} {
		assertFileContainsAll(t, result.Path, path, expected...)
	}
	assertReleaseWorkflowRejectsEmptySentryDSN(t, result.Path)
	// An overlaid file replaces the starter's file instead of being merged with it.
	main, err := os.ReadFile(filepath.Join(result.Path, "main.go")) // #nosec G304 -- path is under the test's temporary project.
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(main), "plain.NewShell") {
		t.Error("sidebar starter still uses the plain shell")
	}
	if _, err := os.Stat(filepath.Join(result.Path, "package.json")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("sidebar starter includes package.json: %v", err)
	}
	if os.Getenv(generatorAcceptanceEnvironment) == "1" {
		runAcceptanceCommand(t, result.Path, "go", "mod", "edit", "-require="+Module+"@"+Version, "-replace="+Module+"="+repositoryRoot(t))
		runAcceptanceCommand(t, result.Path, "go", "mod", "tidy")
		runAcceptanceCommand(t, result.Path, "go", "tool", "framework", "--version")
		runAcceptanceCommand(t, result.Path, "go", "test", "-mod=readonly", "./...")
		runAcceptanceCommand(t, result.Path, "go", "build", "-mod=readonly", "./...")
		runAcceptanceCommand(t, result.Path, "go", "tool", "mygo", "vet", ".")
		runAcceptanceCommand(t, result.Path, "go", "mod", "tidy", "-diff")
	}
}

func TestCreateProjectRejectsInvalidShells(t *testing.T) {
	t.Parallel()
	parent := t.TempDir()
	for _, config := range []ProjectConfig{
		{Dir: parent, Name: "WebSide", Shell: ShellSidebar},
		{Dir: parent, Name: "OddShell", Native: true, Shell: "tabs"},
	} {
		if _, err := CreateProject(t.Context(), config); err == nil {
			t.Errorf("CreateProject(%+v) succeeded", config)
		}
	}
	for _, name := range []string{"web-side", "odd-shell"} {
		if _, err := os.Stat(filepath.Join(parent, name)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("rejected project %s exists: %v", name, err)
		}
	}
}

func TestCreateNativeProject(t *testing.T) {
	t.Parallel()
	result, err := CreateProject(t.Context(), ProjectConfig{Dir: t.TempDir(), Name: "AcmeNative", Native: true})
	if err != nil {
		t.Fatal(err)
	}
	for path, expected := range map[string][]string{
		"go.mod":                 {"module acme-native", "go 1.27.3", "github.com/auron-labs/mygo " + Version, "tool (", "github.com/auron-labs/mygo/cmd/mygo", "github.com/auron-labs/mygo/framework/cmd/framework"},
		"mygo.json":              {`"name": "Acme Native"`, `"identifier": "com.example.acmenative"`, `"urlSchemes": ["acme-native"]`, `"minimumSystemVersion": "17.0"`, `"minSdk": 26`, `"webview": false`},
		"main.go":                {`"github.com/auron-labs/mygo/framework/database"`, `"github.com/auron-labs/mygo/framework/settings/sqlite"`, `"github.com/auron-labs/mygo/onevra/components"`, `"github.com/auron-labs/mygo/onevra/shells/plain"`, `"acme-native"`, "plain.NewShell", "OnClose", "PreventDefault", `"data-dir"`, "RequestSingleInstanceLock", "OnOpenURL", "newLifecycleHelper", "AttachWindow", "WasOpenedAtLogin", "OnActivate", "mygo.App.SetPath(mygo.PathLogs, logDir)"},
		"main_test.go":           {"TestOpenPreferencesMigratesAndPersists", "TestSaveFailureIsVisibleAndBlocksClose", "TestCloseToTrayPreferenceUpdatesAndPersists", "TestLoginLaunchShowDecision"},
		"importjob.go":           {`"github.com/auron-labs/mygo/framework/jobs"`, "sampleImport", "OnFileDrop", "Dialog.Open"},
		"updates.go":             {"mygo.Updater.Enabled()", "checkForUpdates"},
		"locales/en.json":        {"compactSpacing", "closeToTray", "openAtLogin"},
		"locales/catalog_gen.go": {"func CompactSpacing()", "func CloseToTray()", "func OpenAtLogin()"},
		"mcp.go":                 {"nativeFixture", "theme.Apply(); s.view()"},
		"mcp_test.go":            {"TestNativeMCP"},
		"database/migrations/00001_create_mygo_framework_settings.sql": {"mygo_framework_settings"},
		".github/workflows/release.yml":                                {"go tool mygo build", "buildDSN"},
		".github/workflows/ci.yml":                                     {"ubuntu-latest", "windows-latest", "golangci-lint run", "go tool mygo generate", "CGO_ENABLED", "git diff --exit-code"},
		"mise.toml":                                                    {`go = "1.27.3"`, "golangci-lint"},
		".golangci.yml":                                                {"version: \"2\"", "gosec"},
		"desktop.go":                                                   {"support-bundle", "diagnostics.Write", "newLifecycleHelper", "NotificationRoutes", "shutdownApplication"},
		"trayicon.go":                                                  {"trayIconPNG", "png.Encode"},
	} {
		assertFileContainsAll(t, result.Path, path, expected...)
	}
	assertReleaseWorkflowRejectsEmptySentryDSN(t, result.Path)
	for _, path := range []string{"package.json", "bun.lock", "src", "mygo.config.ts", "app", "settings/bbolt", "database/migrations/00002_create_mygo_framework_settings.sql", "framework_bindings_generated.go"} {
		if _, err := os.Stat(filepath.Join(result.Path, path)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("native starter includes %s: %v", path, err)
		}
	}
	if os.Getenv(generatorAcceptanceEnvironment) == "1" {
		runAcceptanceCommand(t, result.Path, "go", "mod", "edit", "-require="+Module+"@"+Version, "-replace="+Module+"="+repositoryRoot(t))
		runAcceptanceCommand(t, result.Path, "go", "mod", "tidy")
		runAcceptanceCommand(t, result.Path, "go", "tool", "framework", "--version")
		runAcceptanceCommand(t, result.Path, "go", "test", "-mod=readonly", "./...")
		runAcceptanceCommand(t, result.Path, "go", "build", "-mod=readonly", "./...")
		runAcceptanceCommand(t, result.Path, "go", "tool", "mygo", "vet", ".")
		runAcceptanceCommand(t, result.Path, "go", "mod", "tidy", "-diff")

		feature, err := ScaffoldFeature(t.Context(), FeatureConfig{Dir: result.Path, Name: "Bookmark"})
		if err != nil || !feature.Native {
			t.Fatalf("native feature = %+v, %v", feature, err)
		}
		runAcceptanceCommand(t, result.Path, "go", "test", "-mod=readonly", "./...")
		runAcceptanceCommand(t, result.Path, "go", "vet", "./...")
		runAcceptanceCommand(t, result.Path, "go", "tool", "mygo", "vet", ".")
	}
}

func TestNativeToolVersionsMatchGoMod(t *testing.T) {
	t.Parallel()
	goMod, err := os.ReadFile("_native/go.mod.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	miseConfig, err := os.ReadFile("_native/mise.toml")
	if err != nil {
		t.Fatal(err)
	}
	version := regexp.MustCompile(`(?m)^go (\S+)$`).FindSubmatch(goMod)
	if version == nil || !strings.Contains(string(miseConfig), `go = "`+string(version[1])+`"`) {
		t.Fatalf("_native/mise.toml does not pin the Go version of go.mod.tmpl (%q)", version)
	}
}

func TestWebProjectHasNoNativeCI(t *testing.T) {
	t.Parallel()
	result, err := CreateProject(t.Context(), ProjectConfig{Dir: t.TempDir(), Name: "AcmeWeb"})
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{".github/workflows/ci.yml", "mise.toml", ".golangci.yml"} {
		if _, err := os.Stat(filepath.Join(result.Path, path)); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("web starter includes %s: %v", path, err)
		}
	}
}
