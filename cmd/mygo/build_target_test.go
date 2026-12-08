package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestBuildTargetCommand runs the opt-in command once per concrete compile
// target, in target order, with GOOS and GOARCH of the compile in its
// environment. The recorder is compiled for the host first: go run would
// cross-compile instead, as the target variables are the point here.
func TestBuildTargetCommand(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("compiles programs")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"go.mod":  "module example.com/targets\n\ngo 1.27.3\n",
		"main.go": "package main\n\nfunc main() {}\n",
		"recorder/main.go": `package main

import (
	"fmt"
	"os"
)

func main() {
	f, err := os.OpenFile("target-runs.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	fmt.Fprintf(f, "%s/%s\n", os.Getenv("GOOS"), os.Getenv("GOARCH"))
}
`,
	})
	recorder := filepath.Join(dir, "recorder-bin")
	if runtime.GOOS == "windows" {
		recorder += ".exe"
	}
	build := exec.Command("go", "build", "-o", recorder, "./recorder")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build recorder: %v\n%s", err, out)
	}
	config, err := json.Marshal(map[string]any{
		"name":               "Target App",
		"identifier":         "com.example.targets",
		"out":                "build",
		"buildTargetCommand": shellQuote(recorder),
		"linux":              map[string]any{"formats": []string{}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, jsonConfig), config, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := runBuild([]string{"-platform", "linux/amd64,darwin/universal,web", dir}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "target-runs.log"))
	if err != nil {
		t.Fatal(err)
	}
	want := "linux/amd64\ndarwin/arm64\ndarwin/amd64\njs/wasm\n"
	if strings.ReplaceAll(string(data), "\r\n", "\n") != want {
		t.Fatalf("target command runs = %q, want %q", data, want)
	}
}
