package tileengine

import (
	"fmt"
	"sort"
)

// TileCatalogInfo represents a registered tile catalog with an ID
type TileCatalogInfo struct {
	ID    string
	Tiles map[string]Tile
}

// catalogRegistry stores all registered tile catalogs
// StarterCatalogID is the name the built-in starter set is registered under.
const StarterCatalogID = "starter"

var catalogRegistry = make(map[string]*TileCatalogInfo)

// starterCatalog is a complete, balanced set to play with straight away:
// 72 tiles of 24 types, keyed tile-A to tile-X. Use it as is, copy it as the
// start of your own set, or ignore it and register your own catalogs.
var starterCatalog = map[string]Tile{
	"tile-A": {
		ID: "tile-A",
		Zones: []FeatureZone{
			{
				Type:   FeatureMonastery,
				Edges:  []EdgeSegment{},
				Center: true,
				Bonus:  nil,
				X:      50.0,
				Y:      50.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{SouthMid},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{NorthFull, EastFull, WestFull, SouthWest, SouthEast},
				Center: false,
				Bonus:  nil,
				X:      80.0,
				Y:      80.0,
			},
		},
		Bonus: BonusNone,
		Count: 2,
	},
	"tile-B": {
		ID: "tile-B",
		Zones: []FeatureZone{
			{
				Type:   FeatureMonastery,
				Edges:  []EdgeSegment{},
				Center: true,
				Bonus:  nil,
				X:      50.0,
				Y:      50.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      20.0,
			},
		},
		Bonus: BonusNone,
		Count: 4,
	},
	"tile-C": {
		ID: "tile-C",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull},
				Center: false,
				Bonus:  &ZoneBonus{Type: BonusShield, X: 15.0, Y: 85.0},
				X:      50.0,
				Y:      50.0,
			},
		},
		Bonus: BonusNone,
		Count: 1,
	},
	"tile-D": {
		ID: "tile-D",
		Zones: []FeatureZone{
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{EastMid, WestMid},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      40.0,
			},
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      90.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastNorth, WestNorth},
				Center: false,
				Bonus:  nil,
				X:      85.0,
				Y:      70.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthFull, EastSouth, WestSouth},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      20.0,
			},
		},
		Bonus: BonusNone,
		Count: 4,
	},
	"tile-E": {
		ID: "tile-E",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      85.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastFull, SouthFull, WestFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      25.0,
			},
		},
		Bonus: BonusNone,
		Count: 5,
	},
	"tile-F": {
		ID: "tile-F",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{EastFull, WestFull},
				Center: false,
				Bonus:  &ZoneBonus{Type: BonusShield, X: 15.0, Y: 75.0},
				X:      55.0,
				Y:      50.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      60.0,
				Y:      90.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
		},
		Bonus: BonusNone,
		Count: 2,
	},
	"tile-G": {
		ID: "tile-G",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{EastFull, WestFull},
				Center: false,
				Bonus:  nil,
				X:      55.0,
				Y:      50.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      60.0,
				Y:      90.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
		},
		Bonus: BonusNone,
		Count: 1,
	},
	"tile-H": {
		ID: "tile-H",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      90.0,
			},
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{SouthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastFull, WestFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      50.0,
			},
		},
		Bonus: BonusNone,
		Count: 3,
	},
	"tile-I": {
		ID: "tile-I",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      90.0,
			},
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{WestFull},
				Center: false,
				Bonus:  nil,
				X:      10.0,
				Y:      50.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthFull, EastFull},
				Center: false,
				Bonus:  nil,
				X:      60.0,
				Y:      40.0,
			},
		},
		Bonus: BonusNone,
		Count: 2,
	},
	"tile-J": {
		ID: "tile-J",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      85.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{EastMid, SouthMid},
				Center: false,
				Bonus:  nil,
				X:      40.0,
				Y:      20.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestFull, SouthWest, EastNorth},
				Center: false,
				Bonus:  nil,
				X:      30.0,
				Y:      50.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastSouth, SouthEast},
				Center: false,
				Bonus:  nil,
				X:      85.0,
				Y:      15.0,
			},
		},
		Bonus: BonusNone,
		Count: 3,
	},
	"tile-K": {
		ID: "tile-K",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      90.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{WestMid, SouthMid},
				Center: false,
				Bonus:  nil,
				X:      30.0,
				Y:      55.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestNorth, EastFull, SouthEast},
				Center: false,
				Bonus:  nil,
				X:      70.0,
				Y:      20.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestSouth, SouthWest},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      20.0,
			},
		},
		Bonus: BonusNone,
		Count: 3,
	},
	"tile-L": {
		ID: "tile-L",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      90.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{SouthMid},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{EastMid},
				Center: false,
				Bonus:  nil,
				X:      90.0,
				Y:      50.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{WestMid},
				Center: false,
				Bonus:  nil,
				X:      10.0,
				Y:      50.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestNorth, EastNorth},
				Center: false,
				Bonus:  nil,
				X:      90.0,
				Y:      70.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthEast, EastSouth},
				Center: false,
				Bonus:  nil,
				X:      80.0,
				Y:      20.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthWest, WestSouth},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      20.0,
			},
		},
		Bonus: BonusNone,
		Count: 3,
	},
	"tile-M": {
		ID: "tile-M",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, EastFull},
				Center: false,
				Bonus:  &ZoneBonus{Type: BonusShield, X: 85.0, Y: 85.0},
				X:      75.0,
				Y:      75.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestFull, SouthFull},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      30.0,
			},
		},
		Bonus: BonusNone,
		Count: 2,
	},
	"tile-N": {
		ID: "tile-N",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, EastFull},
				Center: false,
				Bonus:  nil,
				X:      75.0,
				Y:      75.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestFull, SouthFull},
				Center: false,
				Bonus:  nil,
				X:      15.0,
				Y:      15.0,
			},
		},
		Bonus: BonusNone,
		Count: 3,
	},
	"tile-O": {
		ID: "tile-O",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, WestFull},
				Center: false,
				Bonus:  &ZoneBonus{Type: BonusShield, X: 15.0, Y: 85.0},
				X:      40.0,
				Y:      80.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{EastMid, SouthMid},
				Center: false,
				Bonus:  nil,
				X:      45.0,
				Y:      30.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastNorth, SouthWest},
				Center: false,
				Bonus:  nil,
				X:      90.0,
				Y:      70.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastSouth, SouthEast},
				Center: false,
				Bonus:  nil,
				X:      80.0,
				Y:      20.0,
			},
		},
		Bonus: BonusNone,
		Count: 2,
	},
	"tile-P": {
		ID: "tile-P",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, WestFull},
				Center: false,
				Bonus:  nil,
				X:      15.0,
				Y:      75.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{EastMid, SouthMid},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastNorth, SouthWest},
				Center: false,
				Bonus:  nil,
				X:      90.0,
				Y:      75.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastSouth, SouthEast},
				Center: false,
				Bonus:  nil,
				X:      90.0,
				Y:      10.0,
			},
		},
		Bonus: BonusNone,
		Count: 3,
	},
	"tile-Q": {
		ID: "tile-Q",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, EastFull, WestFull},
				Center: false,
				Bonus:  &ZoneBonus{Type: BonusShield, X: 15.0, Y: 85.0},
				X:      50.0,
				Y:      65.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
		},
		Bonus: BonusNone,
		Count: 1,
	},
	"tile-R": {
		ID: "tile-R",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, EastFull, WestFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      65.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
		},
		Bonus: BonusNone,
		Count: 3,
	},
	"tile-S": {
		ID: "tile-S",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, EastFull, WestFull},
				Center: false,
				Bonus:  &ZoneBonus{Type: BonusShield, X: 15.0, Y: 85.0},
				X:      60.0,
				Y:      70.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{SouthMid},
				Center: false,
				Bonus:  nil,
				X:      48.0,
				Y:      15.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthWest},
				Center: false,
				Bonus:  nil,
				X:      25.0,
				Y:      8.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthEast},
				Center: false,
				Bonus:  nil,
				X:      75.0,
				Y:      8.0,
			},
		},
		Bonus: BonusNone,
		Count: 2,
	},
	"tile-T": {
		ID: "tile-T",
		Zones: []FeatureZone{
			{
				Type:   FeatureCity,
				Edges:  []EdgeSegment{NorthFull, EastFull, WestFull},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      65.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{SouthMid},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      15.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthWest},
				Center: false,
				Bonus:  nil,
				X:      25.0,
				Y:      10.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthEast},
				Center: false,
				Bonus:  nil,
				X:      75.0,
				Y:      10.0,
			},
		},
		Bonus: BonusNone,
		Count: 1,
	},
	"tile-U": {
		ID: "tile-U",
		Zones: []FeatureZone{
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{NorthMid, SouthMid},
				Center: false,
				Bonus:  nil,
				X:      55.0,
				Y:      50.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestFull, NorthWest, SouthWest},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      30.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastFull, NorthEast, SouthEast},
				Center: false,
				Bonus:  nil,
				X:      80.0,
				Y:      60.0,
			},
		},
		Bonus: BonusNone,
		Count: 8,
	},
	"tile-V": {
		ID: "tile-V",
		Zones: []FeatureZone{
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{WestMid, SouthMid},
				Center: false,
				Bonus:  nil,
				X:      10.0,
				Y:      50.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{NorthFull, EastFull, WestNorth, SouthEast},
				Center: false,
				Bonus:  nil,
				X:      65.0,
				Y:      65.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestSouth, SouthWest},
				Center: false,
				Bonus:  nil,
				X:      15.0,
				Y:      15.0,
			},
		},
		Bonus: BonusNone,
		Count: 9,
	},
	"tile-W": {
		ID: "tile-W",
		Zones: []FeatureZone{
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{WestMid},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      50.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{EastMid},
				Center: false,
				Bonus:  nil,
				X:      80.0,
				Y:      50.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{SouthMid},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      20.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{NorthFull, WestNorth, EastNorth},
				Center: false,
				Bonus:  nil,
				X:      40.0,
				Y:      85.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{WestSouth, SouthWest},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      20.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthEast, EastSouth},
				Center: false,
				Bonus:  nil,
				X:      80.0,
				Y:      20.0,
			},
		},
		Bonus: BonusNone,
		Count: 4,
	},
	"tile-X": {
		ID: "tile-X",
		Zones: []FeatureZone{
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{NorthMid},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      90.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{EastMid},
				Center: false,
				Bonus:  nil,
				X:      90.0,
				Y:      50.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{WestMid},
				Center: false,
				Bonus:  nil,
				X:      10.0,
				Y:      50.0,
			},
			{
				Type:   FeatureRoad,
				Edges:  []EdgeSegment{SouthMid},
				Center: false,
				Bonus:  nil,
				X:      50.0,
				Y:      10.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{NorthWest, WestNorth},
				Center: false,
				Bonus:  nil,
				X:      20.0,
				Y:      85.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{NorthEast, EastNorth},
				Center: false,
				Bonus:  nil,
				X:      87.0,
				Y:      80.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{EastSouth, SouthEast},
				Center: false,
				Bonus:  nil,
				X:      80.0,
				Y:      25.0,
			},
			{
				Type:   FeatureField,
				Edges:  []EdgeSegment{SouthWest, WestSouth},
				Center: false,
				Bonus:  nil,
				X:      15.0,
				Y:      20.0,
			},
		},
		Bonus: BonusNone,
		Count: 1,
	},
}

// StarterCatalog returns a copy of the built-in starter set, registered as
// "starter". Change the copy freely: give tiles your own IDs (say, to match
// your artwork) and register it under a new name.
func StarterCatalog() map[string]Tile {
	out := make(map[string]Tile, len(starterCatalog))
	for k, t := range starterCatalog {
		zones := make([]FeatureZone, len(t.Zones))
		copy(zones, t.Zones)
		t.Zones = zones
		out[k] = t
	}
	return out
}

// RegisterTileCatalog registers a tile catalog in the global registry
// It validates the catalog before registration and panics if validation fails.
// This ensures invalid catalogs cannot be registered, catching errors at init time.
func RegisterTileCatalog(catalog *TileCatalogInfo) {
	if catalog == nil {
		panic("cannot register nil catalog")
	}
	if catalog.ID == "" {
		panic("catalog ID cannot be empty")
	}
	if catalog.Tiles == nil {
		panic("catalog tiles cannot be nil")
	}

	// Validate the catalog before registration
	// This runs at init time, so there's no game overhead
	if err := ValidateTileCatalog(catalog.Tiles, catalog.ID); err != nil {
		panic(fmt.Sprintf("cannot register invalid tile catalog '%s': %v", catalog.ID, err))
	}

	catalogRegistry[catalog.ID] = catalog
}

// GetTileCatalog retrieves a catalog by ID from the registry
func GetTileCatalog(id string) (*TileCatalogInfo, error) {
	if id == "" {
		return nil, fmt.Errorf("tile catalog ID cannot be empty")
	}
	catalog, ok := catalogRegistry[id]
	if !ok {
		return nil, fmt.Errorf("tile catalog '%s' not found", id)
	}
	return catalog, nil
}

// MustGetTileCatalog retrieves a catalog by ID or panics if not found
// Use this for init-time lookups where failure should be a panic
func MustGetTileCatalog(id string) *TileCatalogInfo {
	catalog, err := GetTileCatalog(id)
	if err != nil {
		panic(err)
	}
	return catalog
}

// GetAllCatalogIDs returns all registered catalog IDs in sorted order
func GetAllCatalogIDs() []string {
	ids := make([]string, 0, len(catalogRegistry))
	for id := range catalogRegistry {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// GetTileByID returns a tile from the catalog by its ID (image/display id).
// Catalogs may be keyed by something other than tile.ID (a catalog can give several keys the same ID
// while tile.ID is tile-3, tile-20, etc.), so this checks the map key first then falls back to
// searching for a tile whose ID matches.
func GetTileByID(catalog map[string]Tile, id string) (Tile, bool) {
	if t, ok := catalog[id]; ok {
		return t, true
	}
	for _, t := range catalog {
		if t.ID == id {
			return t, true
		}
	}
	return Tile{}, false
}

// init registers the starter catalog
func init() {
	RegisterTileCatalog(&TileCatalogInfo{
		ID:    StarterCatalogID,
		Tiles: starterCatalog,
	})
}
