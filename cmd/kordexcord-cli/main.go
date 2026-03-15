package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/clydedc/kordexinstaller/internal/discord"
	"github.com/clydedc/kordexinstaller/internal/patch"
)

const (
	envDistPath = "KORDEXCORD_DIST_PATH"
)

func usage() {
	fmt.Fprintf(os.Stderr, "Usage: %s [install|uninstall] [--dist-path PATH]\n", filepath.Base(os.Args[0]))
	fmt.Fprintln(os.Stderr, "\nCommands:")
	fmt.Fprintln(os.Stderr, "  install    Patch Discord installations to use KordexCord.")
	fmt.Fprintln(os.Stderr, "  uninstall  Restore original Discord (vanilla).")
	fmt.Fprintln(os.Stderr, "\nOptions (for install):")
	fmt.Fprintln(os.Stderr, "  --dist-path PATH   Path to KordexCord dist/desktop (overrides KORDEXCORD_DIST_PATH).")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	cmd := os.Args[1]

	fs := flag.NewFlagSet("kordexcord-cli", flag.ExitOnError)
	distPathFlag := fs.String("dist-path", "", "Path to KordexCord dist/desktop")

	if cmd == "install" {
		_ = fs.Parse(os.Args[2:])
	} else if cmd == "uninstall" {
		// uninstall does not need flags but we still need to parse to consume any.
		_ = fs.Parse(os.Args[2:])
	} else {
		usage()
		os.Exit(1)
	}

	installs, err := discord.FindInstalls()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur lors de la détection des installations Discord : %v\n", err)
		os.Exit(1)
	}

	if len(installs) == 0 {
		fmt.Fprintln(os.Stderr, "Aucune installation Discord trouvée.")
		os.Exit(1)
	}

	switch cmd {
	case "install":
		distPath := *distPathFlag
		if distPath == "" {
			distPath = os.Getenv(envDistPath)
		}
		if distPath == "" {
			fmt.Fprintf(os.Stderr, "Vous devez fournir un chemin vers dist/desktop via --dist-path ou %s.\n", envDistPath)
			os.Exit(1)
		}
		if err := patch.InstallAll(distPath, installs); err != nil {
			fmt.Fprintf(os.Stderr, "Échec de l'installation KordexCord : %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Installation KordexCord terminée avec succès.")
	case "uninstall":
		if err := patch.UninstallAll(installs); err != nil {
			fmt.Fprintf(os.Stderr, "Échec de la désinstallation KordexCord : %v\n", err)
			os.Exit(1)
		}
		fmt.Println("Désinstallation KordexCord terminée avec succès.")
	default:
		usage()
		os.Exit(1)
	}
}

