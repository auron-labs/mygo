package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Homebrew configures the Homebrew cask of the app, which mygo build writes
// next to the disk images, as <cask>.rb, and -upload publishes with them.
// Committing it to a tap is up to CI, once the release is published: the
// cask's URLs are the release's, which a draft does not serve.
type Homebrew struct {
	// Cask is the cask's token, which brew install --cask takes (default:
	// the slug).
	Cask string `json:"cask"`
	// Description is the cask's desc, a short description of the app
	// (default: linux.comment).
	Description string `json:"description"`
	// Homepage is the cask's homepage (default: homepage in package.json,
	// else the repository of updates.github).
	Homepage string `json:"homepage"`
}

// caskToken returns the cask's token.
func (c *Config) caskToken() string {
	if c.MacOS.Homebrew != nil && c.MacOS.Homebrew.Cask != "" {
		return c.MacOS.Homebrew.Cask
	}
	return c.slug()
}

// validateHomebrew checks macos.homebrew: the cask points at the disk
// images where updates are published.
func (c *Config) validateHomebrew() error {
	h := c.MacOS.Homebrew
	if h == nil {
		return nil
	}
	if h.Cask != "" && !slugRe.MatchString(h.Cask) {
		return fmt.Errorf("macos.homebrew.cask %q is not a cask token (lower-case letters and digits, with single hyphens between them)", h.Cask)
	}
	if !c.MacOS.builds("dmg") {
		return errors.New("macos.homebrew needs \"dmg\" in macos.formats: the cask installs the app from its disk image")
	}
	if c.Updates == nil || c.Updates.GitHub == "" && c.Updates.URL == "" {
		return errors.New("macos.homebrew needs updates.github or updates.url, where the cask downloads the disk images from")
	}
	return nil
}

// macOSNames are Homebrew's symbols of the macOS versions, for the cask's
// depends_on macos.
var macOSNames = map[string]string{
	"11": "big_sur", "12": "monterey", "13": "ventura", "14": "sonoma", "15": "sequoia", "26": "tahoe",
}

// caskDMGs are the disk images of a build that its cask installs from.
type caskDMGs struct {
	arm, intel, universal string // paths, "" when the build has none
}

// findCaskDMGs finds the disk images of macOS among the artifacts of a build.
func findCaskDMGs(c *Config, built []string) caskDMGs {
	var d caskDMGs
	for _, a := range built {
		switch filepath.Base(a) {
		case dmgFileName(c, "arm64"):
			d.arm = a
		case dmgFileName(c, "amd64"):
			d.intel = a
		case dmgFileName(c, "universal"):
			d.universal = a
		}
	}
	return d
}

// writeCask writes the Homebrew cask of the disk images among built into
// dir, as <cask>.rb, and returns its path, or "" without macos.homebrew or
// disk images.
func writeCask(c *Config, dir string, built []string) (string, error) {
	if c.MacOS.Homebrew == nil {
		return "", nil
	}
	d := findCaskDMGs(c, built)
	if d.arm == "" && d.intel == "" && d.universal == "" {
		if slices.ContainsFunc(built, func(a string) bool { return strings.HasSuffix(a, ".app") }) {
			warnf("Not writing the Homebrew cask: the build made no disk image")
		}
		return "", nil
	}
	cask, err := renderCask(c, d)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, c.caskToken()+".rb")
	if err := os.WriteFile(path, []byte(cask), 0o644); err != nil {
		return "", err
	}
	return path, nil
}

// renderCask renders the cask of the disk images d.
func renderCask(c *Config, d caskDMGs) (string, error) {
	h := c.MacOS.Homebrew
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("# The Homebrew cask of %s %s, written by mygo build.", c.Name, c.Version)
	line("cask %s do", rubyString(c.caskToken()))

	// Both architectures share a URL but for the architecture in the name
	// of the disk image; a universal one serves both; with one, the cask
	// installs on that architecture alone.
	var arch, url string
	var sums [][2]string // sha256 lines: the key ("" for none) and the sum
	switch {
	case d.arm != "" && d.intel != "":
		arch = `  arch arm: "arm64", intel: "amd64"`
		url = caskURL(c, "arm64")
		url = strings.TrimSuffix(url, "-arm64.dmg") + "-#{arch}.dmg"
		armSum, err := fileSHA256(d.arm)
		if err != nil {
			return "", err
		}
		intelSum, err := fileSHA256(d.intel)
		if err != nil {
			return "", err
		}
		sums = [][2]string{{"arm", armSum}, {"intel", intelSum}}
	case d.universal != "":
		url = caskURL(c, "universal")
		sum, err := fileSHA256(d.universal)
		if err != nil {
			return "", err
		}
		sums = [][2]string{{"", sum}}
	default:
		goarch, dmg := "arm64", d.arm
		if dmg == "" {
			goarch, dmg = "amd64", d.intel
		}
		warnf("The Homebrew cask installs on %s alone: the build has no disk image for the other architecture, nor a universal one", goarch)
		url = caskURL(c, goarch)
		sum, err := fileSHA256(dmg)
		if err != nil {
			return "", err
		}
		sums = [][2]string{{"", sum}}
	}
	if arch != "" {
		line("%s\n", arch)
	}
	line("  version %s", rubyString(c.Version))
	if len(sums) == 2 {
		line("  sha256 arm:   %s,\n         intel: %s", rubyString(sums[0][1]), rubyString(sums[1][1]))
	} else {
		line("  sha256 %s", rubyString(sums[0][1]))
	}
	line("")
	line("  url %s", rubyInterpolated(url))
	line("  name %s", rubyString(c.Name))
	desc := h.Description
	if desc == "" {
		desc = c.Linux.Comment
	}
	if desc != "" {
		line("  desc %s", rubyString(desc))
	}
	homepage := h.Homepage
	if homepage == "" {
		homepage = archURL(c)
	}
	if homepage != "" {
		line("  homepage %s", rubyString(homepage))
	}
	if u := c.Updates; u.GitHub != "" {
		line("")
		line("  livecheck do")
		line("    url :url")
		if u.tagged() {
			// The repository's latest release may be another's.
			prefix := strings.ReplaceAll(regexp.QuoteMeta(u.TagPrefix), "/", `\/`)
			line("    regex(/^%s(\\d+(?:\\.\\d+)+)$/i)", prefix)
			line("    strategy :github_releases")
		} else {
			line("    strategy :github_latest")
		}
		line("  end")
	}
	line("")
	// The app updates itself, which Homebrew then leaves to it.
	if c.Updates.PublicKey != "" {
		line("  auto_updates true")
	}
	if d.universal == "" && len(sums) == 1 {
		if d.arm != "" {
			line("  depends_on arch: :arm64")
		} else {
			line("  depends_on arch: :x86_64")
		}
	}
	major, _, _ := strings.Cut(c.MacOS.MinimumSystemVersion, ".")
	if name, ok := macOSNames[major]; ok {
		// Homebrew reads a version as "or later".
		line("  depends_on macos: :%s", name)
	}
	line("")
	line("  app %s", rubyString(c.executableName()+".app"))
	line("")
	// What the app and its webview keep: PathUserData, PathCache and
	// PathLogs are named after the app, WebKit's data and the preferences
	// after its identifier.
	trash := []string{
		"~/Library/Application Support/" + c.Name,
		"~/Library/Caches/" + c.Name,
		"~/Library/Logs/" + c.Name,
	}
	if id := c.Identifier; id != "" {
		trash = append(trash,
			"~/Library/Caches/"+id,
			"~/Library/HTTPStorages/"+id,
			"~/Library/Preferences/"+id+".plist",
			"~/Library/Saved Application State/"+id+".savedState",
			"~/Library/WebKit/"+id,
		)
	}
	// In the order of brew style, which ignores case.
	slices.SortFunc(trash, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	trash = slices.Compact(trash)
	line("  zap trash: [")
	for _, t := range trash {
		line("    %s,", rubyString(t))
	}
	line("  ]")
	line("end")
	return b.String(), nil
}

// caskURL returns the URL of the disk image of goarch, with its version
// spelled #{version} where it is the cask's.
func caskURL(c *Config, goarch string) string {
	u := c.updateFile(dmgFileName(c, goarch), false)
	if v := url.PathEscape(c.Version); v == c.Version && fsName(c.Version) == c.Version {
		u = strings.ReplaceAll(u, v, "#{version}")
	}
	return u
}

// rubyString quotes s as a Ruby string literal, in which nothing is
// interpolated.
func rubyString(s string) string {
	return strings.ReplaceAll(strconv.Quote(s), "#", `\#`)
}

// rubyInterpolated quotes s, whose #{version} and #{arch} are Ruby's, as a
// Ruby string literal.
func rubyInterpolated(s string) string {
	q := rubyString(s)
	for _, v := range []string{"version", "arch"} {
		q = strings.ReplaceAll(q, `\#{`+v+`}`, "#{"+v+"}")
	}
	return q
}
