package reader

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// DefaultSavesDir is where the vanilla launcher keeps saves, or "" if unknown.
//
// Un lanceur tiers range ses instances ailleurs : c'est le rôle du drapeau
// -saves et de la saisie d'un chemin.
func DefaultSavesDir() string {
	if runtime.GOOS == "windows" {
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, ".minecraft", "saves")
		}
		return ""
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".minecraft", "saves")
}

// IsSave reports whether dir looks like a save: a folder holding level.dat.
func IsSave(dir string) bool {
	info, err := os.Stat(filepath.Join(dir, "level.dat"))
	return err == nil && info.Mode().IsRegular()
}

// FindSaves lists the paths of the saves directly under root, by folder name. A missing root is empty.
func FindSaves(root string) ([]string, error) {
	if root == "" {
		return nil, nil
	}
	entries, err := os.ReadDir(root)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lecture de %s : %w", root, err)
	}
	var out []string
	for _, e := range entries {
		path := filepath.Join(root, e.Name())
		if e.IsDir() && IsSave(path) {
			out = append(out, path)
		}
	}
	return out, nil
}
