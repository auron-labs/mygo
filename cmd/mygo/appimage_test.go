package main

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/diskfs/go-diskfs/backend/file"
	"github.com/diskfs/go-diskfs/filesystem/squashfs"
)

// fakeAppImageRuntime replaces AppImage's runtime with a file of its own,
// and returns its contents.
func fakeAppImageRuntime(t *testing.T) []byte {
	t.Helper()
	rt := []byte("\x7fELF fake runtime")
	p := filepath.Join(t.TempDir(), "runtime")
	if err := os.WriteFile(p, rt, 0o755); err != nil {
		t.Fatal(err)
	}
	orig := appimageRuntimePath
	t.Cleanup(func() { appimageRuntimePath = orig })
	appimageRuntimePath = func(arch string) (string, error) {
		if arch != "x86_64" {
			t.Errorf("runtime for %s", arch)
		}
		return p, nil
	}
	return rt
}

func TestAppImage(t *testing.T) {
	rt := fakeAppImageRuntime(t)
	root := t.TempDir()
	var icon bytes.Buffer
	png.Encode(&icon, image.NewRGBA(image.Rect(0, 0, 16, 16)))
	os.WriteFile(filepath.Join(root, "icon.png"), icon.Bytes(), 0o644)
	c := &Config{root: root, Name: "Note Pad", Version: "1.2.0", Icon: "icon.png", URLSchemes: []string{"notepad"}}

	stage := t.TempDir()
	write := func(name, data string, mode fs.FileMode) {
		p := filepath.Join(stage, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(data), mode); err != nil {
			t.Fatal(err)
		}
	}
	write("note-pad", "the app", 0o755)
	write("bin/helper", "a helper", 0o755)
	write("data/notes.txt", "notes", 0o644)
	write("note-pad.desktop", "the archive's entry", 0o644)
	write("note-pad.png", "the archive's icon", 0o644)
	symlinks := runtime.GOOS != "windows"
	if symlinks {
		if err := os.Symlink("notes.txt", filepath.Join(stage, "data", "latest.txt")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink("data", filepath.Join(stage, "data-link")); err != nil {
			t.Fatal(err)
		}
	}
	app, err := entryNames(stage)
	if err != nil {
		t.Fatal(err)
	}

	out, err := writeAppImage(c, stage, "note-pad", "amd64", app)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(out) != "note-pad-1.2.0-linux-amd64.AppImage" {
		t.Errorf("wrote %s", out)
	}
	info, err := os.Stat(out)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
		t.Errorf("the AppImage's mode is %v, want executable", info.Mode())
	}
	if names, _ := entryNames(stage); slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, ".squashfs-") }) {
		t.Errorf("left its squashfs image behind: %q", names)
	}

	// The runtime, then the image.
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	head := make([]byte, len(rt))
	if _, err := io.ReadFull(f, head); err != nil || !bytes.Equal(head, rt) {
		t.Fatalf("the AppImage starts with %q, not the runtime", head)
	}
	img, err := squashfs.Read(file.New(f, true), info.Size()-int64(len(rt)), int64(len(rt)), 0)
	if err != nil {
		t.Fatalf("reading the squashfs image: %v", err)
	}
	read := func(p string) string {
		t.Helper()
		b, err := img.ReadFile(p)
		if err != nil {
			t.Errorf("%s: %v", p, err)
		}
		return string(b)
	}
	mode := func(p string) fs.FileMode {
		t.Helper()
		st, err := img.Stat(p)
		if err != nil {
			t.Errorf("%s: %v", p, err)
			return 0
		}
		return st.Mode()
	}

	if got := read("note-pad"); got != "the app" {
		t.Errorf("the executable holds %q", got)
	}
	if got := read("bin/helper"); got != "a helper" {
		t.Errorf("the helper holds %q", got)
	}
	if got := read("data/notes.txt"); got != "notes" {
		t.Errorf("the resource holds %q", got)
	}
	if got := read("AppRun"); got != "#!/bin/sh\nexec \"$APPDIR/note-pad\" \"$@\"\n" {
		t.Errorf("AppRun:\n%s", got)
	}
	for p, want := range map[string]fs.FileMode{"note-pad": 0o755, "bin/helper": 0o755, "AppRun": 0o755, "data/notes.txt": 0o644, "note-pad.desktop": 0o644, "bin": 0o755 | fs.ModeDir} {
		if runtime.GOOS == "windows" && want&fs.ModeDir == 0 && p != "AppRun" && p != "note-pad" && p != "note-pad.desktop" {
			continue // the stage's modes are Windows'
		}
		if got := mode(p); got != want {
			t.Errorf("%s has mode %v, want %v", p, got, want)
		}
	}

	// The AppDir's own desktop entry and icon, not those of the archive.
	desktop := read("note-pad.desktop")
	for _, line := range []string{"Exec=note-pad %U\n", "Icon=note-pad\n", "StartupWMClass=note-pad\n", "MimeType=x-scheme-handler/notepad;\n", "X-AppImage-Version=1.2.0\n"} {
		if !strings.Contains(desktop, line) {
			t.Errorf("no %q in the desktop entry:\n%s", line, desktop)
		}
	}
	if got := read("note-pad.png"); got != icon.String() {
		t.Error("the icon is not the app's")
	}
	for _, p := range []string{"usr/share/icons/hicolor/256x256/apps/note-pad.png", "usr/share/icons/hicolor/512x512/apps/note-pad.png"} {
		if _, err := img.Stat(p); err != nil {
			t.Error(err)
		}
	}
	if got := read(".DirIcon"); got != icon.String() {
		t.Error(".DirIcon is not the app's icon")
	}
	// Links hold what they link to.
	if symlinks {
		if got := read("data/latest.txt"); got != "notes" {
			t.Errorf("data/latest.txt holds %q", got)
		}
		if got := read("data-link/notes.txt"); got != "notes" {
			t.Errorf("data-link/notes.txt holds %q", got)
		}
	}

	// It is published with the packages.
	if files, _, err := uploads([]string{out}); err != nil || len(files) != 1 {
		t.Errorf("uploads %q, %v", files, err)
	}
}

func TestAppImageNeedsIcon(t *testing.T) {
	fakeAppImageRuntime(t)
	c := &Config{root: t.TempDir(), Name: "Note Pad", Version: "1.2.0"}
	if _, err := writeAppImage(c, t.TempDir(), "note-pad", "amd64", nil); err == nil || !strings.Contains(err.Error(), "icon") {
		t.Errorf("without an icon: %v", err)
	}
}

// AppImages are opt-in: linux.formats left out builds the other packages.
func TestLinuxFormatsDefault(t *testing.T) {
	var l Linux
	for _, f := range linuxFormats {
		if got, want := l.builds(f), f != "appimage"; got != want {
			t.Errorf("default builds(%q) = %v", f, got)
		}
	}
	l.Formats = []string{"appimage"}
	if !l.builds("appimage") || l.builds("deb") {
		t.Errorf("formats %q", l.Formats)
	}
}
