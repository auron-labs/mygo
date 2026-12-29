// Capture writes the profile of the booted simulator or emulator, or of the
// Android device adb reaches, into the table of package devices: it builds
// devices/capture/app, launches it, and reads what it logs. Run it from the
// repository's root, again after a system update, and review the table's
// diff:
//
//	go run ./devices/capture -platform android -name "Pixel 9"
//	go run ./devices/capture -platform ios -name "iPhone 17"
//
// iOS needs Xcode and a booted simulator; Android the SDK and NDK (as mygo
// build -platform android does) and one device or emulator, or -device.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/auron-labs/mygo/devices"
)

const (
	app        = "./devices/capture/app"
	identifier = "dev.mygo.capture"
	marker     = "mygo-device: "
)

// host is the simulator, emulator or device to capture.
type host interface {
	// capture builds the app, launches it and returns what follows its
	// output.
	capture(ctx context.Context) (profile devices.Profile, output io.ReadCloser, err error)
}

func main() {
	log.SetFlags(0)
	platform := flag.String("platform", "", `"ios" or "android"`)
	name := flag.String("name", "", "the profile's name (default: the simulator's, or the emulator's AVD)")
	device := flag.String("device", "", "the simulator's UDID (default: booted) or adb's serial")
	table := flag.String("table", filepath.Join("devices", "profiles.json"), "the table to write")
	flag.Parse()

	var h host
	switch *platform {
	case "ios":
		h = simulator{udid: *device}
	case "android":
		h = android{serial: *device}
	default:
		log.Fatal(`-platform must be "ios" or "android"`)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	p, output, err := h.capture(ctx)
	if err != nil {
		log.Fatal(err)
	}
	err = read(&p, output)
	output.Close()
	if err != nil {
		log.Fatal(err)
	}
	if *name != "" {
		p.Name = *name
	}
	p.Platform, p.Source = *platform, devices.Captured
	if err := write(*table, p); err != nil {
		log.Fatal(err)
	}
	log.Printf("wrote %q to %s", p.Name, *table)
}

// read takes the app's report into p, passing on what it says before it.
func read(p *devices.Profile, output io.Reader) error {
	lines := bufio.NewScanner(output)
	for lines.Scan() {
		_, text, ok := strings.Cut(lines.Text(), marker)
		if !ok {
			continue
		}
		if !strings.HasPrefix(text, "{") {
			log.Print(marker, text)
			continue
		}
		if err := json.Unmarshal([]byte(text), p); err != nil {
			return fmt.Errorf("read the app's report %q: %w", text, err)
		}
		if _, ok := p.Screens[devices.Bare]; !ok {
			return errors.New("the app reported no bare screen")
		}
		return nil
	}
	return errors.Join(errors.New("the app logged no report"), lines.Err())
}

// write puts p in the table, in place of the profile of its name.
func write(path string, p devices.Profile) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var all []devices.Profile
	if err := json.Unmarshal(data, &all); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if i := slices.IndexFunc(all, func(o devices.Profile) bool { return strings.EqualFold(o.Name, p.Name) }); i >= 0 {
		all[i] = p
	} else {
		all = append(all, p)
	}
	data, err = json.MarshalIndent(all, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o644)
}

// run runs a command, its output shown.
func run(ctx context.Context, name string, args ...string) error {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return nil
}

// output runs a command and returns what it prints.
func output(ctx context.Context, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("%s %s: %w", name, strings.Join(args, " "), err)
	}
	return strings.TrimSpace(string(out)), nil
}

// stream is what a command prints as it runs. Close ends the command.
type stream struct {
	io.Reader
	cmd *exec.Cmd
}

func (s stream) Close() error {
	s.cmd.Process.Kill()
	s.cmd.Wait()
	return nil
}

// follow starts a command that prints the app's log as it comes.
func follow(ctx context.Context, name string, args ...string) (io.ReadCloser, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Stderr = os.Stderr
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return stream{out, cmd}, nil
}

type android struct{ serial string }

func (a android) capture(ctx context.Context) (devices.Profile, io.ReadCloser, error) {
	var p devices.Profile
	adb := func(args ...string) []string {
		if a.serial != "" {
			return append([]string{"-s", a.serial}, args...)
		}
		return args
	}
	prop := func(name string) (string, error) { return output(ctx, "adb", adb("shell", "getprop", name)...) }
	abi, err := prop("ro.product.cpu.abi")
	if err != nil {
		return p, nil, err
	}
	arch, ok := map[string]string{"arm64-v8a": "arm64", "x86_64": "amd64", "armeabi-v7a": "arm"}[abi]
	if !ok {
		return p, nil, fmt.Errorf("no build for the ABI %q", abi)
	}
	release, err := prop("ro.build.version.release")
	if err != nil {
		return p, nil, err
	}
	api, err := prop("ro.build.version.sdk")
	if err != nil {
		return p, nil, err
	}
	model, err := prop("ro.product.model")
	if err != nil {
		return p, nil, err
	}
	p.Name, p.OS = model, release
	p.From = fmt.Sprintf("captured on %s, Android %s (API %s)", model, release, api)
	// An emulator names its AVD, whose first line it is, before "OK".
	if avd, err := output(ctx, "adb", adb("emu", "avd", "name")...); err == nil && avd != "" {
		avd, _, _ = strings.Cut(avd, "\n")
		p.Name = strings.TrimSpace(avd)
		p.From = fmt.Sprintf("captured on the emulator (AVD %s, %s), Android %s (API %s)", p.Name, abi, release, api)
	}

	dist := filepath.Join(app, "dist", "android")
	if err := os.RemoveAll(dist); err != nil {
		return p, nil, err
	}
	if err := run(ctx, "go", "run", "./cmd/mygo", "build", "-platform", "android/"+arch, app); err != nil {
		return p, nil, err
	}
	apks, err := filepath.Glob(filepath.Join(dist, "*.apk"))
	if err != nil || len(apks) != 1 {
		return p, nil, fmt.Errorf("want one APK in %s, have %v", dist, apks)
	}
	for _, args := range [][]string{
		{"install", "-r", apks[0]},
		// An emulator has a keyboard of its own, which keeps the screen's
		// away.
		{"shell", "settings", "put", "secure", "show_ime_with_hard_keyboard", "1"},
		{"shell", "am", "force-stop", identifier},
		{"logcat", "-c"},
	} {
		if err := run(ctx, "adb", adb(args...)...); err != nil {
			return p, nil, err
		}
	}
	if err := run(ctx, "adb", adb("shell", "monkey", "-p", identifier, "-c", "android.intent.category.LAUNCHER", "1")...); err != nil {
		return p, nil, err
	}
	// The log was cleared above, so what the app says from its start is
	// there.
	log, err := follow(ctx, "adb", adb("logcat", "-s", "mygo:*")...)
	return p, log, err
}

type simulator struct{ udid string }

func (s simulator) capture(ctx context.Context) (devices.Profile, io.ReadCloser, error) {
	var p devices.Profile
	udid := s.udid
	if udid == "" {
		udid = "booted"
	}
	list, err := output(ctx, "xcrun", "simctl", "list", "devices", "booted", "-j")
	if err != nil {
		return p, nil, err
	}
	var booted struct {
		Devices map[string][]struct{ Name, UDID string } `json:"devices"`
	}
	if err := json.Unmarshal([]byte(list), &booted); err != nil {
		return p, nil, fmt.Errorf("read simctl's devices: %w", err)
	}
	for runtime, list := range booted.Devices {
		for _, d := range list {
			if udid != "booted" && d.UDID != udid {
				continue
			}
			// A runtime is as com.apple.CoreSimulator.SimRuntime.iOS-26-0.
			_, version, ok := strings.Cut(runtime, ".iOS-")
			if !ok {
				continue
			}
			p.Name, p.OS = d.Name, strings.ReplaceAll(version, "-", ".")
			p.From = fmt.Sprintf("captured on the %s simulator, iOS %s", d.Name, p.OS)
			udid = d.UDID
		}
	}
	if p.Name == "" {
		return p, nil, errors.New("no booted iOS simulator (xcrun simctl boot <udid>)")
	}

	if err := run(ctx, "go", "run", "./cmd/mygo", "build", "-platform", "ios/simulator", app); err != nil {
		return p, nil, err
	}
	bundle := filepath.Join(app, "dist", "ios-simulator", "Capture.app")
	if err := run(ctx, "xcrun", "simctl", "install", udid, bundle); err != nil {
		return p, nil, err
	}
	// The app may run already, from the last capture; terminate fails when
	// it doesn't.
	_ = exec.CommandContext(ctx, "xcrun", "simctl", "terminate", udid, identifier).Run()
	log, err := follow(ctx, "xcrun", "simctl", "spawn", udid, "log", "stream", "--style", "compact",
		"--predicate", `eventMessage CONTAINS "`+strings.TrimSpace(marker)+`"`)
	if err != nil {
		return p, nil, err
	}
	if err := run(ctx, "xcrun", "simctl", "launch", udid, identifier); err != nil {
		log.Close()
		return p, nil, err
	}
	return p, log, nil
}
