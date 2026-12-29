package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/store"
)

// Saves is the save reader, supplied by the command.
//
// L'interface ne lit jamais une sauvegarde elle-même : la lecture vit dans
// reader et sync, que ce paquet n'a pas le droit d'importer. La commande les
// relie ici.
type Saves interface {
	// Root is the folder searched for saves, "" if unknown.
	Root() string
	Find() ([]SaveDir, error)
	// Inspect detects the mods of a save, without importing it.
	Inspect(path string) ([]model.Mod, error)
	Import(db *store.DB, path string) (importID int64, err error)
}

// SaveDir is a save the player can pick.
type SaveDir struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

// errBusy is returned while an import holds the project.
var errBusy = errors.New("un import est déjà en cours")

// errNoProject is returned when a view needs a project and none is open.
var errNoProject = errors.New("aucun projet ouvert")

// app is the interface's state: the project folder and the open project.
//
// mu est tenu pendant tout un import : les vues attendent sa fin plutôt que de
// lire une base en pleine reconstruction. importing, distinct de mu, signale
// l'import en cours : une simple lecture tient aussi mu, et ne doit pas faire
// refuser un import ou un changement de projet.
type app struct {
	folder store.Folder
	saves  Saves

	importing atomic.Bool
	mu        sync.Mutex
	db        *store.DB
	current   string
}

// openLatest opens the most recently modified project, so a restart lands where the player left.
func (a *app) openLatest() error {
	list, err := a.folder.List()
	if err != nil || len(list) == 0 {
		return err
	}
	latest := slices.MaxFunc(list, func(x, y store.ProjectFile) int { return x.Modified.Compare(y.Modified) })
	return a.open(latest.Name)
}

// open switches to the existing project name.
func (a *app) open(name string) error {
	if a.importing.Load() {
		return errBusy
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	db, err := a.folder.Open(name)
	if err != nil {
		return err
	}
	a.swap(db, name)
	return nil
}

// swap replaces the open project. mu must be held.
func (a *app) swap(db *store.DB, name string) {
	if a.db != nil {
		_ = a.db.Close()
	}
	a.db, a.current = db, name
}

// close releases the open project.
func (a *app) close() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.swap(nil, "")
}

// importSave imports a save into the project named after it, which becomes the open one.
//
// Un projet créé pour l'occasion est effacé si son premier import échoue : il
// resterait sinon dans le menu, vide, sans rien dire de la sauvegarde.
func (a *app) importSave(path string) (int64, error) {
	if !a.importing.CompareAndSwap(false, true) {
		return 0, errBusy
	}
	defer a.importing.Store(false)
	a.mu.Lock()
	defer a.mu.Unlock()

	name := projectName(path)
	db, created := a.db, false
	if name != a.current || db == nil {
		var err error
		if db, created, err = a.folder.OpenOrCreate(name); err != nil {
			return 0, err
		}
	}
	id, err := a.saves.Import(db, path)
	if err != nil {
		if db != a.db {
			_ = db.Close()
		}
		if created {
			_ = a.folder.Remove(name)
		}
		return 0, fmt.Errorf("import de %s : %w", name, err)
	}
	if db != a.db {
		a.swap(db, name)
	}
	return id, nil
}

// withDB runs f on the open project, after any running import.
func (a *app) withDB(f func(db *store.DB) error) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.db == nil {
		return errNoProject
	}
	return f(a.db)
}

// projectName is the project a save imports into: its folder name, which the player recognises.
func projectName(savePath string) string { return filepath.Base(filepath.Clean(savePath)) }

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
