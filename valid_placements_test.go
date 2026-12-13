package tileengine

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetEmptyAdjacentPositions(t *testing.T) {
	t.Parallel()

	t.Run("empty board returns origin", func(t *testing.T) {
		board := NewGameBoard("test-creator")
		board.RebuildTileMap()

		positions := board.GetEmptyAdjacentPositions()

		assert.Len(t, positions, 1)
		assert.Contains(t, positions, Coord{X: 0, Y: 0})
	})

	t.Run("single tile returns 4 adjacent positions", func(t *testing.T) {
		board := NewGameBoard("test-creator")
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: Tile{ID: "tile-1"}},
		}
		board.RebuildTileMap()

		positions := board.GetEmptyAdjacentPositions()

		assert.Len(t, positions, 4)
		assert.Contains(t, positions, Coord{X: 0, Y: 1})  // North
		assert.Contains(t, positions, Coord{X: 1, Y: 0})  // East
		assert.Contains(t, positions, Coord{X: 0, Y: -1}) // South
		assert.Contains(t, positions, Coord{X: -1, Y: 0}) // West
	})

	t.Run("two adjacent tiles return 6 unique positions", func(t *testing.T) {
		board := NewGameBoard("test-creator")
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: Tile{ID: "tile-1"}},
			{Coord: Coord{X: 1, Y: 0}, Tile: Tile{ID: "tile-2"}},
		}
		board.RebuildTileMap()

		positions := board.GetEmptyAdjacentPositions()

		// Should have 6 unique positions (shared north/south between tiles don't duplicate)
		assert.Len(t, positions, 6)
	})

	t.Run("does not return positions with existing tiles", func(t *testing.T) {
		board := NewGameBoard("test-creator")
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: Tile{ID: "tile-1"}},
			{Coord: Coord{X: 1, Y: 0}, Tile: Tile{ID: "tile-2"}},
		}
		board.RebuildTileMap()

		positions := board.GetEmptyAdjacentPositions()

		// These positions have tiles, should not be in the result
		assert.NotContains(t, positions, Coord{X: 0, Y: 0})
		assert.NotContains(t, positions, Coord{X: 1, Y: 0})
	})
}

func TestGetValidPlacementsForTile_BasicCases(t *testing.T) {
	t.Parallel()

	t.Run("all positions valid for field-only tile", func(t *testing.T) {
		// Create a simple tile with all field edges
		allFieldTile := Tile{
			ID: "all-field",
			Zones: []FeatureZone{
				{
					Type:   FeatureField,
					Edges:  []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull},
					Center: false,
				},
			},
		}

		catalog := map[string]Tile{"all-field": allFieldTile}
		board := newBoardWithTestCatalog(t, catalog)

		// Place one all-field tile at origin
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: allFieldTile},
		}
		board.RebuildTileMap()

		placements := board.GetValidPlacementsForTile(allFieldTile)

		// All 4 adjacent positions should be valid
		assert.Len(t, placements, 4)

		// Each position should have all 4 rotations valid (field matches field)
		for _, placement := range placements {
			assert.Len(t, placement.Rotations, 4, "Position %v should have 4 valid rotations", placement.Coord)
			assert.Contains(t, placement.Rotations, 0)
			assert.Contains(t, placement.Rotations, 90)
			assert.Contains(t, placement.Rotations, 180)
			assert.Contains(t, placement.Rotations, 270)
		}
	})

	t.Run("road tile can connect to road", func(t *testing.T) {
		// Tile with road on north and south (straight road)
		straightRoadTile := Tile{
			ID: "straight-road",
			Zones: []FeatureZone{
				{
					Type:  FeatureRoad,
					Edges: []EdgeSegment{NorthMid, SouthMid},
				},
				{
					Type:  FeatureField,
					Edges: []EdgeSegment{NorthWest, NorthEast, EastFull, SouthEast, SouthWest, WestFull},
				},
			},
		}

		catalog := map[string]Tile{"straight-road": straightRoadTile}
		board := newBoardWithTestCatalog(t, catalog)

		// Place one road tile at origin
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: straightRoadTile},
		}
		board.RebuildTileMap()

		placements := board.GetValidPlacementsForTile(straightRoadTile)

		// Should find valid placements
		assert.NotEmpty(t, placements)

		// North position (0, 1) should be valid at rotation 0 (south of new tile connects to north of existing)
		northPlacement := findPlacement(placements, Coord{X: 0, Y: 1})
		assert.NotNil(t, northPlacement, "North position should have valid placements")
		assert.Contains(t, northPlacement.Rotations, 0, "Rotation 0 should be valid")
	})

	t.Run("city cannot connect to road", func(t *testing.T) {
		// Road tile
		roadTile := Tile{
			ID: "road",
			Zones: []FeatureZone{
				{
					Type:  FeatureRoad,
					Edges: []EdgeSegment{NorthMid, SouthMid},
				},
				{
					Type:  FeatureField,
					Edges: []EdgeSegment{NorthWest, NorthEast, EastFull, SouthEast, SouthWest, WestFull},
				},
			},
		}

		// City tile
		cityTile := Tile{
			ID: "city",
			Zones: []FeatureZone{
				{
					Type:  FeatureCity,
					Edges: []EdgeSegment{NorthFull},
				},
				{
					Type:  FeatureField,
					Edges: []EdgeSegment{EastFull, SouthFull, WestFull},
				},
			},
		}

		catalog := map[string]Tile{"road": roadTile, "city": cityTile}
		board := newBoardWithTestCatalog(t, catalog)

		// Place road tile at origin
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: roadTile},
		}
		board.RebuildTileMap()

		// Try to place city tile
		placements := board.GetValidPlacementsForTile(cityTile)

		// North position should NOT be valid at rotation 0 (city north vs road south)
		northPlacement := findPlacement(placements, Coord{X: 0, Y: 1})
		if northPlacement != nil {
			assert.NotContains(t, northPlacement.Rotations, 0, "Rotation 0 should not be valid (city vs road)")
		}
	})
}

func TestGetValidPlacementsForTile_Rotations(t *testing.T) {
	t.Parallel()

	t.Run("tile with city on north can be rotated to match", func(t *testing.T) {
		// Tile with city on north
		cityNorthTile := Tile{
			ID: "city-north",
			Zones: []FeatureZone{
				{
					Type:  FeatureCity,
					Edges: []EdgeSegment{NorthFull},
				},
				{
					Type:  FeatureField,
					Edges: []EdgeSegment{EastFull, SouthFull, WestFull},
				},
			},
		}

		catalog := map[string]Tile{"city-north": cityNorthTile}
		board := newBoardWithTestCatalog(t, catalog)

		// Place city tile at origin
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: cityNorthTile},
		}
		board.RebuildTileMap()

		// Try to place another city tile
		placements := board.GetValidPlacementsForTile(cityNorthTile)

		// South position should be valid at rotation 180 (city north rotated to south matches city north)
		southPlacement := findPlacement(placements, Coord{X: 0, Y: -1})
		assert.NotNil(t, southPlacement, "South position should have valid placements")
		assert.Contains(t, southPlacement.Rotations, 180, "Rotation 180 should be valid")
	})

	t.Run("all rotations tested for each position", func(t *testing.T) {
		// L-shaped road tile (north and east)
		lShapedRoad := Tile{
			ID: "l-road",
			Zones: []FeatureZone{
				{
					Type:  FeatureRoad,
					Edges: []EdgeSegment{NorthMid, EastMid},
				},
				{
					Type:  FeatureField,
					Edges: []EdgeSegment{NorthWest, NorthEast, EastNorth, EastSouth, SouthFull, WestFull},
				},
			},
		}

		catalog := map[string]Tile{"l-road": lShapedRoad}
		board := newBoardWithTestCatalog(t, catalog)

		// Place L-shaped road at origin
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: lShapedRoad},
		}
		board.RebuildTileMap()

		placements := board.GetValidPlacementsForTile(lShapedRoad)

		// Each placement should have been tested for all 4 rotations
		for _, placement := range placements {
			// At least one rotation should be valid, but not necessarily all
			assert.NotEmpty(t, placement.Rotations, "Position %v should have at least one valid rotation", placement.Coord)

			// All rotations in the list should be valid values
			for _, rot := range placement.Rotations {
				assert.Contains(t, []int{0, 90, 180, 270}, rot)
			}
		}
	})
}

func TestGetValidPlacementsForTile_ComplexBoard(t *testing.T) {
	t.Parallel()

	t.Run("multiple placed tiles create constrained positions", func(t *testing.T) {
		// Create tiles with different features
		roadTile := Tile{
			ID: "road",
			Zones: []FeatureZone{
				{Type: FeatureRoad, Edges: []EdgeSegment{NorthMid, SouthMid}},
				{Type: FeatureField, Edges: []EdgeSegment{NorthWest, NorthEast, EastFull, SouthEast, SouthWest, WestFull}},
			},
		}

		fieldTile := Tile{
			ID: "field",
			Zones: []FeatureZone{
				{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}},
			},
		}

		catalog := map[string]Tile{"road": roadTile, "field": fieldTile}
		board := newBoardWithTestCatalog(t, catalog)

		// Create a board with multiple tiles
		board.Tiles = []PlacedTile{
			{Coord: Coord{X: 0, Y: 0}, Tile: roadTile},
			{Coord: Coord{X: 1, Y: 0}, Tile: fieldTile},
			{Coord: Coord{X: 0, Y: 1}, Tile: fieldTile},
		}
		board.RebuildTileMap()

		// Try to place road tile at (1, 1) which has two neighbors
		placements := board.GetValidPlacementsForTile(roadTile)

		// Position (1, 1) has field tiles to south and west
		// Road tile with road N-S should not fit at rotation 0 (field doesn't match)
		// but might fit at rotations where roads face away from neighbors
		targetPlacement := findPlacement(placements, Coord{X: 1, Y: 1})
		if targetPlacement != nil {
			// Should have checked all rotations but only some may be valid
			// (depends on how edges line up with both neighbors)
			assert.NotEmpty(t, targetPlacement.Rotations)
		}
	})
}

func TestGetValidPlacementsForPlayer(t *testing.T) {
	t.Parallel()

	t.Run("calculates placements even when UI feature disabled", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.Config.ShowValidPlacements = false // UI feature disabled
		board.State = GameStatePlaying
		board.Turn.Phase = PhasePlace

		player := board.Players["p1"]
		player.TileRack = []Tile{{ID: "tile-1"}}

		result := board.GetValidPlacementsForPlayer()
		// The engine always calculates placements, whatever the display flag says
		assert.NotNil(t, result)
		assert.Contains(t, result, "tile-1")
	})

	t.Run("returns nil when not in place phase", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.Config.ShowValidPlacements = true
		board.State = GameStatePlaying
		board.Turn.Phase = PhaseMeeple

		player := board.Players["p1"]
		player.TileRack = []Tile{{ID: "tile-1"}}

		result := board.GetValidPlacementsForPlayer()
		assert.Nil(t, result)
	})

	t.Run("returns nil when game not playing", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.Config.ShowValidPlacements = true
		board.State = GameStateWaiting
		board.Turn.Phase = PhasePlace

		result := board.GetValidPlacementsForPlayer()
		assert.Nil(t, result)
	})

	t.Run("returns placements for all tiles in rack", func(t *testing.T) {
		fieldTile := Tile{
			ID:    "field",
			Zones: []FeatureZone{{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}}},
		}

		catalog := map[string]Tile{"field": fieldTile}
		board := newBoardWithTestCatalog(t, catalog)

		board.Config.ShowValidPlacements = true
		board.State = GameStatePlaying
		board.Turn.Phase = PhasePlace
		board.Turn.PlayerID = "p1"

		// Add initial tile
		board.Tiles = []PlacedTile{{Coord: Coord{X: 0, Y: 0}, Tile: fieldTile}}
		board.RebuildTileMap()

		// Give player 2 tiles in rack
		player := board.Players["p1"]
		player.TileRack = []Tile{
			{ID: "field1", Zones: []FeatureZone{{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}}}},
			{ID: "field2", Zones: []FeatureZone{{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}}}},
		}

		result := board.GetValidPlacementsForPlayer()

		require.NotNil(t, result)
		assert.Len(t, result, 2, "Should have placements for both tiles")
		assert.Contains(t, result, "field1")
		assert.Contains(t, result, "field2")
	})

	t.Run("returns empty map when no tiles in rack", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.Config.ShowValidPlacements = true
		board.State = GameStatePlaying
		board.Turn.Phase = PhasePlace
		board.Turn.PlayerID = "p1"

		player := board.Players["p1"]
		player.TileRack = []Tile{}

		result := board.GetValidPlacementsForPlayer()
		assert.Nil(t, result)
	})
}

func TestCanPlaceTileAtIgnorePhase(t *testing.T) {
	t.Parallel()

	t.Run("allows checking placement without phase validation", func(t *testing.T) {
		fieldTile := Tile{
			ID:    "field",
			Zones: []FeatureZone{{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}}},
		}

		board := NewGameBoard("test-creator")
		board.Tiles = []PlacedTile{{Coord: Coord{X: 0, Y: 0}, Tile: fieldTile}}
		board.RebuildTileMap()
		board.Turn.Phase = PhaseMeeple // Not place phase

		// CanPlaceTileAt would fail due to phase check
		err := board.CanPlaceTileAt(Coord{X: 1, Y: 0}, fieldTile)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot place tile during phase")

		// CanPlaceTileAtIgnorePhase should succeed
		err = board.CanPlaceTileAtIgnorePhase(Coord{X: 1, Y: 0}, fieldTile)
		assert.NoError(t, err)
	})

	t.Run("still validates position is empty", func(t *testing.T) {
		fieldTile := Tile{
			ID:    "field",
			Zones: []FeatureZone{{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}}},
		}

		board := NewGameBoard("test-creator")
		board.Tiles = []PlacedTile{{Coord: Coord{X: 0, Y: 0}, Tile: fieldTile}}
		board.RebuildTileMap()

		err := board.CanPlaceTileAtIgnorePhase(Coord{X: 0, Y: 0}, fieldTile)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "already placed")
	})

	t.Run("still validates edge matching", func(t *testing.T) {
		roadTile := Tile{
			ID: "road",
			Zones: []FeatureZone{
				{Type: FeatureRoad, Edges: []EdgeSegment{NorthMid, SouthMid}},
				{Type: FeatureField, Edges: []EdgeSegment{NorthWest, NorthEast, EastFull, SouthEast, SouthWest, WestFull}},
			},
		}

		cityTile := Tile{
			ID:    "city",
			Zones: []FeatureZone{{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}}},
		}

		board := NewGameBoard("test-creator")
		board.Tiles = []PlacedTile{{Coord: Coord{X: 0, Y: 0}, Tile: roadTile}}
		board.RebuildTileMap()

		// City doesn't match road
		err := board.CanPlaceTileAtIgnorePhase(Coord{X: 0, Y: 1}, cityTile)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "edge segment mismatch")
	})
}

// Helper function to find a placement by coordinate
func findPlacement(placements []ValidPlacement, coord Coord) *ValidPlacement {
	for i := range placements {
		if placements[i].Coord.X == coord.X && placements[i].Coord.Y == coord.Y {
			return &placements[i]
		}
	}
	return nil
}
