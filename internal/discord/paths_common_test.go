package discord

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/betterdiscord/cli/internal/models"
)

// writeAppAsar creates a resources dir seeded with an app.asar.
func writeAppAsar(t *testing.T, resourcesDir string) {
	t.Helper()
	if err := os.MkdirAll(resourcesDir, 0755); err != nil {
		t.Fatalf("Failed to create resources dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(resourcesDir, "app.asar"), []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to write app.asar: %v", err)
	}
}

// writeInjectedResources creates a resources dir in the *injected* state:
// app.asar has been renamed to betterdiscord.app.asar and a shadow app/ exists.
func writeInjectedResources(t *testing.T, resourcesDir string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(resourcesDir, "app"), 0755); err != nil {
		t.Fatalf("Failed to create app dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(resourcesDir, "betterdiscord.app.asar"), []byte("preserved"), 0644); err != nil {
		t.Fatalf("Failed to write preserved asar: %v", err)
	}
	if err := os.WriteFile(filepath.Join(resourcesDir, "app", "index.js"), []byte("// bd"), 0644); err != nil {
		t.Fatalf("Failed to write index.js: %v", err)
	}
}

// Regression: an install stays resolvable after injection (app.asar renamed to
// betterdiscord.app.asar). If it didn't, users couldn't repair or uninstall it.
func TestValidateWindowsStyleInstall_ResolvesInjected(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")
	resources := filepath.Join(root, "app-1.0.9002", "resources")
	writeInjectedResources(t, resources) // no app.asar, only betterdiscord.app.asar

	result := validateWindowsStyleInstall(root)
	if result == nil {
		t.Fatalf("injected install must still resolve for %s", root)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestResolveResources_InjectedResourcesDir(t *testing.T) {
	// Browsing/uninstalling straight to an injected resources dir must resolve.
	resources := filepath.Join(t.TempDir(), "resources")
	writeInjectedResources(t, resources)

	if got := resolveResources(resources); got != resources {
		t.Errorf("resolveResources(injected) = %q, expected %q", got, resources)
	}
}

func TestValidateWindowsStyleInstall_FromDiscordRoot(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")
	resources := filepath.Join(root, "app-1.0.9002", "resources")
	writeAppAsar(t, resources)

	result := validateWindowsStyleInstall(root)
	if result == nil {
		t.Fatalf("Expected install for %s", root)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestValidateWindowsStyleInstall_PicksLatestVersion(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")
	// An older leftover version dir plus the current one.
	writeAppAsar(t, filepath.Join(root, "app-1.0.9002", "resources"))
	latest := filepath.Join(root, "app-1.0.10000", "resources")
	writeAppAsar(t, latest)

	result := validateWindowsStyleInstall(root)
	if result == nil {
		t.Fatalf("Expected install for %s", root)
	}
	if result.ResourcesPath != latest {
		t.Errorf("ResourcesPath = %s, expected latest %s", result.ResourcesPath, latest)
	}
}

func TestValidateWindowsStyleInstall_FromAppFolder(t *testing.T) {
	tmpDir := t.TempDir()
	versionDir := filepath.Join(tmpDir, "Discord", "app-1.0.9002")
	resources := filepath.Join(versionDir, "resources")
	writeAppAsar(t, resources)

	result := validateWindowsStyleInstall(versionDir)
	if result == nil {
		t.Fatalf("Expected install for %s", versionDir)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestValidateWindowsStyleInstall_FromResourcesFolder(t *testing.T) {
	resources := filepath.Join(t.TempDir(), "resources")
	writeAppAsar(t, resources)

	result := validateWindowsStyleInstall(resources)
	if result == nil {
		t.Fatalf("Expected install for %s", resources)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestValidateWindowsStyleInstall_MissingAsar(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")
	// resources dir exists but has no app.asar.
	if err := os.MkdirAll(filepath.Join(root, "app-1.0.9002", "resources"), 0755); err != nil {
		t.Fatalf("Failed to create resources dir: %v", err)
	}

	if result := validateWindowsStyleInstall(root); result != nil {
		t.Fatalf("Expected no install when app.asar is missing")
	}
}

func TestValidateUnixStyleInstall_FromChannelRoot(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "discord")
	resources := filepath.Join(root, "app-0.0.90", "resources")
	writeAppAsar(t, resources)

	result := validateUnixStyleInstall(root, true, true)
	if result == nil {
		t.Fatalf("Expected install for %s", root)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
	if result.IsFlatpak || result.IsSnap {
		t.Errorf("plain path should not flag flatpak/snap: %+v", result)
	}
}

func TestValidateUnixStyleInstall_FromVersionFolder(t *testing.T) {
	tmpDir := t.TempDir()
	versionDir := filepath.Join(tmpDir, "discord", "app-0.0.90")
	resources := filepath.Join(versionDir, "resources")
	writeAppAsar(t, resources)

	result := validateUnixStyleInstall(versionDir, true, true)
	if result == nil {
		t.Fatalf("Expected install for %s", versionDir)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
}

func TestValidateUnixStyleInstall_FlatpakDetection(t *testing.T) {
	tmpDir := t.TempDir()
	// Flatpak deployment layout: files/{channel-}/resources (no app-* segment).
	resources := filepath.Join(tmpDir, "com.discordapp.Discord", "files", "discord", "resources")
	writeAppAsar(t, resources)

	result := validateUnixStyleInstall(resources, true, false)
	if result == nil {
		t.Fatalf("Expected install for %s", resources)
	}
	if !result.IsFlatpak {
		t.Fatalf("Expected flatpak detection for %s", resources)
	}
	if result.IsSnap {
		t.Fatalf("Did not expect snap detection")
	}
}

func TestValidateUnixStyleInstall_MacOSBundle(t *testing.T) {
	// macOS: app.asar lives in {Bundle}.app/Contents/Resources; channel/version
	// come from build_info.json (the bundle name has a space and no version).
	tmpDir := t.TempDir()
	bundle := filepath.Join(tmpDir, "Discord Canary.app")
	resources := filepath.Join(bundle, "Contents", "Resources")
	writeAppAsar(t, resources)
	if err := os.WriteFile(filepath.Join(resources, "build_info.json"),
		[]byte(`{"releaseChannel":"canary","version":"1.0.1"}`), 0644); err != nil {
		t.Fatalf("write build_info: %v", err)
	}

	// Resolving from the bundle path (as a user browsing to Discord.app would).
	result := validateUnixStyleInstall(bundle, false, false)
	if result == nil {
		t.Fatalf("Expected install for bundle %s", bundle)
	}
	if result.ResourcesPath != resources {
		t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
	}
	if result.Channel != models.Canary {
		t.Errorf("Channel = %v, expected Canary", result.Channel)
	}
	if result.Version != "1.0.1" {
		t.Errorf("Version = %q, expected 1.0.1", result.Version)
	}
}

func TestIsSnapPath(t *testing.T) {
	sep := string(filepath.Separator)
	tests := []struct {
		name string
		path string
		want bool
	}{
		{"snap mount", sep + filepath.Join("snap", "discord", "current", "resources"), true},
		{"snapd mount", sep + filepath.Join("var", "lib", "snapd", "snap", "discord", "resources"), true},
		{"user named snap", sep + filepath.Join("home", "snap", ".config", "discord", "resources"), false},
		{"mysnap segment", sep + filepath.Join("home", "u", "mysnap", "discord", "resources"), false},
		{"native config", sep + filepath.Join("home", "u", ".config", "discord", "app-1.0.1", "resources"), false},
	}
	for _, tt := range tests {
		if got := isSnapPath(tt.path); got != tt.want {
			t.Errorf("%s: isSnapPath(%q) = %v, want %v", tt.name, tt.path, got, tt.want)
		}
	}
}

// An interrupted Discord update can leave a higher-versioned app-* dir with a
// broken/empty resources folder next to a valid older one. Resolution must fall
// back to the valid older version rather than failing outright.
func TestValidateWindowsStyleInstall_SkipsBrokenLatestVersion(t *testing.T) {
	tmpDir := t.TempDir()
	root := filepath.Join(tmpDir, "Discord")

	valid := filepath.Join(root, "app-1.0.9002", "resources")
	writeAppAsar(t, valid)

	// Newer version dir exists but its resources has no app.asar (broken update).
	if err := os.MkdirAll(filepath.Join(root, "app-1.0.10000", "resources"), 0755); err != nil {
		t.Fatalf("create broken version dir: %v", err)
	}

	result := validateWindowsStyleInstall(root)
	if result == nil {
		t.Fatal("expected resolution to fall back to the valid older version")
	}
	if result.ResourcesPath != valid {
		t.Errorf("ResourcesPath = %s, expected valid older %s", result.ResourcesPath, valid)
	}
}

func TestReadBuildInfo(t *testing.T) {
	t.Run("present", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "build_info.json"),
			[]byte(`{"releaseChannel":"canary","version":"1.0.1234"}`), 0644); err != nil {
			t.Fatalf("write build_info: %v", err)
		}
		info, ok := readBuildInfo(dir)
		if !ok {
			t.Fatal("expected ok=true for a present build_info.json")
		}
		if info.ReleaseChannel != "canary" || info.Version != "1.0.1234" {
			t.Errorf("parsed = %+v", info)
		}
	})

	t.Run("absent", func(t *testing.T) {
		if _, ok := readBuildInfo(t.TempDir()); ok {
			t.Error("expected ok=false when build_info.json is absent")
		}
	})

	t.Run("malformed", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "build_info.json"), []byte("{not json"), 0644); err != nil {
			t.Fatalf("write: %v", err)
		}
		if _, ok := readBuildInfo(dir); ok {
			t.Error("expected ok=false for malformed build_info.json")
		}
	})
}

func TestNewResourcesInstall_PrefersBuildInfo(t *testing.T) {
	// Path segments say stable/no-version, but build_info.json says canary/1.0.5.
	resources := filepath.Join(t.TempDir(), "discord", "app-0.0.1", "resources")
	writeAppAsar(t, resources)
	if err := os.WriteFile(filepath.Join(resources, "build_info.json"),
		[]byte(`{"releaseChannel":"canary","version":"1.0.5"}`), 0644); err != nil {
		t.Fatalf("write build_info: %v", err)
	}

	install := newResourcesInstall(resources)
	if install.Channel != models.Canary {
		t.Errorf("Channel = %v, expected Canary from build_info", install.Channel)
	}
	if install.Version != "1.0.5" {
		t.Errorf("Version = %q, expected 1.0.5 from build_info", install.Version)
	}
}

func TestNewResourcesInstall_FallsBackToPath(t *testing.T) {
	// No build_info.json → channel/version come from the path.
	resources := filepath.Join(t.TempDir(), "discordcanary", "app-0.0.90", "resources")
	writeAppAsar(t, resources)

	install := newResourcesInstall(resources)
	if install.Channel != models.Canary {
		t.Errorf("Channel = %v, expected Canary from path", install.Channel)
	}
	if install.Version != "0.0.90" {
		t.Errorf("Version = %q, expected 0.0.90 from path", install.Version)
	}
}

// writeMacLauncher creates the launcher bundle Discord ships on macOS: a
// regular .app whose Contents/Resources holds a launcher.conf but no app archive.
func writeMacLauncher(t *testing.T, bundle string) {
	t.Helper()
	resources := filepath.Join(bundle, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0755); err != nil {
		t.Fatalf("Failed to create launcher resources dir: %v", err)
	}
	if err := os.WriteFile(filepath.Join(resources, "launcher.conf"), []byte(`channel = "stable"`), 0644); err != nil {
		t.Fatalf("Failed to write launcher.conf: %v", err)
	}
}

// macVersionDir lays out one launcher-managed version dir the way Discord does
// on macOS and returns the resources dir of its nested bundle, left unseeded so
// each test picks the state (pristine, injected, broken) it needs:
//
//	{channelDir}/app-{version}/{bundle}/Contents/Resources   <- returned
//	{channelDir}/app-{version}/launcher/{bundle}             (launcher copy)
//	{channelDir}/app-{version}/modules
func macVersionDir(t *testing.T, channelDir string, version string, bundle string) string {
	t.Helper()
	versionDir := filepath.Join(channelDir, "app-"+version)
	resources := filepath.Join(versionDir, bundle, "Contents", "Resources")
	if err := os.MkdirAll(resources, 0755); err != nil {
		t.Fatalf("Failed to create bundle resources dir: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(versionDir, "modules"), 0755); err != nil {
		t.Fatalf("Failed to create modules dir: %v", err)
	}
	writeMacLauncher(t, filepath.Join(versionDir, "launcher", bundle))
	return resources
}

// Regression: Discord's macOS launcher keeps the real app under
// ~/Library/Application Support/{channel}/app-{version}/{Name}.app instead of in
// /Applications. Every path a user (or discovery) can hand us must resolve to
// the nested bundle's resources.
func TestResolveResources_MacVersionedBundle(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	resources := macVersionDir(t, channelDir, "0.0.428", "Discord.app")
	writeAppAsar(t, resources)

	tests := []struct {
		name     string
		proposed string
	}{
		{"channel dir", channelDir},
		{"version dir", filepath.Join(channelDir, "app-0.0.428")},
		{"nested bundle", filepath.Join(channelDir, "app-0.0.428", "Discord.app")},
		{"resources dir", resources},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveResources(tt.proposed); got != resources {
				t.Errorf("resolveResources(%q) = %q, expected %q", tt.proposed, got, resources)
			}
		})
	}
}

// An injected nested bundle (app.asar renamed away) must keep resolving, or it
// could no longer be repaired or uninstalled.
func TestResolveResources_MacVersionedBundle_Injected(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	resources := macVersionDir(t, channelDir, "0.0.428", "Discord.app")
	writeInjectedResources(t, resources)

	for _, proposed := range []string{channelDir, filepath.Join(channelDir, "app-0.0.428")} {
		if got := resolveResources(proposed); got != resources {
			t.Errorf("resolveResources(%q) = %q, expected %q", proposed, got, resources)
		}
	}
}

func TestResolveResources_MacVersionedBundle_PicksLatestValid(t *testing.T) {
	channelDir := filepath.Join(t.TempDir(), "discord")
	writeAppAsar(t, macVersionDir(t, channelDir, "0.0.999", "Discord.app"))
	latest := macVersionDir(t, channelDir, "0.0.1000", "Discord.app")
	writeAppAsar(t, latest)
	// A newer version dir whose bundle has no app archive yet (interrupted
	// update) must be skipped rather than chosen or failing resolution.
	macVersionDir(t, channelDir, "0.0.1001", "Discord.app")

	if got := resolveResources(channelDir); got != latest {
		t.Errorf("resolveResources(%q) = %q, expected latest valid %q", channelDir, got, latest)
	}
}

// The launcher is a bundle too, but it carries no app archive, so neither the
// one in /Applications nor the copy inside a version dir is an install.
func TestResolveResources_MacLauncherIsNotAnInstall(t *testing.T) {
	tmpDir := t.TempDir()

	launcher := filepath.Join(tmpDir, "Applications", "Discord.app")
	writeMacLauncher(t, launcher)
	if got := resolveResources(launcher); got != "" {
		t.Errorf("resolveResources(launcher) = %q, expected no install", got)
	}

	// A version dir holding only the launcher copy and modules (no app archive
	// in the nested bundle) has nothing to inject into.
	channelDir := filepath.Join(tmpDir, "discord")
	macVersionDir(t, channelDir, "0.0.428", "Discord.app")
	for _, proposed := range []string{channelDir, filepath.Join(channelDir, "app-0.0.428")} {
		if got := resolveResources(proposed); got != "" {
			t.Errorf("resolveResources(%q) = %q, expected no install", proposed, got)
		}
	}
}

func TestValidateUnixStyleInstall_MacVersionedBundle(t *testing.T) {
	t.Run("build_info present", func(t *testing.T) {
		channelDir := filepath.Join(t.TempDir(), "discordcanary")
		resources := macVersionDir(t, channelDir, "0.0.90", "Discord Canary.app")
		writeAppAsar(t, resources)
		if err := os.WriteFile(filepath.Join(resources, "build_info.json"),
			[]byte(`{"releaseChannel":"canary","version":"0.0.91"}`), 0644); err != nil {
			t.Fatalf("write build_info: %v", err)
		}

		result := validateUnixStyleInstall(channelDir, false, false)
		if result == nil {
			t.Fatalf("Expected install for %s", channelDir)
		}
		if result.ResourcesPath != resources {
			t.Errorf("ResourcesPath = %s, expected %s", result.ResourcesPath, resources)
		}
		if result.Channel != models.Canary {
			t.Errorf("Channel = %v, expected Canary", result.Channel)
		}
		if result.Version != "0.0.91" {
			t.Errorf("Version = %q, expected 0.0.91 from build_info", result.Version)
		}
		if result.IsFlatpak || result.IsSnap {
			t.Errorf("nested bundle should not flag flatpak/snap: %+v", result)
		}
	})

	t.Run("falls back to path", func(t *testing.T) {
		// No build_info.json: the channel comes from the bundle name and the
		// version from the app-{version} segment.
		channelDir := filepath.Join(t.TempDir(), "discordptb")
		resources := macVersionDir(t, channelDir, "0.0.150", "Discord PTB.app")
		writeAppAsar(t, resources)

		result := validateUnixStyleInstall(channelDir, false, false)
		if result == nil {
			t.Fatalf("Expected install for %s", channelDir)
		}
		if result.Channel != models.PTB {
			t.Errorf("Channel = %v, expected PTB from path", result.Channel)
		}
		if result.Version != "0.0.150" {
			t.Errorf("Version = %q, expected 0.0.150 from path", result.Version)
		}
	})
}

// End to end for the launcher layout: with the launcher bundle and the channel
// dir both on the search path, discovery reports exactly the versioned install.
func TestGetAllInstalls_MacLauncherManagedInstall(t *testing.T) {
	origPaths, origInstalls := searchPaths, allDiscordInstalls
	t.Cleanup(func() { searchPaths, allDiscordInstalls = origPaths, origInstalls })

	tmpDir := t.TempDir()
	launcher := filepath.Join(tmpDir, "Applications", "Discord.app")
	writeMacLauncher(t, launcher)
	channelDir := filepath.Join(tmpDir, "Library", "Application Support", "discord")
	resources := macVersionDir(t, channelDir, "0.0.428", "Discord.app")
	writeAppAsar(t, resources)
	if err := os.WriteFile(filepath.Join(resources, "build_info.json"),
		[]byte(`{"releaseChannel":"stable","version":"0.0.428"}`), 0644); err != nil {
		t.Fatalf("write build_info: %v", err)
	}

	searchPaths = []string{launcher, channelDir}
	installs := GetAllInstalls()

	if total := len(installs[models.Stable]) + len(installs[models.Canary]) + len(installs[models.PTB]); total != 1 {
		t.Fatalf("expected exactly 1 install, got %d: %+v", total, installs)
	}
	if got := GetSuggestedPath(models.Stable); got != resources {
		t.Errorf("GetSuggestedPath(Stable) = %q, expected %q", got, resources)
	}
	if got := installs[models.Stable][0].Version; got != "0.0.428" {
		t.Errorf("Version = %q, expected 0.0.428", got)
	}
}
