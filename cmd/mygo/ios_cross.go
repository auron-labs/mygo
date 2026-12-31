package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// apple-cross-action v2 exports the device SDK and compiler wrappers from
// "apple-cross env". Its xcrun shim falls back to the macOS SDK when the
// iOS SDK is missing. The minimal stubs also have a UIKit framework,
// but lack the module map Swift needs.
func (t *iosToolchain) findAppleCross() error {
	const setup = "put apple-cross-action's bin on PATH, run apple-cross setup with --enable-ios --install-swift, then load apple-cross env"
	bin, err := exec.LookPath("apple-cross")
	if err != nil {
		return fmt.Errorf("%s: %w", setup, err)
	}
	for _, tool := range []string{"ios-arm64-clang", "ios-arm64-clang++", "ios-arm64-swiftc", "llvm-ar", "xcrun", "python3"} {
		if _, err := exec.LookPath(tool); err != nil {
			return fmt.Errorf("%s: %w", setup, err)
		}
	}
	sdk := os.Getenv("IPHONEOS_SDKROOT")
	if !filepath.IsAbs(sdk) {
		return fmt.Errorf("missing absolute IPHONEOS_SDKROOT: %s", setup)
	}
	if _, err := os.Stat(filepath.Join(sdk, "System/Library/Frameworks/UIKit.framework/Modules/module.modulemap")); err != nil {
		return fmt.Errorf("apple-cross-action needs the full iOS SDK: %w", err)
	}
	t.appleCross, t.sdk = bin, sdk
	return nil
}

func (t *iosToolchain) setupAppleCross(c *Config) error {
	o := c.IOS
	provision := o.Distribution != "" || o.Team != "" || o.ProvisioningProfile != ""
	if provision && o.Distribution != "unsigned" && !strings.HasSuffix(o.ProvisioningProfile, ".mobileprovision") {
		return errors.New("Linux signing needs ios.provisioningProfile set to a .mobileprovision file")
	}
	if o.DarkIcon != "" || o.TintedIcon != "" {
		return errors.New("ios.darkIcon and ios.tintedIcon require Xcode on macOS")
	}
	if len(o.Extensions) != 0 {
		return errors.New("ios.extensions require Xcode on macOS")
	}
	return t.findAppleCross()
}

// The v2 CLI exposes package-ipa, but its asset compiler and its ZIP
// writer without signing are only available as Python modules.
func (t *iosToolchain) crossPython(code string, args ...string) ([]byte, error) {
	bin, err := filepath.EvalSymlinks(t.appleCross)
	if err != nil {
		return nil, err
	}
	root := filepath.Dir(filepath.Dir(bin))
	const imports = "import sys, json\nfrom pathlib import Path\nsys.path.insert(0, sys.argv[1])\n"
	cmd := exec.Command("python3", append([]string{"-I", "-c", imports + code, root}, args...)...)
	out, err := cmd.Output()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return nil, fmt.Errorf("apple-cross: %w\n%s", err, bytes.TrimSpace(exit.Stderr))
	}
	return out, err
}

func (t *iosToolchain) appleCrossAssets(catalog, bundle string) (map[string]any, error) {
	out, err := t.crossPython(`
from src.xcassets_compiler import compile_xcassets
from src.package_ios import stage_ios_app_icons
assets = compile_xcassets(sys.argv[2], sys.argv[3], platform="ios")
if assets["icon_path"]:
    # compile_xcassets copies the full-size PNG to every slot without Pillow.
    stage_ios_app_icons(assets["icon_path"], Path(sys.argv[3]))
print(json.dumps(assets["plist_keys"]))
`, catalog, bundle)
	if err != nil {
		return nil, fmt.Errorf("compile iOS assets: %w", err)
	}
	var keys map[string]any
	if err := json.Unmarshal(out, &keys); err != nil {
		return nil, fmt.Errorf("apple-cross asset keys: %w", err)
	}
	return keys, nil
}

// Check the CMS signature over the profile. Apple validates its chain
// of trust on installation or submission.
func readCrossProfile(path string, r io.Reader) (*profile, error) {
	cmd := exec.Command("openssl", "cms", "-verify", "-inform", "DER", "-binary", "-noverify")
	cmd.Stdin = r
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("cannot decode signed provisioning profile %s: %w", path, err)
	}
	info, err := parsePlist(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	js, err := json.Marshal(info)
	if err != nil {
		return nil, err
	}
	p, err := decodeProfile(path, js)
	if err != nil {
		return nil, err
	}
	if !p.expires.After(time.Now()) {
		return nil, fmt.Errorf("provisioning profile %q expired on %s", p.name, p.expires.Format(time.DateOnly))
	}
	return p, nil
}

// Linux has no keychain or installed profile database. Check the explicit
// profile and PKCS#12 identity before asking apple-cross to sign with them.
func (t *iosToolchain) crossSigningArgs(c *Config, work string) ([]string, error) {
	o := c.IOS
	if o.Distribution == "unsigned" {
		return nil, nil
	}
	if o.ProvisioningProfile == "" {
		return []string{"--codesign-identity", "adhoc"}, nil
	}
	p12 := os.Getenv("MYGO_IOS_CERTIFICATE")
	if p12 == "" || os.Getenv("MYGO_IOS_CERTIFICATE_PASSWORD") == "" {
		return nil, errors.New("Linux signing needs the path to a .p12 in MYGO_IOS_CERTIFICATE and its password in MYGO_IOS_CERTIFICATE_PASSWORD")
	}
	if _, err := os.Stat(p12); err != nil {
		return nil, fmt.Errorf("MYGO_IOS_CERTIFICATE: %w", err)
	}
	path := c.path(o.ProvisioningProfile)
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p, err := readCrossProfile(path, f)
	if err != nil {
		return nil, err
	}
	dist := or(o.Distribution, "app-store")
	switch {
	case p.kind != dist:
		return nil, fmt.Errorf("provisioning profile %q is for %s, expected %s", p.name, p.kind, dist)
	case p.team == "":
		return nil, fmt.Errorf("provisioning profile %q has no team", p.name)
	case o.Team != "" && p.team != o.Team:
		return nil, fmt.Errorf("provisioning profile %q has team %q, expected %q", p.name, p.team, o.Team)
	case p.matches("", c.Identifier) == 0:
		return nil, fmt.Errorf("provisioning profile %q does not cover %s", p.name, c.Identifier)
	}
	out, err := t.crossPython(`
import os
from src.package_macos import inspect_p12_identities
ids = inspect_p12_identities(sys.argv[2], p12_password=os.environ["MYGO_IOS_CERTIFICATE_PASSWORD"])
print(json.dumps([i["sha1"].upper() for i in ids if i["has_private_key"]]))
`, p12)
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := json.Unmarshal(out, &ids); err != nil {
		return nil, fmt.Errorf("inspect MYGO_IOS_CERTIFICATE: %w", err)
	}
	if len(ids) == 0 {
		return nil, errors.New("no signing identity in MYGO_IOS_CERTIFICATE: check the password and that the .p12 includes the private key")
	}
	i := slices.IndexFunc(ids, func(id string) bool { return slices.Contains(p.certs, id) })
	if i < 0 {
		return nil, fmt.Errorf("provisioning profile %q does not allow the certificate in MYGO_IOS_CERTIFICATE", p.name)
	}
	ent, err := p.signingEntitlements(c)
	if err != nil {
		return nil, err
	}
	// A profile may allow every keychain group under its prefix. The
	// executable must claim a concrete group.
	if groups, ok := ent["keychain-access-groups"].([]any); ok {
		for i, group := range groups {
			if group == p.appIDPrefix()+".*" {
				groups[i] = ent["application-identifier"]
			}
		}
	}
	entPath := filepath.Join(work, "entitlements.plist")
	if err := os.WriteFile(entPath, plistBytes(ent), 0o600); err != nil {
		return nil, err
	}
	logf("Signing with %q (%s, team %s)", p.name, p.kind, p.team)
	return []string{"--codesign-identity", "certificate", "--p12-file", p12, "--cert-sha1", ids[i],
		"--mobileprovision-file", path, "--entitlements-path", entPath, "--preserve-raw-entitlements"}, nil
}

// Check the artifact, not the project settings: -file may come from a
// separate build machine, and a local signature has no profile at all.
func checkStoreIPA(ipa string) error {
	z, err := zip.OpenReader(ipa)
	if err != nil {
		return fmt.Errorf("%s: %w", ipa, err)
	}
	defer z.Close()
	profiles, err := fs.Glob(z, "Payload/*.app/embedded.mobileprovision")
	if err != nil {
		return err
	}
	if len(profiles) != 1 {
		return fmt.Errorf("%s needs an app signed with an App Store provisioning profile (ios.distribution: app-store)", ipa)
	}
	f, err := z.Open(profiles[0])
	if err != nil {
		return err
	}
	defer f.Close()
	p, err := readCrossProfile(profiles[0], f)
	if err != nil {
		return err
	}
	if p.kind != "app-store" {
		return fmt.Errorf("provisioning profile %q is for %s, expected app-store", p.name, p.kind)
	}
	return nil
}

// Publishing needs the action checkout alone, without the SDK or Swift.
// Call the uploader directly so GitHub Action inputs cannot override the
// selected artifact, credentials, build number or TestFlight groups.
func uploadAppStoreLinux(ipa string, k ascCredentials) error {
	if err := checkStoreIPA(ipa); err != nil {
		return err
	}
	if _, err := os.Stat(k.keyPath); err != nil {
		return fmt.Errorf("MYGO_ASC_KEY: %w", err)
	}
	bin, err := exec.LookPath("apple-cross")
	if err != nil {
		return fmt.Errorf("put apple-cross-action v2's bin on PATH: %w", err)
	}
	tc := iosToolchain{appleCross: bin}
	_, err = tc.crossPython(`
import os
from urllib.error import HTTPError
from src.asc_upload import upload_to_testflight
try:
    upload_to_testflight(artifact_path=sys.argv[2], key_id=os.environ["MYGO_ASC_KEY_ID"],
        issuer_id=os.environ["MYGO_ASC_ISSUER_ID"], private_key=os.environ["MYGO_ASC_KEY"],
        environ={}, wait_for_processing=False)
except HTTPError as e:
    try:
        errors = json.load(e).get("errors", [])
        details = [item.get("detail") or item.get("title") for item in errors]
    except ValueError:
        details = []
    sys.exit(f"App Store Connect HTTP {e.code}: " + ("; ".join(filter(None, details)) or e.reason))
except Exception as e:
    sys.exit(f"App Store Connect: {e}")
`, ipa)
	return err
}

func (t *iosToolchain) packCrossIPA(c *Config, work, bundle, ipa string, signing []string) error {
	if c.IOS.Distribution == "unsigned" {
		logf("Not signing: ios.distribution is unsigned")
		_, err := t.crossPython(`
from src.package_ios import pack_ipa_zip
pack_ipa_zip(Path(sys.argv[2]), Path(sys.argv[3]))
`, bundle, ipa)
		return err
	}
	// package-ipa recreates <app-name>.app in its output directory. Keep
	// that separate from the bundle MyGo has just assembled.
	args := []string{"package-ipa", "--app-name=" + c.executableName(), "--bundle-id=" + c.Identifier,
		"--app-bundle", bundle, "--output-dir", filepath.Join(work, "ipa"), "--ipa-out", ipa,
		"--min-ios-version", t.minimumVersion, "--short-version", c.Version, "--version", c.IOS.buildNumber(c.Version),
		"--check-linkage"}
	cmd := exec.Command(t.appleCross, append(args, signing...)...)
	// v2 otherwise picks up unrelated App Store credentials even in adhoc
	// mode. Keep secrets out of argv and captured GitHub add-mask output.
	password := ""
	if c.IOS.ProvisioningProfile == "" {
		logf("Signing locally without a provisioning profile. Sign the IPA again before installing it on a device.")
	} else {
		password = os.Getenv("MYGO_IOS_CERTIFICATE_PASSWORD")
	}
	cmd.Env = append(os.Environ(), "APPSTORE_CERTIFICATES_FILE_BASE64=", "APPSTORE_CERTIFICATES_PASSWORD="+password, "GITHUB_ACTIONS=false")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("apple-cross package-ipa: %w\n%s", err, bytes.TrimSpace(out))
	}
	return nil
}
