package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestTargetBuildCommand builds for two targets, one of them universal, and
// checks that what the command builds for each ships with that target.
func TestTargetBuildCommand(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles programs")
	}
	if os.PathSeparator == '\\' {
		t.Skip("the command is written for sh")
	}
	config := `{"name": "App", "identifier": "com.example.app", "out": "build", "linux": {"webview": false, "formats": []},
		"targetBuildCommand": "go build -o resources/$GOOS-$GOARCH/bin/ ./cmd/tool"}`
	dir := testModule(t, map[string]string{
		"mygo.json":        config,
		"main.go":          "package main\n\nfunc main() {}\n",
		"cmd/tool/main.go": "package main\n\nfunc main() {}\n",
	})
	t.Setenv("GOFLAGS", "-mod=mod")
	t.Setenv("GOPROXY", "off")
	t.Setenv("GOWORK", "off")
	t.Setenv("MYGO_UPDATER_PRIVATE_KEY", "")
	if err := runBuild([]string{"-platform", "linux/arm64,darwin/universal", "-skip-dmg", dir}); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		"resources/darwin-arm64/bin/tool",
		"resources/darwin-amd64/bin/tool",
		"build/linux-arm64/bin/tool",
		"build/darwin-universal/App.app/Contents/Resources/bin/tool",
	} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(path))); err != nil {
			t.Error(err)
		}
	}
}
