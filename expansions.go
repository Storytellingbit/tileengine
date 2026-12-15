package tileengine

import (
	"fmt"
	"sort"
)

// Expansion is a set of extra tiles that a game can switch on by naming it
// in GameConfig.Expansions. A game that names no expansions never sees its
// tiles.
//
// Register an expansion once, at init time, with RegisterExpansion. Its
// tiles are checked like a catalog's, and must not share a key or tile ID
// with the base catalog or with another expansion in the same game.
type Expansion struct {
	// ID names the expansion in GameConfig.Expansions, for example "river".
	ID string
	// Version is the expansion's version, from 1. A saved game records the
	// version it was played with, and NewGame refuses a game that asks for a
	// version other than the registered one, so a game is never loaded
	// against rules or tiles it wasn't played with.
	Version int
	// Tiles are added to the base catalog when the expansion is on, keyed
	// and counted like a catalog's.
	Tiles map[string]Tile
}

// ExpansionRef switches one expansion on in a GameConfig.
type ExpansionRef struct {
	ID      string `json:"id"`
	Version int    `json:"version"`
}

// Ref is the ExpansionRef that switches e on at its current version.
func (e *Expansion) Ref() ExpansionRef {
	return ExpansionRef{ID: e.ID, Version: e.Version}
}

var expansionRegistry = make(map[string]*Expansion)

// ValidateExpansion checks an expansion the way RegisterExpansion does and
// returns the error instead of panicking.
func ValidateExpansion(e *Expansion) error {
	if e == nil {
		return fmt.Errorf("expansion is nil")
	}
	if e.ID == "" {
		return fmt.Errorf("expansion ID cannot be empty")
	}
	if e.Version < 1 {
		return fmt.Errorf("expansion '%s': version must be 1 or more, not %d", e.ID, e.Version)
	}
	if len(e.Tiles) == 0 {
		return fmt.Errorf("expansion '%s' has no tiles", e.ID)
	}
	if err := ValidateTileCatalog(e.Tiles, "expansion "+e.ID); err != nil {
		return err
	}
	return nil
}

// RegisterExpansion adds an expansion to the registry, replacing any
// registered under the same ID. Like RegisterTileCatalog, it panics if the
// expansion isn't valid, so call it from init; use ValidateExpansion first
// to get an error instead.
func RegisterExpansion(e *Expansion) {
	if err := ValidateExpansion(e); err != nil {
		panic(fmt.Sprintf("cannot register invalid expansion: %v", err))
	}
	expansionRegistry[e.ID] = e
}

// GetExpansion returns the registered expansion with this ID.
func GetExpansion(id string) (*Expansion, error) {
	e, ok := expansionRegistry[id]
	if !ok {
		return nil, fmt.Errorf("expansion '%s' not found", id)
	}
	return e, nil
}

// GetAllExpansionIDs returns the IDs of every registered expansion, sorted,
// for example to build a menu.
func GetAllExpansionIDs() []string {
	ids := make([]string, 0, len(expansionRegistry))
	for id := range expansionRegistry {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// gameExpansions returns the registered expansions cfg switches on, in the
// order it lists them, after checking that each is registered at the
// version asked for and listed once.
func gameExpansions(cfg GameConfig) ([]*Expansion, error) {
	if len(cfg.Expansions) == 0 {
		return nil, nil
	}
	out := make([]*Expansion, 0, len(cfg.Expansions))
	seen := make(map[string]bool, len(cfg.Expansions))
	for _, ref := range cfg.Expansions {
		if seen[ref.ID] {
			return nil, fmt.Errorf("expansion '%s' is listed more than once", ref.ID)
		}
		seen[ref.ID] = true
		e, err := GetExpansion(ref.ID)
		if err != nil {
			return nil, err
		}
		if ref.Version != e.Version {
			return nil, fmt.Errorf("expansion '%s': game asks for version %d, but version %d is registered", ref.ID, ref.Version, e.Version)
		}
		out = append(out, e)
	}
	return out, nil
}

// CatalogFor returns the tiles a game with this config is played with: its
// base catalog plus the tiles of every expansion it switches on. With no
// expansions it is the registered base catalog itself, as
// MustGetTileCatalog(cfg.TileCatalogID).Tiles gives it.
//
// It returns an error if the catalog or an expansion isn't registered, an
// expansion's version differs from the registered one, an expansion is
// listed twice, or two tile sets share a tile key or tile ID. Use it to set
// GameBoard.TileCatalog after loading a saved game.
func CatalogFor(cfg GameConfig) (map[string]Tile, error) {
	base, err := GetTileCatalog(cfg.TileCatalogID)
	if err != nil {
		return nil, err
	}
	expansions, err := gameExpansions(cfg)
	if err != nil {
		return nil, err
	}
	if len(expansions) == 0 {
		return base.Tiles, nil
	}

	merged := make(map[string]Tile, len(base.Tiles))
	owner := make(map[string]string) // tile key or ID -> the tile set it came from
	claim := func(name, from string) error {
		if other, taken := owner[name]; taken && other != from {
			return fmt.Errorf("tile '%s' is in both %s and %s", name, other, from)
		}
		owner[name] = from
		return nil
	}
	baseName := "catalog " + base.ID
	for key, tile := range base.Tiles {
		merged[key] = tile
		owner[key] = baseName
		owner[tile.ID] = baseName
	}
	for _, e := range expansions {
		from := "expansion " + e.ID
		keys := make([]string, 0, len(e.Tiles))
		for key := range e.Tiles {
			keys = append(keys, key)
		}
		sort.Strings(keys) // so the same clash is always reported
		for _, key := range keys {
			if err := claim(key, from); err != nil {
				return nil, err
			}
			if err := claim(e.Tiles[key].ID, from); err != nil {
				return nil, err
			}
			merged[key] = e.Tiles[key]
		}
	}
	return merged, nil
}
