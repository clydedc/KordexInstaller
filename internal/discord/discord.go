package discord

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Install représente une installation Discord détectée.
type Install struct {
	// Root est le dossier racine de l'installation (par ex. %LOCALAPPDATA%\Discord).
	Root string
	// Channel est le canal (Discord, DiscordCanary, DiscordPTB).
	Channel string
	// VersionDir est le dossier de version contenant resources/app.asar.
	VersionDir string
	// ResourcesDir est le chemin vers le dossier resources.
	ResourcesDir string
	// AppAsar est le chemin complet vers app.asar.
	AppAsar string
}

// FindInstalls détecte les installations Discord standard sous Windows dans %LOCALAPPDATA%.
func FindInstalls() ([]Install, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		return nil, fmt.Errorf("variable d'environnement LOCALAPPDATA non définie")
	}

	channels := []string{"Discord", "DiscordCanary", "DiscordPTB"}
	var installs []Install

	for _, ch := range channels {
		root := filepath.Join(localAppData, ch)
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}

		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}

		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			// Dossiers typiques : app-1.0.9004, app-1.0.9005, etc.
			if !strings.HasPrefix(strings.ToLower(name), "app-") {
				continue
			}
			versionDir := filepath.Join(root, name)
			resourcesDir := filepath.Join(versionDir, "resources")
			appAsar := filepath.Join(resourcesDir, "app.asar")

			if _, err := os.Stat(appAsar); err == nil {
				installs = append(installs, Install{
					Root:         root,
					Channel:      ch,
					VersionDir:   versionDir,
					ResourcesDir: resourcesDir,
					AppAsar:      appAsar,
				})
			}
		}
	}

	return installs, nil
}

