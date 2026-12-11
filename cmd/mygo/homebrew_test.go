package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// caskBuild writes disk images of names into a build's directories and
// returns their paths, each holding its own name.
func caskBuild(t *testing.T, names ...string) []string {
	t.Helper()
	dist := t.TempDir()
	var built []string
	for _, n := range names {
		p := filepath.Join(dist, n)
		if err := os.WriteFile(p, []byte(n), 0o644); err != nil {
			t.Fatal(err)
		}
		built = append(built, p)
	}
	return built
}

func caskConfig() *Config {
	return &Config{
		Name:       "Note Pad",
		Version:    "1.2.0",
		Identifier: "com.example.notepad",
		MacOS:      MacOS{MinimumSystemVersion: "13.0", Homebrew: &Homebrew{}},
		Linux:      Linux{Comment: "Take notes"},
		Updates:    &Updates{GitHub: "me/note-pad", TagPrefix: "v", PublicKey: "key"},
	}
}

func TestCask(t *testing.T) {
	c := caskConfig()
	built := caskBuild(t, "note-pad-1.2.0-arm64.dmg", "note-pad-1.2.0-amd64.dmg", "Note Pad.app")
	path, err := writeCask(c, t.TempDir(), built)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(path) != "note-pad.rb" {
		t.Errorf("wrote %s", path)
	}
	armSum, _ := fileSHA256(built[0])
	intelSum, _ := fileSHA256(built[1])
	want := `# The Homebrew cask of Note Pad 1.2.0, written by mygo build.
cask "note-pad" do
  arch arm: "arm64", intel: "amd64"

  version "1.2.0"
  sha256 arm:   "` + armSum + `",
         intel: "` + intelSum + `"

  url "https://github.com/me/note-pad/releases/download/v#{version}/note-pad-#{version}-#{arch}.dmg"
  name "Note Pad"
  desc "Take notes"
  homepage "https://github.com/me/note-pad"

  livecheck do
    url :url
    strategy :github_latest
  end

  auto_updates true
  depends_on macos: :ventura

  app "Note Pad.app"

  zap trash: [
    "~/Library/Application Support/Note Pad",
    "~/Library/Caches/com.example.notepad",
    "~/Library/Caches/Note Pad",
    "~/Library/HTTPStorages/com.example.notepad",
    "~/Library/Logs/Note Pad",
    "~/Library/Preferences/com.example.notepad.plist",
    "~/Library/Saved Application State/com.example.notepad.savedState",
    "~/Library/WebKit/com.example.notepad",
  ]
end
`
	got, _ := os.ReadFile(path)
	if string(got) != want {
		t.Errorf("cask:\n%s\nwant:\n%s", got, want)
	}
	rubySyntax(t, path)
}

func TestCaskVariants(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config func(c *Config)
		dmgs   []string
		has    []string
		hasNot []string
	}{
		{
			name:   "universal",
			dmgs:   []string{"note-pad-1.2.0.dmg"},
			has:    []string{`url "https://github.com/me/note-pad/releases/download/v#{version}/note-pad-#{version}.dmg"`},
			hasNot: []string{"arch arm:", "depends_on arch"},
		},
		{
			name:   "one architecture",
			dmgs:   []string{"note-pad-1.2.0-amd64.dmg"},
			has:    []string{`note-pad-#{version}-amd64.dmg"`, "depends_on arch: :x86_64"},
			hasNot: []string{"arch arm:"},
		},
		{
			name:   "tag prefix",
			config: func(c *Config) { c.Updates.TagPrefix = "desktop/v" },
			dmgs:   []string{"note-pad-1.2.0-arm64.dmg", "note-pad-1.2.0-amd64.dmg"},
			has:    []string{"/download/desktop%2Fv#{version}/", `regex(/^desktop\/v(\d+(?:\.\d+)+)$/i)`, "strategy :github_releases"},
		},
		{
			name: "updates.url",
			config: func(c *Config) {
				c.Updates = &Updates{URL: "https://dl.example.com/note-pad"}
				c.MacOS.Homebrew = &Homebrew{Cask: "notepad", Description: `Notes, "quoted" #{not} interpolated`, Homepage: "https://example.com"}
			},
			dmgs:   []string{"note-pad-1.2.0-arm64.dmg", "note-pad-1.2.0-amd64.dmg"},
			has:    []string{`cask "notepad" do`, `url "https://dl.example.com/note-pad/note-pad-#{version}-#{arch}.dmg"`, `desc "Notes, \"quoted\" \#{not} interpolated"`, `homepage "https://example.com"`},
			hasNot: []string{"livecheck", "auto_updates"},
		},
		{
			name:   "a version not in the URL as it is",
			config: func(c *Config) { c.Version = "1.2.0+build.5" },
			dmgs:   []string{"note-pad-1.2.0+build.5-arm64.dmg", "note-pad-1.2.0+build.5-amd64.dmg"},
			has:    []string{`version "1.2.0+build.5"`, `-#{arch}.dmg"`},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := caskConfig()
			if tc.config != nil {
				tc.config(c)
			}
			path, err := writeCask(c, t.TempDir(), caskBuild(t, tc.dmgs...))
			if err != nil {
				t.Fatal(err)
			}
			b, _ := os.ReadFile(path)
			for _, s := range tc.has {
				if !strings.Contains(string(b), s) {
					t.Errorf("no %s in\n%s", s, b)
				}
			}
			for _, s := range tc.hasNot {
				if strings.Contains(string(b), s) {
					t.Errorf("%s in\n%s", s, b)
				}
			}
			rubySyntax(t, path)
		})
	}

	// Without macos.homebrew, or without disk images, there is no cask.
	c := caskConfig()
	c.MacOS.Homebrew = nil
	if path, err := writeCask(c, t.TempDir(), caskBuild(t, "note-pad-1.2.0.dmg")); path != "" || err != nil {
		t.Errorf("without macos.homebrew: %q, %v", path, err)
	}
	if path, err := writeCask(caskConfig(), t.TempDir(), caskBuild(t, "note-pad-1.2.0-linux-amd64.tar.gz")); path != "" || err != nil {
		t.Errorf("without disk images: %q, %v", path, err)
	}
}

// The cask is published with the disk images, as a file whose name stays
// from version to version.
func TestCaskUploads(t *testing.T) {
	built := caskBuild(t, "note-pad-1.2.0.dmg", "note-pad.rb", "update-darwin-universal.json")
	files, manifests, err := uploads(built)
	if err != nil || !slices.Equal(files, built[:2]) || len(manifests) != 1 {
		t.Errorf("uploads %q, %q, %v", files, manifests, err)
	}
	if h := uploadHeader("note-pad.rb"); h.Get("Cache-Control") != "no-cache" || !strings.HasPrefix(h.Get("Content-Type"), "text/plain") {
		t.Errorf("headers of the cask: %v", h)
	}
}

func TestValidateHomebrew(t *testing.T) {
	for _, tc := range []struct {
		name   string
		config func(c *Config)
		err    string
	}{
		{"valid", func(c *Config) {}, ""},
		{"token", func(c *Config) { c.MacOS.Homebrew.Cask = "Note_Pad" }, "not a cask token"},
		{"no disk image", func(c *Config) { c.MacOS.Formats = []string{"pkg"} }, `needs "dmg"`},
		{"no updates", func(c *Config) { c.Updates = nil }, "needs updates.github or updates.url"},
	} {
		c := caskConfig()
		tc.config(c)
		err := c.validateHomebrew()
		if tc.err == "" && err != nil || tc.err != "" && (err == nil || !strings.Contains(err.Error(), tc.err)) {
			t.Errorf("%s: %v, want %q", tc.name, err, tc.err)
		}
	}
}

// rubySyntax checks the Ruby at path with ruby -c, when there is Ruby.
func rubySyntax(t *testing.T, path string) {
	t.Helper()
	ruby, err := exec.LookPath("ruby")
	if err != nil {
		return
	}
	if out, err := exec.Command(ruby, "-c", path).CombinedOutput(); err != nil {
		t.Errorf("ruby -c: %v\n%s", err, out)
	}
}
