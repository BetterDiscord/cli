package discord

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/betterdiscord/cli/internal/models"
)

func TestDarwinSearchPaths(t *testing.T) {
	home := filepath.Join("/Users", "me")
	config := filepath.Join(home, "Library", "Application Support")

	paths := darwinSearchPaths(home, config)

	expected := []string{
		// Standalone bundles.
		filepath.Join("/Applications", "Discord.app"),
		filepath.Join("/Applications", "Discord Canary.app"),
		filepath.Join(home, "Applications", "Discord PTB.app"),
		// Launcher-managed installs.
		filepath.Join(config, "discord"),
		filepath.Join(config, "discordcanary"),
		filepath.Join(config, "discordptb"),
	}
	for _, want := range expected {
		if !slices.Contains(paths, want) {
			t.Errorf("darwinSearchPaths is missing %q, got %v", want, paths)
		}
	}
}

// An unresolved home or config dir must drop its locations instead of turning
// them into relative paths that would search the current working directory.
func TestDarwinSearchPaths_SkipsUnresolvedDirs(t *testing.T) {
	paths := darwinSearchPaths("", "")

	if len(paths) != len(models.Channels) {
		t.Errorf("expected only the /Applications bundle per channel, got %v", paths)
	}
	for _, path := range paths {
		if !filepath.IsAbs(path) {
			t.Errorf("darwinSearchPaths produced a relative path: %q", path)
		}
	}
}
