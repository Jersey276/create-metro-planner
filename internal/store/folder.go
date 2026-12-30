package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const projectExt = ".db"

// Folder is the directory holding one project file per map, named after the save.
type Folder struct {
	Dir string
}

// ProjectFile is a project file found in a Folder.
type ProjectFile struct {
	Name     string
	Modified time.Time
}

// ErrBadProjectName is returned for a name that would leave the folder.
var ErrBadProjectName = errors.New("nom de projet invalide")

// List returns the folder's project files, by name. A missing folder is empty.
func (f Folder) List() ([]ProjectFile, error) {
	entries, err := os.ReadDir(f.Dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("store: lecture de %s : %w", f.Dir, err)
	}
	var out []ProjectFile
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), projectExt)
		if !ok || e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			return nil, fmt.Errorf("store: lecture de %s : %w", e.Name(), err)
		}
		out = append(out, ProjectFile{Name: name, Modified: info.ModTime()})
	}
	slices.SortFunc(out, func(a, b ProjectFile) int { return strings.Compare(a.Name, b.Name) })
	return out, nil
}

// Path returns where the project file of name lives.
func (f Folder) Path(name string) (string, error) { return f.file(name, projectExt) }

// ExchangePath returns where the exchange file of project name lives, next to the project.
func (f Folder) ExchangePath(name string) (string, error) { return f.file(name, ".yaml") }

// Le nom vient d'un nom de dossier de sauvegarde, mais aussi de l'interface :
// un séparateur ou « .. » ferait écrire hors du dossier de projets.
func (f Folder) file(name, ext string) (string, error) {
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) {
		return "", fmt.Errorf("%w : %q", ErrBadProjectName, name)
	}
	return filepath.Join(f.Dir, name+ext), nil
}

// Exists reports whether the project file of name is there.
func (f Folder) Exists(name string) bool {
	path, err := f.Path(name)
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

// Open opens the existing project file of name.
func (f Folder) Open(name string) (*DB, error) {
	path, err := f.Path(name)
	if err != nil {
		return nil, err
	}
	return Open(path)
}

// OpenOrCreate opens the project file of name, creating it and the folder if needed.
func (f Folder) OpenOrCreate(name string) (db *DB, created bool, err error) {
	path, err := f.Path(name)
	if err != nil {
		return nil, false, err
	}
	if f.Exists(name) {
		db, err := Open(path)
		return db, false, err
	}
	if err := os.MkdirAll(f.Dir, 0o755); err != nil {
		return nil, false, fmt.Errorf("store: création de %s : %w", f.Dir, err)
	}
	db, err = Create(path)
	return db, err == nil, err
}

// Remove deletes the project file of name. The caller must have closed it.
func (f Folder) Remove(name string) error {
	path, err := f.Path(name)
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// ProjectName is the project a save imports into: its folder name, which the player recognises.
func ProjectName(savePath string) string { return filepath.Base(filepath.Clean(savePath)) }
