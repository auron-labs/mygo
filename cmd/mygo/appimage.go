package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"

	"github.com/diskfs/go-diskfs/backend/file"
	"github.com/diskfs/go-diskfs/filesystem/squashfs"

	fetch "github.com/auron-labs/mygo/internal/download"
)

// An AppImage is the app in one executable file: the AppImage runtime, an
// ELF program, followed by a squashfs image of the app (the AppDir), which
// the runtime mounts with FUSE, or extracts, to run AppRun in it. MyGo's
// AppImages are thin: they hold the app alone and load the system's GTK and
// WebKitGTK, as the Debian and RPM packages depend on them. The squashfs
// image is written here, and the runtime downloaded, as NSIS is, so that
// any system builds them.

// appimageRuntime is the release of AppImage's type2 runtime that AppImages
// start with (https://github.com/AppImage/type2-runtime), and the SHA-256
// of its runtime for each architecture. It reads squashfs images
// compressed with zlib or zstd.
var appimageRuntime = struct {
	version string
	sha256  map[string]string // by AppImage architecture
}{
	version: "20251108",
	sha256: map[string]string{
		"x86_64":  "2fca8b443c92510f1483a883f60061ad09b46b978b2631c807cd873a47ec260d",
		"aarch64": "00cbdfcf917cc6c0ff6d3347d59e0ca1f7f45a6df1a428a0d6d8a78664d87444",
	},
}

// appimageArch maps GOARCH to the architectures of AppImage's runtime.
var appimageArch = map[string]string{"amd64": "x86_64", "arm64": "aarch64"}

// appimageRuntimePath returns the runtime for arch, downloading it into the
// cache the first time. Tests replace it.
var appimageRuntimePath = func(arch string) (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("no cache directory to download the AppImage runtime into: %w", err)
	}
	v := appimageRuntime.version
	p := filepath.Join(cache, "mygo", "appimage-runtime-"+v, "runtime-"+arch)
	if fetch.Check(p, appimageRuntime.sha256[arch]) {
		return p, nil
	}
	url := "https://github.com/AppImage/type2-runtime/releases/download/" + v + "/runtime-" + arch
	t := con.start("Downloading the AppImage runtime " + v + " for " + arch)
	err = fetch.Cached(context.Background(), downloadFile(t, url, appimageRuntime.sha256[arch]), p)
	if t.end(err, "Downloaded the AppImage runtime "+v+" for "+arch) != nil {
		return "", fmt.Errorf("downloading the AppImage runtime %s: %w", v, err)
	}
	return p, nil
}

// appimageFileName is "<slug>-<version>-linux-<arch>.AppImage", named as
// the archive is.
func appimageFileName(c *Config, goarch string) string {
	return c.slug() + "-" + fsName(c.Version) + "-linux-" + goarch + ".AppImage"
}

// writeAppImage packages the Linux app in stage, the executable name and
// the files next to it, as an AppImage for goarch, and returns its path.
// The AppDir holds the app as installed, AppRun, which runs it, and at its
// root the desktop entry and the icon, which AppImage's tools integrate
// with desktops, and under usr/share the icons and the MIME package, as the
// Debian package installs them.
func writeAppImage(c *Config, stage, name, goarch string, app []string) (_ string, err error) {
	arch, ok := appimageArch[goarch]
	if !ok {
		return "", fmt.Errorf("no AppImage architecture for %s", goarch)
	}
	if c.Icon == "" {
		return "", errors.New(`an AppImage needs the app's icon: set icon in the configuration, or leave "appimage" out of linux.formats`)
	}
	runtimePath, err := appimageRuntimePath(arch)
	if err != nil {
		return "", err
	}
	image := appimageFileName(c, goarch)
	t := con.start("Creating " + image)
	defer func() { t.end(err, "Created "+image) }()

	img, err := os.CreateTemp(stage, ".squashfs-")
	if err != nil {
		return "", err
	}
	defer os.Remove(img.Name())
	defer img.Close()
	sq, err := squashfs.Create(file.New(img, false), 0, 0, 0)
	if err != nil {
		return "", err
	}
	// Finalize leaves its workspace behind.
	defer os.RemoveAll(sq.Workspace())
	d := appDir{fs: sq, perms: map[string]fs.FileMode{".": 0o755}}

	for _, entry := range optEntries(app, name) {
		if err := d.copy(filepath.Join(stage, entry), entry, name, 0); err != nil {
			return "", err
		}
	}
	// A script, not a link to the executable, which then runs by its own
	// name: GTK names the window's WM_CLASS after it, which the desktop
	// entry's StartupWMClass is.
	if err := d.file("AppRun", []byte("#!/bin/sh\nexec \"$APPDIR/"+name+"\" \"$@\"\n"), 0o755); err != nil {
		return "", err
	}
	desktop := linuxDesktopEntry(c, name, name) + "X-AppImage-Version=" + c.Version + "\n"
	if err := d.file(name+".desktop", []byte(desktop), 0o644); err != nil {
		return "", err
	}
	icon, err := os.ReadFile(c.path(c.Icon))
	if err != nil {
		return "", err
	}
	if err := d.file(name+".png", icon, 0o644); err != nil {
		return "", err
	}
	// The icon of the AppImage's file in file managers.
	if err := d.file(".DirIcon", icon, 0o644); err != nil {
		return "", err
	}
	icons, err := linuxIcons(c)
	if err != nil {
		return "", err
	}
	for _, i := range icons {
		if err := d.file(i.dir()+"/"+name+".png", i.png, 0o644); err != nil {
			return "", err
		}
	}
	if xml := mimePackage(c); xml != "" {
		if err := d.file("usr/share/mime/packages/"+name+".xml", []byte(xml), 0o644); err != nil {
			return "", err
		}
	}
	uid, gid := uint32(0), uint32(0)
	if err := sq.Finalize(squashfs.FinalizeOptions{
		Compression: &squashfs.CompressorZstd{},
		// AppImages are not served over NFS.
		NonExportable: true,
		FileUID:       &uid,
		FileGID:       &gid,
		Perms:         d.perms,
	}); err != nil {
		return "", fmt.Errorf("writing the AppImage's squashfs image: %w", err)
	}

	out := filepath.Join(stage, image)
	f, err := os.OpenFile(out, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return "", err
	}
	defer f.Close()
	for _, src := range []string{runtimePath, img.Name()} {
		in, err := os.Open(src)
		if err != nil {
			return "", err
		}
		_, err = io.Copy(f, in)
		in.Close()
		if err != nil {
			return "", err
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	// The mode of an existing file stays as it was.
	return out, os.Chmod(out, 0o755)
}

// appDir writes the AppDir into a squashfs image, with the permissions of
// its files, which the image takes from perms rather than from the files of
// its workspace: Windows keeps none.
type appDir struct {
	fs    *squashfs.FileSystem
	perms map[string]fs.FileMode
}

// dir makes the directory p and its parents.
func (d appDir) dir(p string) error {
	if p == "." || p == "" {
		return nil
	}
	if _, ok := d.perms[p]; ok {
		return nil
	}
	if err := d.dir(path.Dir(p)); err != nil {
		return err
	}
	d.perms[p] = 0o755
	return d.fs.Mkdir(p)
}

// copy copies the file or directory src of the app into the AppDir as p,
// the executable name and the other executables 0755. A link is copied as
// what it links to: Finalize of go-diskfs v1.9.5 reads the targets of
// links in the current directory rather than in its workspace. depth
// counts the links to directories followed, which a loop would follow
// forever.
func (d appDir) copy(src, p, name string, depth int) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	if info.Mode()&fs.ModeSymlink != 0 {
		if info, err = os.Stat(src); err != nil {
			return fmt.Errorf("the AppImage holds what %s links to: %w", src, err)
		}
		if info.IsDir() {
			if depth++; depth > 8 {
				return fmt.Errorf("the AppImage holds what %s links to, which links to directories too deep", src)
			}
		}
	}
	if !info.IsDir() {
		b, err := os.ReadFile(src)
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if info.Mode()&0o111 != 0 || p == name {
			mode = 0o755
		}
		return d.file(p, b, mode)
	}
	if err := d.dir(p); err != nil {
		return err
	}
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if err := d.copy(filepath.Join(src, e.Name()), p+"/"+e.Name(), name, depth); err != nil {
			return err
		}
	}
	return nil
}

// file writes the file p, with its directories.
func (d appDir) file(p string, data []byte, mode fs.FileMode) error {
	if err := d.dir(path.Dir(p)); err != nil {
		return err
	}
	f, err := d.fs.OpenFile(p, os.O_CREATE|os.O_TRUNC|os.O_RDWR)
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		return err
	}
	d.perms[p] = mode
	return f.Close()
}
