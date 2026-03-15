package patch

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/clydedc/kordexinstaller/internal/discord"
)

const (
	backupSuffix = ".bak"
)

// InstallAll applique KordexCord à toutes les installations détectées.
func InstallAll(distPath string, installs []discord.Install) error {
	if len(installs) == 0 {
		return fmt.Errorf("aucune installation Discord fournie")
	}
	if err := ensureDir(distPath); err != nil {
		return fmt.Errorf("dist/desktop invalide (%s) : %w", distPath, err)
	}

	for _, inst := range installs {
		if err := installOne(distPath, inst); err != nil {
			return err
		}
	}
	return nil
}

// UninstallAll restaure toutes les installations.
func UninstallAll(installs []discord.Install) error {
	if len(installs) == 0 {
		return fmt.Errorf("aucune installation Discord fournie")
	}
	for _, inst := range installs {
		if err := uninstallOne(inst); err != nil {
			return err
		}
	}
	return nil
}

func ensureDir(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s n'est pas un dossier", path)
	}
	return nil
}

func installOne(distPath string, inst discord.Install) error {
	// Backup app.asar -> app.asar.bak si pas déjà fait.
	backupPath := inst.AppAsar + backupSuffix
	if _, err := os.Stat(backupPath); err != nil {
		if os.IsNotExist(err) {
			if err := copyFile(inst.AppAsar, backupPath); err != nil {
				return fmt.Errorf("échec de la sauvegarde de %s : %w", inst.AppAsar, err)
			}
		} else {
			return err
		}
	}

	// Créer un dossier app pour l'injection type Vencord.
	appDir := filepath.Join(inst.ResourcesDir, "app")
	if err := os.MkdirAll(appDir, 0o755); err != nil {
		return fmt.Errorf("échec de la création du dossier app (%s): %w", appDir, err)
	}

	// Créer un package.json minimal qui requiert le loader KordexCord dans dist/desktop.
	// On suppose que distPath contient un index.js qui démarre KordexCord.
	entry := filepath.ToSlash(distPath)
	packageJSON := []byte(fmt.Sprintf(`{
  "name": "kordexcord-loader",
  "main": "%s/index.js"
}
`, entry))

	pkgPath := filepath.Join(appDir, "package.json")
	if err := os.WriteFile(pkgPath, packageJSON, 0o644); err != nil {
		return fmt.Errorf("échec de l'écriture de %s : %w", pkgPath, err)
	}

	// Optionnel : vider app.asar (Discord chargera le dossier app).
	// Pour rester simple, on laisse app.asar en place mais sauvegardé.
	// Si nécessaire, on pourrait tronquer app.asar :
	// _ = os.WriteFile(inst.AppAsar, []byte{}, 0o644)

	return nil
}

func uninstallOne(inst discord.Install) error {
	backupPath := inst.AppAsar + backupSuffix

	// Restaurer le backup si présent.
	if _, err := os.Stat(backupPath); err == nil {
		if err := copyFile(backupPath, inst.AppAsar); err != nil {
			return fmt.Errorf("échec de la restauration de %s depuis %s : %w", inst.AppAsar, backupPath, err)
		}
	}

	// Supprimer le dossier app d'injection s'il existe.
	appDir := filepath.Join(inst.ResourcesDir, "app")
	if _, err := os.Stat(appDir); err == nil {
		if err := os.RemoveAll(appDir); err != nil {
			return fmt.Errorf("échec de la suppression de %s : %w", appDir, err)
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Close()
}

