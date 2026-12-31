//go:build linux && !android

package main

import (
	"archive/zip"
	"bytes"
	"encoding/base64"
	"image/color"
	"image/png"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

// A release configuration must never silently produce an unprovisioned IPA.
func TestLinuxIOSBuildSigning(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	for _, tc := range []struct {
		ios  IOS
		want string
	}{
		{IOS{}, "apple-cross"},
		{IOS{Distribution: "unsigned", Team: "TEAM"}, "apple-cross"},
		{IOS{Distribution: "app-store"}, "provisioning"},
		{IOS{Distribution: "ad-hoc"}, "provisioning"},
		{IOS{Team: "TEAM"}, "provisioning"},
		{IOS{ProvisioningProfile: "Release"}, "provisioning"},
	} {
		c := &Config{root: t.TempDir(), IOS: tc.ios}
		c.applyDefaults()
		if _, err := buildIOS(c, buildOptions{}, false); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("ios %+v: got %v, want %q", tc.ios, err, tc.want)
		}
	}
	if _, err := buildIOS(&Config{}, buildOptions{}, true); err == nil || !strings.Contains(err.Error(), "ios/simulator") {
		t.Errorf("simulator: %v", err)
	}
}

func TestLinuxIOSProvisioning(t *testing.T) {
	if _, err := exec.LookPath("openssl"); err != nil {
		t.Skip("needs OpenSSL")
	}
	dir := t.TempDir()
	openssl := func(args ...string) []byte {
		t.Helper()
		cmd := exec.Command("openssl", args...)
		cmd.Dir = dir
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("openssl %s: %v", args[0], err)
		}
		return out
	}
	openssl("req", "-new", "-x509", "-newkey", "rsa:2048", "-nodes", "-subj", "/CN=Test/OU=TEAM", "-keyout", "key.pem", "-out", "cert.pem")
	der := openssl("x509", "-in", "cert.pem", "-outform", "DER")
	openssl("pkcs12", "-export", "-in", "cert.pem", "-inkey", "key.pem", "-out", "test.p12", "-passout", "pass:test-password")
	c := &Config{root: dir, Identifier: "com.example.app", IOS: IOS{
		Team: "TEAM", Distribution: "app-store", ProvisioningProfile: "test.mobileprovision",
	}}
	t.Setenv("MYGO_IOS_CERTIFICATE", c.path("test.p12"))
	t.Setenv("MYGO_IOS_CERTIFICATE_PASSWORD", "test-password")
	info := map[string]any{
		"Name": "Test", "TeamIdentifier": []string{"TEAM"}, "ExpirationDate": time.Now().AddDate(1, 0, 0).UTC().Format(time.RFC3339),
		"DeveloperCertificates": []string{base64.StdEncoding.EncodeToString(der)},
		"Entitlements":          map[string]any{"application-identifier": "TEAM.com.example.*", "keychain-access-groups": []any{"TEAM.*"}},
	}
	sign := func() {
		writeBytes(t, c.path("test.plist"), plistBytes(info))
		openssl("cms", "-sign", "-binary", "-nodetach", "-signer", "cert.pem", "-inkey", "key.pem", "-in", "test.plist", "-outform", "DER", "-out", c.IOS.ProvisioningProfile)
	}
	sign()
	t.Run("publish", func(t *testing.T) {
		ipa := c.path("My App.ipa")
		files := fstest.MapFS{"Payload/App.app/PlugIns/Widget.appex/embedded.mobileprovision": {Data: mustRead(t, c.path(c.IOS.ProvisioningProfile))}}
		pack := func() {
			t.Helper()
			var b bytes.Buffer
			w := zip.NewWriter(&b)
			if err := w.AddFS(files); err != nil {
				t.Fatal(err)
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			writeBytes(t, ipa, b.Bytes())
		}
		pack()
		if err := checkStoreIPA(ipa); err == nil {
			t.Fatal("accepted an extension's profile for an unprovisioned app")
		}
		const main = "Payload/App.app/embedded.mobileprovision"
		info["ProvisionedDevices"] = []string{"device"}
		sign()
		files[main] = &fstest.MapFile{Data: mustRead(t, c.path(c.IOS.ProvisioningProfile))}
		pack()
		if err := checkStoreIPA(ipa); err == nil || !strings.Contains(err.Error(), "ad-hoc") {
			t.Fatalf("ad-hoc IPA: %v", err)
		}
		delete(info, "ProvisionedDevices")
		sign()
		files[main].Data = mustRead(t, c.path(c.IOS.ProvisioningProfile))
		pack()
		if err := checkStoreIPA(ipa); err != nil {
			t.Fatal(err)
		}
		testLinuxStoreUpload(t, ipa)
	})
	bin, _ := exec.LookPath("apple-cross")
	tc := iosToolchain{appleCross: bin}
	reject := func(want string) {
		t.Helper()
		if _, err := tc.crossSigningArgs(c, dir); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("got %v, want %q", err, want)
		}
	}
	c.IOS.Distribution = "ad-hoc"
	reject("expected ad-hoc")
	c.IOS.Distribution = "app-store"
	c.IOS.Team = "OTHER"
	reject("OTHER")
	c.IOS.Team = "TEAM"
	c.Identifier = "org.example.app"
	reject("does not cover")
	c.Identifier = "com.example.app"
	if bin != "" {
		args, err := tc.crossSigningArgs(c, dir)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.Join(args, " "), "test-password") {
			t.Fatal("password in signing arguments")
		}
		ent, err := parsePlist(mustRead(t, c.path("entitlements.plist")))
		if err != nil || ent["application-identifier"] != "TEAM.com.example.app" || ent["keychain-access-groups"].([]any)[0] != "TEAM.com.example.app" {
			t.Fatalf("signed entitlements: %v, %v", ent, err)
		}
		info["DeveloperCertificates"] = []string{"YWJj"}
		sign()
		reject("does not allow the certificate")
	}
	info["ExpirationDate"] = "2000-01-01T00:00:00Z"
	sign()
	reject("expired")
}

// Substitute only the action's network entry point. A rejected upload
// must report Apple's reason without printing the key or GitHub masks.
func testLinuxStoreUpload(t *testing.T, ipa string) {
	t.Helper()
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("needs Python 3")
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"key.p8":          "private test key",
		"bin/apple-cross": "",
		"src/__init__.py": "",
		"src/asc_upload.py": `
import io, os, sys
from urllib.error import HTTPError
def upload_to_testflight(*, artifact_path, key_id, issuer_id, private_key, wait_for_processing, environ):
    assert (artifact_path, key_id, issuer_id) == (os.environ["EXPECTED_IPA"], "KEY1", "issuer")
    assert not wait_for_processing and not environ
    assert private_key not in sys.argv
    print("::add-mask::" + open(private_key).read())
    body = io.BytesIO(b'{"errors":[{"detail":"Build number already used"}]}')
    raise HTTPError("https://example.invalid", 409, "Conflict", {}, body)
`,
	})
	if err := os.Chmod(filepath.Join(dir, "bin/apple-cross"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Join(dir, "bin")+":"+os.Getenv("PATH"))
	t.Setenv("MYGO_ASC_KEY_ID", "KEY1")
	t.Setenv("MYGO_ASC_ISSUER_ID", "issuer")
	t.Setenv("MYGO_ASC_KEY", filepath.Join(dir, "key.p8"))
	t.Setenv("EXPECTED_IPA", ipa)
	err := runPublish([]string{"-platform", "ios", "-file", ipa, dir})
	if err == nil || !strings.Contains(err.Error(), "Build number already used") || strings.Contains(err.Error(), "private test key") {
		t.Fatalf("upload rejection: %v", err)
	}
}

// Exercise the action's asset compiler and IPA writer without an SDK.
func TestAppleCrossUnsignedIPA(t *testing.T) {
	bin, err := exec.LookPath("apple-cross")
	if err != nil {
		t.Skip("apple-cross-action is not installed")
	}
	dir := t.TempDir()
	c := &Config{root: dir, Name: "My App", Icon: "icon.png", IOS: IOS{
		Distribution: "unsigned", LaunchScreen: &IOSLaunchScreen{Background: "#102030", Image: "icon.png"},
	}}
	writeBytes(t, c.path(c.Icon), solidPNG(t, 4, color.White))
	bundle := iosBundlePath(dir, c)
	if err := os.Mkdir(bundle, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bundle, "My App"), []byte("app"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := []byte("custom manifest")
	writeBytes(t, filepath.Join(bundle, "PrivacyInfo.xcprivacy"), manifest)
	ipa := filepath.Join(dir, "test.ipa")
	tc := iosToolchain{appleCross: bin}
	info, err := tc.compileAssets(c, dir, bundle)
	if err != nil {
		t.Fatal(err)
	}
	if info["CFBundleIcons"] == nil {
		t.Errorf("compiled icon keys missing from %v", info)
	}
	if err := tc.packCrossIPA(c, dir, bundle, ipa, nil); err != nil {
		t.Fatal(err)
	}
	z, err := zip.OpenReader(ipa)
	if err != nil {
		t.Fatal(err)
	}
	defer z.Close()
	const app = "Payload/My App.app/"
	if info, err := fs.Stat(z, app+"Assets.car"); err != nil || info.Size() == 0 {
		t.Errorf("launch assets: %v, %v", info, err)
	}
	icon, err := fs.ReadFile(z, app+"AppIcon60x60@3x.png")
	if err != nil {
		t.Fatal(err)
	}
	if cfg, err := png.DecodeConfig(bytes.NewReader(icon)); err != nil || cfg.Width != 180 || cfg.Height != 180 {
		t.Errorf("3x icon: %v, %v", cfg, err)
	}
	if got, err := fs.ReadFile(z, app+"PrivacyInfo.xcprivacy"); err != nil || !bytes.Equal(got, manifest) {
		t.Errorf("manifest: %q, %v", got, err)
	}
	if info, err := fs.Stat(z, app+"My App"); err != nil || info.Mode()&0o111 == 0 {
		t.Errorf("executable: %v, %v", info, err)
	}
	for _, file := range z.File {
		if strings.Contains(file.Name, "_CodeSignature") || strings.HasSuffix(file.Name, ".mobileprovision") {
			t.Errorf("unsigned IPA contains %s", file.Name)
		}
	}
}
