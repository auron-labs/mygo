package jsonfile

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sync/atomic"
	"testing"
	"time"

	"github.com/auron-labs/mygo-framework/v2/internal/settingstest"
	"github.com/auron-labs/mygo-framework/v2/settings"
)

type cancelAfterTwoErrChecks struct {
	calls atomic.Int64
}

func (*cancelAfterTwoErrChecks) Deadline() (time.Time, bool) { return time.Time{}, false }
func (*cancelAfterTwoErrChecks) Done() <-chan struct{}       { return nil }
func (*cancelAfterTwoErrChecks) Value(any) any               { return nil }

func (c *cancelAfterTwoErrChecks) Err() error {
	if c.calls.Add(1) > 2 {
		return context.Canceled
	}
	return nil
}

func TestStoreContract(t *testing.T) {
	t.Parallel()
	settingstest.Run(t, openStore)
}

func TestNewRejectsEmptyPath(t *testing.T) {
	t.Parallel()
	if _, err := New(""); err == nil {
		t.Fatal("New accepted an empty path")
	}
}

func TestFileShapeIsHumanReadableAndDeterministic(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Write(t.Context(), "zeta", json.RawMessage(`{"nested":true}`)); err != nil {
		t.Fatalf("write zeta: %v", err)
	}
	if err := store.Write(t.Context(), "alpha", json.RawMessage("1")); err != nil {
		t.Fatalf("write alpha: %v", err)
	}

	//nolint:gosec // The test reads only its own temporary file.
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read settings file: %v", err)
	}
	want := "{\n  \"alpha\": 1,\n  \"zeta\": {\n    \"nested\": true\n  }\n}\n"
	if string(contents) != want {
		t.Fatalf("settings file = %q, want %q", contents, want)
	}
}

func TestWritePreservesUnknownKeys(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "settings.json")
	handEdited := []byte("{\n    \"handEdited\": {\n        \"nested\": true\n    },\n    \"other\": \"keep\"\n}\n")
	if err := os.WriteFile(path, handEdited, 0o600); err != nil {
		t.Fatalf("seed settings file: %v", err)
	}
	store, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Write(t.Context(), "new", json.RawMessage("2")); err != nil {
		t.Fatalf("write new setting: %v", err)
	}

	//nolint:gosec // The test reads only its own temporary file.
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read settings file: %v", err)
	}
	want := "{\n  \"handEdited\": {\n    \"nested\": true\n  },\n  \"new\": 2,\n  \"other\": \"keep\"\n}\n"
	if string(contents) != want {
		t.Fatalf("settings file = %q, want unknown keys preserved in %q", contents, want)
	}
}

func TestMalformedAndNonObjectFilesAreNeverOverwritten(t *testing.T) {
	t.Parallel()

	tests := map[string][]byte{
		"malformed": []byte(`{"enabled":`),
		"null":      []byte("null"),
		"array":     []byte(`["enabled"]`),
		"string":    []byte(`"settings"`),
	}
	for name, initial := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			path := filepath.Join(t.TempDir(), "settings.json")
			if err := os.WriteFile(path, initial, 0o600); err != nil {
				t.Fatalf("seed settings file: %v", err)
			}
			store, err := New(path)
			if err != nil {
				t.Fatalf("new store: %v", err)
			}
			if _, _, err := store.Read(t.Context(), "enabled"); err == nil {
				t.Fatal("Read accepted a malformed or non-object settings file")
			}
			if err := store.Write(t.Context(), "enabled", json.RawMessage("true")); err == nil {
				t.Fatal("Write accepted a malformed or non-object settings file")
			}

			//nolint:gosec // The test reads only its own temporary file.
			contents, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read settings file: %v", err)
			}
			if string(contents) != string(initial) {
				t.Fatalf("settings file = %q, want original %q preserved", contents, initial)
			}
		})
	}
}

func TestInvalidJSONIsRejectedWithoutCreatingTheFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Write(t.Context(), "broken", json.RawMessage("[")); err == nil {
		t.Fatal("Write accepted invalid JSON")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("settings file exists or could not be checked after invalid write: %v", err)
	}
}

func TestFilePermissionsAreOwnerOnly(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("Windows does not report Unix permission bits")
	}

	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Write(t.Context(), "enabled", json.RawMessage("true")); err != nil {
		t.Fatalf("write setting: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat settings file: %v", err)
	}
	if permissions := info.Mode().Perm(); permissions&0o077 != 0 {
		t.Fatalf("settings file permissions = %o, want no group or world access", permissions)
	}
}

func TestFailedReplacementDoesNotRewriteTargetAndCleansTemporaryFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "settings.json")
	store, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Write(t.Context(), "original", json.RawMessage("true")); err != nil {
		t.Fatalf("write original setting: %v", err)
	}
	//nolint:gosec // The test reads only its own temporary file.
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read original settings file: %v", err)
	}

	renameErr := errors.New("rename failed")
	var temporaryPath string
	store.rename = func(oldPath, _ string) error {
		temporaryPath = oldPath
		return renameErr
	}
	if err := store.Write(t.Context(), "updated", json.RawMessage("true")); !errors.Is(err, renameErr) {
		t.Fatalf("write error = %v, want rename failure", err)
	}

	//nolint:gosec // The test reads only its own temporary file.
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read settings file after failed write: %v", err)
	}
	if string(contents) != string(original) {
		t.Fatalf("settings file = %q, want original %q after failed write", contents, original)
	}
	if temporaryPath == "" {
		t.Fatal("replacement did not use a temporary file")
	}
	if _, err := os.Stat(temporaryPath); !os.IsNotExist(err) {
		t.Fatalf("temporary file remains or could not be checked: %v", err)
	}
}

func TestWriteChecksCancellationBeforeCommitting(t *testing.T) {
	t.Parallel()

	directory := t.TempDir()
	path := filepath.Join(directory, "settings.json")
	store, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Write(t.Context(), "original", json.RawMessage("true")); err != nil {
		t.Fatalf("write original setting: %v", err)
	}
	//nolint:gosec // The test reads only its own temporary file.
	original, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read original settings file: %v", err)
	}

	renameCalled := false
	store.rename = func(_, _ string) error {
		renameCalled = true
		return nil
	}
	ctx := &cancelAfterTwoErrChecks{}
	if err := store.Write(ctx, "updated", json.RawMessage("true")); !errors.Is(err, context.Canceled) {
		t.Fatalf("write error = %v, want context canceled", err)
	}
	if renameCalled {
		t.Fatal("canceled write committed the replacement")
	}

	//nolint:gosec // The test reads only its own temporary file.
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read settings file after canceled write: %v", err)
	}
	if string(contents) != string(original) {
		t.Fatalf("settings file = %q, want original %q after canceled write", contents, original)
	}
	temporaryFiles, err := filepath.Glob(filepath.Join(directory, ".mygo-settings-*.tmp"))
	if err != nil {
		t.Fatalf("list temporary files: %v", err)
	}
	if len(temporaryFiles) != 0 {
		t.Fatalf("temporary files remain after canceled write: %v", temporaryFiles)
	}
}

func TestIndependentStoreInstancesWriteSequentiallyWithoutALockFailure(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "settings.json")
	first, err := New(path)
	if err != nil {
		t.Fatalf("new first store: %v", err)
	}
	second, err := New(path)
	if err != nil {
		t.Fatalf("new second store: %v", err)
	}
	if err := first.Write(t.Context(), "first", json.RawMessage("1")); err != nil {
		t.Fatalf("write through first store: %v", err)
	}
	if err := second.Write(t.Context(), "second", json.RawMessage("2")); err != nil {
		t.Fatalf("write through second store: %v", err)
	}

	for _, key := range []string{"first", "second"} {
		if _, found, err := second.Read(t.Context(), key); err != nil || !found {
			t.Fatalf("read %q through second store = found %v, error %v", key, found, err)
		}
	}
}

func TestNewDoesNotCreateTheParentDirectory(t *testing.T) {
	t.Parallel()

	parent := filepath.Join(t.TempDir(), "missing")
	path := filepath.Join(parent, "settings.json")
	store, err := New(path)
	if err != nil {
		t.Fatalf("new store: %v", err)
	}
	if err := store.Write(t.Context(), "enabled", json.RawMessage("true")); err == nil {
		t.Fatal("Write succeeded with a missing parent directory")
	}
	if _, err := os.Stat(parent); !os.IsNotExist(err) {
		t.Fatalf("parent directory exists or could not be checked: %v", err)
	}
}

func openStore(t *testing.T, location string) (settings.Store, func()) {
	t.Helper()
	store, err := New(location)
	if err != nil {
		t.Fatalf("new JSON file settings: %v", err)
	}

	return store, func() {}
}
