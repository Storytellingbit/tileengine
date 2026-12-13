package tileengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestMeepleFieldBug_Tile4AndTile9 reproduces the exact bug scenario where
// a meeple was allowed to be placed on tile-9's field when tile-4's field
// already had a meeple, even though they're in the same connected field feature.
//
// This test validates each connection in the field path step by step:
//  1. tile-4 (0,0) zone 2 [EastFull] → tile-6 (1,0) zone 2 [WestFull]
//  2. tile-6 (1,0) zone 2 [SouthFull] → tile-2 (1,-1) zone 0 [NorthFull]
//  3. tile-2 (1,-1) zone 0 [WestFull] → tile-8 (0,-1) zone 3 [EastFull]
//  4. tile-8 (0,-1) zone 3 [SouthEast] → tile-9 (0,-2) zone 0 [NorthEast after 90° rotation]
//     Note: tile-9 zone 0 originally has [NorthFull, EastFull, SouthEast, WestSouth],
//     which after 90° rotation becomes [EastFull, SouthFull, WestSouth, NorthEast]
func TestMeepleFieldBug_Tile4AndTile9(t *testing.T) {
	t.Parallel()

	board := NewGameBoard("test-creator")
	board.TileCatalog = meepleBugTestCatalog
	_ = board.AddPlayer("red-player", "Red")
	_ = board.AddPlayer("green-player", "Green")
	_ = board.StartGame()

	board.State = GameStatePlaying
	board.Turn = Turn{PlayerID: "red-player", Phase: PhaseMeeple}

	// Build the exact board state from the bug report
	// We'll add all tiles in the path between tile-4 and tile-9
	tiles := []struct {
		coord    Coord
		tileID   string
		rotation int
	}{
		{Coord{X: 0, Y: 0}, "tile-4", 0},
		{Coord{X: 1, Y: 0}, "tile-6", 0},
		{Coord{X: 2, Y: 0}, "tile-7", 0},
		{Coord{X: 2, Y: -1}, "tile-10", 0},
		{Coord{X: 0, Y: -1}, "tile-8", 0},
		{Coord{X: 1, Y: 1}, "tile-1", 270},
		{Coord{X: 1, Y: -1}, "tile-2", 0},
		{Coord{X: 0, Y: 1}, "tile-5", 0},
		{Coord{X: -1, Y: 1}, "tile-14", 0},
		{Coord{X: -1, Y: 0}, "tile-11", 90},
		{Coord{X: -1, Y: -1}, "tile-12", 270},
		{Coord{X: -1, Y: -2}, "tile-13", 0},
		{Coord{X: 0, Y: -2}, "tile-9", 90},
		{Coord{X: -2, Y: -1}, "tile-3", 90},
	}

	for _, tileData := range tiles {
		tile := meepleBugTestCatalog[tileData.tileID]
		if tileData.rotation != 0 {
			tile = tile.Rotated(tileData.rotation)
		}
		board.Tiles = append(board.Tiles, PlacedTile{
			Coord: tileData.coord,
			Tile:  tile,
		})
	}

	board.RebuildTileMap()

	// Get the tiles we need to verify
	tile4, _ := board.TileAt(Coord{X: 0, Y: 0})
	tile6, _ := board.TileAt(Coord{X: 1, Y: 0})
	tile2, _ := board.TileAt(Coord{X: 1, Y: -1})
	tile8, _ := board.TileAt(Coord{X: 0, Y: -1})
	tile9, _ := board.TileAt(Coord{X: 0, Y: -2})

	// Verify tile definitions after rotation
	t.Logf("\n=== TILE DEFINITIONS ===")
	t.Logf("tile-4 (0,0) zone 2: Type=%s, Edges=%v", tile4.Tile.Zones[2].Type, tile4.Tile.Zones[2].Edges)
	t.Logf("tile-6 (1,0) zone 2: Type=%s, Edges=%v", tile6.Tile.Zones[2].Type, tile6.Tile.Zones[2].Edges)
	t.Logf("tile-2 (1,-1) zone 0: Type=%s, Edges=%v", tile2.Tile.Zones[0].Type, tile2.Tile.Zones[0].Edges)
	t.Logf("tile-8 (0,-1) zone 3: Type=%s, Edges=%v", tile8.Tile.Zones[3].Type, tile8.Tile.Zones[3].Edges)
	t.Logf("tile-9 (0,-2) zone 0: Type=%s, Edges=%v", tile9.Tile.Zones[0].Type, tile9.Tile.Zones[0].Edges)
	t.Logf("tile-9 (0,-2) zone 2: Type=%s, Edges=%v", tile9.Tile.Zones[2].Type, tile9.Tile.Zones[2].Edges)

	// Step 1: Verify tile-4 zone 2 connects to tile-6 zone 2 via East→West
	t.Logf("\n=== STEP 1: tile-4 (0,0) zone 2 [EastFull] → tile-6 (1,0) zone 2 [WestFull] ===")
	hasEastFull := false
	for _, edge := range tile4.Tile.Zones[2].Edges {
		if edge == EastFull {
			hasEastFull = true
			break
		}
	}
	assert.True(t, hasEastFull, "tile-4 zone 2 should have EastFull edge")

	hasWestFull := false
	for _, edge := range tile6.Tile.Zones[2].Edges {
		if edge == WestFull {
			hasWestFull = true
			break
		}
	}
	assert.True(t, hasWestFull, "tile-6 zone 2 should have WestFull edge")
	assert.Equal(t, tile4.Tile.Zones[2].Type, tile6.Tile.Zones[2].Type, "Both zones should be the same feature type")

	// Step 2: Verify tile-6 zone 2 connects to tile-2 zone 0 via South→North
	t.Logf("\n=== STEP 2: tile-6 (1,0) zone 2 [SouthFull] → tile-2 (1,-1) zone 0 [NorthFull] ===")
	hasSouthFull := false
	for _, edge := range tile6.Tile.Zones[2].Edges {
		if edge == SouthFull {
			hasSouthFull = true
			break
		}
	}
	assert.True(t, hasSouthFull, "tile-6 zone 2 should have SouthFull edge")

	hasNorthFull := false
	for _, edge := range tile2.Tile.Zones[0].Edges {
		if edge == NorthFull {
			hasNorthFull = true
			break
		}
	}
	assert.True(t, hasNorthFull, "tile-2 zone 0 should have NorthFull edge")
	assert.Equal(t, tile6.Tile.Zones[2].Type, tile2.Tile.Zones[0].Type, "Both zones should be the same feature type")

	// Step 3: Verify tile-2 zone 0 connects to tile-8 zone 3 via West→East
	t.Logf("\n=== STEP 3: tile-2 (1,-1) zone 0 [WestFull] → tile-8 (0,-1) zone 3 [EastFull] ===")
	hasWestFull2 := false
	for _, edge := range tile2.Tile.Zones[0].Edges {
		if edge == WestFull {
			hasWestFull2 = true
			break
		}
	}
	assert.True(t, hasWestFull2, "tile-2 zone 0 should have WestFull edge")

	hasEastFull3 := false
	for _, edge := range tile8.Tile.Zones[3].Edges {
		if edge == EastFull {
			hasEastFull3 = true
			break
		}
	}
	assert.True(t, hasEastFull3, "tile-8 zone 3 should have EastFull edge")
	assert.Equal(t, tile2.Tile.Zones[0].Type, tile8.Tile.Zones[3].Type, "Both zones should be the same feature type")

	// Step 4: Verify tile-8 zone 3 connects to tile-9 zone 0 via SouthEast→NorthEast
	t.Logf("\n=== STEP 4: tile-8 (0,-1) zone 3 [SouthEast] → tile-9 (0,-2) zone 0 [NorthEast after 90° rotation] ===")
	hasSouthEast := false
	for _, edge := range tile8.Tile.Zones[3].Edges {
		if edge == SouthEast {
			hasSouthEast = true
			break
		}
	}
	assert.True(t, hasSouthEast, "tile-8 zone 3 should have SouthEast edge")

	// tile-9 zone 0 rotated 90°: original [NorthFull, EastFull, SouthEast, WestNorth]
	// becomes [EastFull, SouthFull, WestSouth, NorthEast]
	// We need to check if it has NorthEast after rotation
	hasNorthEast := false
	for _, edge := range tile9.Tile.Zones[0].Edges {
		if edge == NorthEast {
			hasNorthEast = true
			break
		}
	}
	assert.True(t, hasNorthEast, "tile-9 zone 0 should have NorthEast edge after 90° rotation")
	assert.Equal(t, tile8.Tile.Zones[3].Type, tile9.Tile.Zones[0].Type, "Both zones should be the same feature type")

	// Now test the actual exploreFeature logic
	t.Logf("\n=== TESTING exploreFeature ===")

	// Explore from tile-4 zone 2
	feature4, _ := board.exploreFeature(Coord{X: 0, Y: 0}, tile4.Tile.Zones[2], 2)
	t.Logf("Feature starting from tile-4 (0,0) zone 2:")
	t.Logf("  Feature ID: %s", feature4.ID)
	t.Logf("  Feature has %d zones:", len(feature4.Zones))
	for _, z := range feature4.Zones {
		tile, _ := board.TileAt(z.Coord)
		t.Logf("    (%d,%d) zone %d - %s", z.Coord.X, z.Coord.Y, z.ZoneIndex, tile.Tile.ID)
	}

	// Check if tile-9 zone 0 is included
	foundTile9 := false
	for _, z := range feature4.Zones {
		if z.Coord.X == 0 && z.Coord.Y == -2 && z.ZoneIndex == 0 {
			foundTile9 = true
			break
		}
	}

	if !foundTile9 {
		t.Errorf("FAILED: tile-9 (0,-2) zone 0 was NOT found in the feature group starting from tile-4")
		t.Logf("Expected path: tile-4 (0,0) z2 → tile-6 (1,0) z2 → tile-2 (1,-1) z0 → tile-8 (0,-1) z3 → tile-9 (0,-2) z0")
	} else {
		t.Logf("SUCCESS: tile-9 (0,-2) zone 0 IS in the same feature as tile-4 (0,0) zone 2")
	}

	// Place first meeple on tile-4 at (0, 0) zone 2 (field with edges [EastFull, WestFull])
	board.LastPlacedTile = &Coord{X: 0, Y: 0}
	err := board.CanPlaceMeepleAt("red-player", Coord{X: 0, Y: 0}, 2)
	assert.NoError(t, err, "First meeple placement on tile-4 field should be allowed")

	board.Meeples = append(board.Meeples, &Meeple{
		PlayerID:  "red-player",
		ZoneIndex: 2,
		Coord:     Coord{X: 0, Y: 0},
		Type:      "default",
		Active:    true,
	})

	// Now try to place second meeple on tile-9 at (0, -2) zone 0
	// This should be REJECTED because zone 0 is now connected to tile-4's field
	board.LastPlacedTile = &Coord{X: 0, Y: -2}
	err = board.CanPlaceMeepleAt("red-player", Coord{X: 0, Y: -2}, 0)

	assert.Error(t, err, "Second meeple placement should be REJECTED - field already has a meeple")
	if err != nil {
		assert.Contains(t, err.Error(), "feature already has a meeple", "Error message should indicate feature is already occupied")
	} else {
		t.Error("BUG: Second meeple placement was ALLOWED but should have been REJECTED")
	}
}
