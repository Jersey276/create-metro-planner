package main

import (
	"fmt"
	"path/filepath"

	"github.com/Jersey276/create-metro-planner/internal/model"
	"github.com/Jersey276/create-metro-planner/internal/reader"
	"github.com/Jersey276/create-metro-planner/internal/reader/mods"
	"github.com/Jersey276/create-metro-planner/internal/store"
	"github.com/Jersey276/create-metro-planner/internal/sync"
	"github.com/Jersey276/create-metro-planner/internal/ui"
)

// saves gives the interface the save reading it may not import itself.
type saves struct {
	root string
}

func (s saves) Root() string { return s.root }

func (s saves) Find() ([]ui.SaveDir, error) {
	found, err := reader.FindSaves(s.root)
	if err != nil {
		return nil, err
	}
	out := make([]ui.SaveDir, 0, len(found))
	for _, p := range found {
		out = append(out, ui.SaveDir{Name: filepath.Base(p), Path: p})
	}
	return out, nil
}

func (s saves) Inspect(path string) ([]model.Mod, error) {
	if err := checkSave(path); err != nil {
		return nil, err
	}
	return mods.Declared(path)
}

func (s saves) Import(db *store.DB, path string) (int64, error) {
	if err := checkSave(path); err != nil {
		return 0, err
	}
	res, err := sync.Import(db, path, version)
	if err != nil {
		return 0, err
	}
	return res.ImportID, nil
}

// checkSave turns a mistyped path into a message, instead of a missing-file error deep in the reader.
func checkSave(path string) error {
	if !reader.IsSave(path) {
		return fmt.Errorf("%s n'est pas une sauvegarde Minecraft : level.dat introuvable", path)
	}
	return nil
}
