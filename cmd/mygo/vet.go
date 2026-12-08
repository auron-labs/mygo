package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"

	"github.com/auron-labs/mygo/internal/uivet"
)

// runVet runs Go vet on an app, then checks its native UI (internal/uivet).
func runVet(args []string) error {
	return vet(args, os.Stdout, os.Stderr)
}

func vet(args []string, stdout, stderr io.Writer) error {
	flags := newFlags("vet", "[flags] [dir]", "Runs Go vet and checks the app's native UI for mistakes of its model.")
	asJSON := flags.Bool("json", false, "write a JSON report with diagnostics from both checks")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 1 {
		return fmt.Errorf("vet accepts one app directory")
	}
	dir := "."
	if flags.NArg() == 1 {
		dir = flags.Arg(0)
	}
	if *asJSON {
		return vetJSON(dir, stdout, stderr)
	}
	cmd := exec.Command("go", "vet", "./...")
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = stdout, stderr
	var goErr error
	if err := cmd.Run(); err != nil {
		goErr = fmt.Errorf("go vet: %w", err)
	}
	failures := 0
	var uiErr error
	if err := uivet.Check(dir, []string{"./..."}, stderr, func(_ string, d uivet.Diagnostic) {
		fmt.Fprintln(stderr, d.String())
		failures++
	}); err != nil {
		uiErr = fmt.Errorf("checking native UI: %w", err)
	}
	var findings error
	if failures > 0 {
		findings = fmt.Errorf("%d native UI issue(s)", failures)
	}
	return errors.Join(goErr, uiErr, findings)
}

// goVetReport keeps Go's analyzer payloads intact, including suggested
// fixes and related positions. One invocation can print several package
// reports to stdout.
type goVetReport map[string]map[string]json.RawMessage

type vetReport struct {
	SchemaVersion int             `json:"schemaVersion"`
	Go            []goVetReport   `json:"go"`
	NativeUI      []vetDiagnostic `json:"nativeUI"`
}

type vetDiagnostic struct {
	Package string `json:"package"`
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Message string `json:"message"`
}

func vetJSON(dir string, stdout, stderr io.Writer) error {
	cmd := exec.Command("go", "vet", "-json", "./...")
	cmd.Dir = dir
	cmd.Stderr = stderr
	data, runErr := cmd.Output()
	var goErr error
	if runErr != nil {
		goErr = fmt.Errorf("go vet: %w", runErr)
	}
	report := vetReport{SchemaVersion: 1, Go: []goVetReport{}, NativeUI: []vetDiagnostic{}}
	decoder := json.NewDecoder(bytes.NewReader(data))
	for {
		var pkg goVetReport
		if err := decoder.Decode(&pkg); err == io.EOF {
			break
		} else if err != nil {
			goErr = errors.Join(goErr, fmt.Errorf("read go vet JSON: %w", err))
			break
		}
		if len(pkg) != 0 {
			report.Go = append(report.Go, pkg)
		}
	}
	var uiErr error
	if err := uivet.Check(dir, []string{"./..."}, stderr, func(path string, d uivet.Diagnostic) {
		report.NativeUI = append(report.NativeUI, vetDiagnostic{
			Package: path,
			File:    d.Position.Filename,
			Line:    d.Position.Line,
			Column:  d.Position.Column,
			Message: d.Message,
		})
	}); err != nil {
		uiErr = fmt.Errorf("checking native UI: %w", err)
	}
	enc := json.NewEncoder(stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(report); err != nil {
		return fmt.Errorf("write vet report: %w", err)
	}
	var findings error
	if len(report.Go) != 0 || len(report.NativeUI) != 0 {
		findings = fmt.Errorf("vet reported diagnostics")
	}
	return errors.Join(goErr, uiErr, findings)
}
