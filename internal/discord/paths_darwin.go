package discord

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/betterdiscord/cli/internal/models"
)

func init() {
	// A lookup that fails leaves its dir empty, which darwinSearchPaths skips.
	home, _ := os.UserHomeDir()
	config, _ := os.UserConfigDir()

	searchPaths = append(searchPaths, darwinSearchPaths(home, config)...)

	allDiscordInstalls = GetAllInstalls()
}

// darwinSearchPaths lists where a Discord install can live on macOS, for every
// channel. home and config are the user's home and config
// (~/Library/Application Support) dirs; pass "" for one that didn't resolve and
// its locations are left out, since joining onto "" would produce a relative
// path that searches the current working directory.
func darwinSearchPaths(home string, config string) []string {
	// Standalone bundle. The whole app, app.asar included, is the bundle in an
	// Applications folder.
	// Example: `/Applications/Discord Canary.app`.
	// Resources: `/Applications/Discord Canary.app/Contents/Resources/app.asar`.
	bases := []string{
		filepath.Join("/", "Applications"),
	}
	if home != "" {
		bases = append(bases, filepath.Join(home, "Applications"))
	}

	paths := []string{}
	for _, channel := range models.Channels {
		bundle := channel.Name() + ".app"
		for _, base := range bases {
			paths = append(paths, filepath.Join(base, bundle))
		}
	}

	// Launcher-managed install. The bundle in Applications is only a small
	// launcher with no app.asar; the real app lives in versioned dirs under the
	// channel's Application Support folder, like the Windows/Linux updater layout
	// but with the bundle nested in each version dir.
	// Example: `~/Library/Application Support/discord`.
	// Resources: `~/Library/Application Support/discord/app-0.0.428/Discord.app/Contents/Resources/app.asar`.
	if config != "" {
		for _, channel := range models.Channels {
			lower := strings.ReplaceAll(strings.ToLower(channel.Name()), " ", "")
			paths = append(paths, filepath.Join(config, lower))
		}
	}

	return paths
}

func Validate(proposed string) *DiscordInstall {
	return validateUnixStyleInstall(proposed, false, false)
}
