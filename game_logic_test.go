package tileengine

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newBoardWithPlayers(t *testing.T) *GameBoard {
	board := NewGameBoard("test-creator")
	require.NoError(t, board.AddPlayer("p1", "Alice"))
	require.NoError(t, board.AddPlayer("p2", "Bob"))
	// Set deterministic RNG for reproducible tests (seed 42)
	board.SetRNG(rand.New(rand.NewSource(42)))
	return board
}

// newBoardWithTestCatalog creates a board with a custom tile catalog for isolated testing
func newBoardWithTestCatalog(t *testing.T, catalog map[string]Tile) *GameBoard {
	// Create board manually with the custom catalog to ensure DrawPile is populated from it
	board := &GameBoard{
		State:          GameStateWaiting,
		tileMap:        make(map[string]PlacedTile),
		Tiles:          []PlacedTile{},
		Meeples:        []*Meeple{},
		Players:        make(map[string]*Player),
		Turn:           Turn{Phase: PhaseDraw},
		Order:          []string{},
		Index:          0,
		DrawPile:       []string{},
		ScoredFeatures: make(map[string]bool),
		CreatorID:      "test-creator",
		Config:         DefaultGameConfig(),
		TileCatalog:    catalog,
	}

	// Populate DrawPile from custom catalog respecting tile counts
	for id, tile := range catalog {
		count := tile.Count
		if count <= 0 {
			count = 1
		}
		for i := 0; i < count; i++ {
			board.DrawPile = append(board.DrawPile, id)
		}
	}

	require.NoError(t, board.AddPlayer("p1", "Alice"))
	require.NoError(t, board.AddPlayer("p2", "Bob"))
	return board
}

// Helper function to check if a slice contains a segment
func containsSegment(slice []EdgeSegment, item EdgeSegment) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func newBoardForDrawTest(drawPile []string, tiles map[string]Tile) *GameBoard {
	// Note: This function creates a board with a custom tile set
	// The caller is responsible for managing the TileCatalog if needed
	return &GameBoard{
		State:          GameStatePlaying,
		Tiles:          []PlacedTile{},
		Meeples:        []*Meeple{},
		Players:        make(map[string]*Player),
		Turn:           Turn{Phase: PhaseDraw},
		Order:          []string{"p1"},
		Index:          0,
		tileMap:        make(map[string]PlacedTile),
		DrawPile:       drawPile,
		ScoredFeatures: make(map[string]bool),
	}
}

func TestTurnProgressionWithMeeplePlacement(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	assert.Equal(t, PhaseDraw, board.Turn.Phase)
	assert.Equal(t, "p1", board.Turn.PlayerID)

	_ = board.AdvanceTurn()
	assert.Equal(t, PhasePlace, board.Turn.Phase)

	tile := Tile{ID: "T1", Zones: []FeatureZone{{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}}}}
	require.NoError(t, board.PlaceTile(Coord{0, 0}, tile))
	assert.Equal(t, PhaseMeeple, board.Turn.Phase)

	require.NoError(t, board.PlaceMeeple(Coord{0, 0}, 0, "p1"))
	assert.Equal(t, PhaseScore, board.Turn.Phase)

	_ = board.AdvanceTurn()
	assert.Equal(t, PhaseEnd, board.Turn.Phase)
	_ = board.AdvanceTurn()
	assert.Equal(t, "p2", board.Turn.PlayerID)
	assert.Equal(t, PhaseDraw, board.Turn.Phase)
}

func TestTileRotation(t *testing.T) {
	t.Parallel()
	tile := Tile{ID: "R1", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{NorthFull}}}}

	tests := map[string]struct {
		degrees int
		expect  EdgeSegment
	}{
		"90 degrees":  {90, EastFull},
		"180 degrees": {180, SouthFull},
		"270 degrees": {270, WestFull},
		"360 degrees": {360, NorthFull},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, []EdgeSegment{tc.expect}, tile.Rotated(tc.degrees).Zones[0].Edges)
		})
	}
}

func TestSegmentsOnDirection(t *testing.T) {
	t.Parallel()
	tile := Tile{
		ID: "T1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
			{Type: FeatureRoad, Edges: []EdgeSegment{EastFull}},
		},
	}

	tests := map[string]struct {
		dir      Direction
		expected map[EdgeSegment]Feature
	}{
		"north": {North, map[EdgeSegment]Feature{NorthFull: FeatureCity}},
		"east":  {East, map[EdgeSegment]Feature{EastFull: FeatureRoad}},
		"south": {South, map[EdgeSegment]Feature{}},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.expected, tile.SegmentsOnDirection(tc.dir))
		})
	}
}

func FuzzTileRotation(f *testing.F) {
	tile := Tile{Zones: []FeatureZone{{Edges: []EdgeSegment{NorthFull}}}}
	f.Fuzz(func(t *testing.T, degrees int) {
		_ = tile.Rotated(degrees) // Should not panic
	})
}

func FuzzCoordNeighbors(f *testing.F) {
	f.Fuzz(func(t *testing.T, x, y int) {
		c := Coord{X: x, Y: y}
		_ = c.Neighbors() // Should not panic
	})
}

func TestIsPlayersTurn(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	assert.True(t, board.IsPlayersTurn("p1"))
	assert.False(t, board.IsPlayersTurn("p2"))
}

func TestCoordNeighbors(t *testing.T) {
	t.Parallel()
	coord := Coord{X: 0, Y: 0}
	neighbors := coord.Neighbors()

	assert.Equal(t, Coord{0, 1}, neighbors[North])
	assert.Equal(t, Coord{1, 0}, neighbors[East])
	assert.Equal(t, Coord{0, -1}, neighbors[South])
	assert.Equal(t, Coord{-1, 0}, neighbors[West])
}

func TestGetTiles(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	board.Turn.Phase = PhasePlace
	tile := Tile{ID: "T1", Zones: []FeatureZone{{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}}}}
	_ = board.PlaceTile(Coord{0, 0}, tile)

	tiles := board.GetTiles()
	assert.Len(t, tiles, 1)
	assert.Equal(t, Coord{0, 0}, tiles[0].Coord)
	assert.Equal(t, "T1", tiles[0].Tile.ID)
}

func TestRebuildTileMap(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	board.Turn.Phase = PhasePlace
	tile := Tile{ID: "T1", Zones: []FeatureZone{{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}}}}
	_ = board.PlaceTile(Coord{0, 0}, tile)

	board.tileMap = make(map[string]PlacedTile)
	board.RebuildTileMap()

	key := CoordKey(Coord{0, 0})
	assert.Contains(t, board.tileMap, key)
	assert.Equal(t, "T1", board.tileMap[key].Tile.ID)
}

func TestCanPlaceTileWithRotation(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	board.Turn.Phase = PhasePlace
	topTile := Tile{ID: "C1", Zones: []FeatureZone{{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}}}}
	topCoord := Coord{0, 0}
	_ = board.PlaceTile(topCoord, topTile)

	board.Turn.Phase = PhasePlace
	bottomTile := Tile{ID: "C2", Zones: []FeatureZone{{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}}}}
	coordBelow := Coord{0, -1}
	rotated := bottomTile.Rotated(180)
	err := board.CanPlaceTileAt(coordBelow, rotated)
	assert.NoError(t, err)

	mismatch := bottomTile.Rotated(90)
	err = board.CanPlaceTileAt(coordBelow, mismatch)
	assert.Error(t, err)
}

func TestGameStateResponse(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.Turn.Phase = PhasePlace

	tile := Tile{ID: "T100", Zones: []FeatureZone{{Type: FeatureField, Edges: []EdgeSegment{EastFull}}}}
	require.NoError(t, board.PlaceTile(Coord{3, 2}, tile))

	resp := board.GameStateResponse()
	assert.Len(t, resp.Tiles, 1)
	assert.Equal(t, Coord{3, 2}, resp.Tiles[0].Coord)
	assert.Equal(t, "T100", resp.Tiles[0].Tile.ID)
	assert.Equal(t, 2, len(resp.Players))
	assert.Equal(t, board.Turn.PlayerID, resp.Turn.PlayerID)
	assert.Equal(t, board.Turn.Phase, resp.Turn.Phase)
	assert.Equal(t, board.State, resp.State)
}

func TestGameStateTransitions(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")

	assert.Equal(t, GameStateWaiting, board.State)

	err := board.StartGame()
	assert.Error(t, err)
	assert.Equal(t, GameStateWaiting, board.State)

	_ = board.AddPlayer("p1", "Alice")
	_ = board.AddPlayer("p2", "Bob")
	err = board.StartGame()
	assert.NoError(t, err)
	assert.Equal(t, GameStatePlaying, board.State)

	err = board.StartGame()
	assert.Error(t, err)
	assert.Equal(t, GameStatePlaying, board.State)
}

func TestPlayerJoiningRules(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")

	err := board.AddPlayer("p1", "Alice")
	assert.NoError(t, err)

	board.AddPlayer("p2", "Bob")
	_ = board.StartGame()
	err = board.AddPlayer("p3", "Charlie")
	assert.Error(t, err)
	assert.Equal(t, GameStatePlaying, board.State)
}

func TestCanStartGame(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	assert.False(t, board.CanStart())

	board.AddPlayer("p1", "Alice")
	assert.False(t, board.CanStart())

	board.AddPlayer("p2", "Bob")
	assert.True(t, board.CanStart())

	_ = board.StartGame()
	assert.False(t, board.CanStart())
}

func TestCanPlaceMeepleAt_EdgeCases(t *testing.T) {
	t.Parallel()
	tile := Tile{ID: "T1", Zones: []FeatureZone{{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}}}}

	testCases := []struct {
		name      string
		playerID  string
		coord     Coord
		zoneIndex int
		setup     func(board *GameBoard)
		expectErr string
	}{
		{
			name:      "no meeples left",
			playerID:  "p1",
			coord:     Coord{0, 0},
			zoneIndex: 0,
			setup: func(board *GameBoard) {
				board.AddPlayer("p1", "Alice")
				board.AddPlayer("p2", "Bob")
				_ = board.StartGame()
				// Clear tile racks for testing
				for _, player := range board.Players {
					player.TileRack = []Tile{}
				}
				// Set current player to have no meeples (starting player is randomized)
				currentPlayerID := board.Turn.PlayerID
				board.Players[currentPlayerID].Meeples = 0
				board.Turn.Phase = PhasePlace
				_ = board.PlaceTile(Coord{0, 0}, tile)
				board.Turn.Phase = PhaseMeeple
			},
			expectErr: "no meeples left",
		},
		{
			name:      "no tile at coordinate",
			playerID:  "p1",
			coord:     Coord{1, 1},
			zoneIndex: 0,
			setup: func(board *GameBoard) {
				board.AddPlayer("p1", "Alice")
				board.AddPlayer("p2", "Bob")
				_ = board.StartGame()
				board.Turn.Phase = PhaseMeeple
			},
			expectErr: "no tile at given coordinate",
		},
		{
			name:      "zone does not exist",
			playerID:  "p1",
			coord:     Coord{0, 0},
			zoneIndex: 99,
			setup: func(board *GameBoard) {
				board.AddPlayer("p1", "Alice")
				board.AddPlayer("p2", "Bob")
				_ = board.StartGame()
				// Clear tile racks for testing
				for _, player := range board.Players {
					player.TileRack = []Tile{}
				}
				board.Turn.Phase = PhasePlace
				_ = board.PlaceTile(Coord{0, 0}, tile)
				board.Turn.Phase = PhaseMeeple
			},
			expectErr: "zone index 99 does not exist",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			board := NewGameBoard("test-creator")
			tc.setup(board)
			// Use current player ID since starting player is randomized
			currentPlayerID := board.Turn.PlayerID
			err := board.CanPlaceMeepleAt(currentPlayerID, tc.coord, tc.zoneIndex)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), tc.expectErr)
		})
	}
}

func TestPlaceTileInvalidPhases(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	tile := Tile{ID: "T2"}
	for _, phase := range []TurnPhase{PhaseDraw, PhaseMeeple, PhaseScore, PhaseEnd} {
		board.Turn.Phase = phase
		err := board.PlaceTile(Coord{1, 1}, tile)
		assert.ErrorContains(t, err, "cannot place tile")
	}
}

func TestAddPlayerLimit(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	for i := 0; i < MaxPlayers; i++ {
		err := board.AddPlayer(fmt.Sprintf("p%d", i), "X")
		assert.NoError(t, err)
	}
	err := board.AddPlayer("overflow", "Extra")
	assert.ErrorContains(t, err, "game is full")
}

func TestPlaceMeeple_InvalidCases(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	board.AddPlayer("p1", "Alice")
	board.Turn.Phase = PhaseMeeple

	err := board.PlaceMeeple(Coord{0, 0}, 0, "p1")
	assert.Error(t, err)
}

func TestPlaceTile_DuplicateCoordFails(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	board.Turn.Phase = PhasePlace
	tile := Tile{ID: "T1"}

	require.NoError(t, board.PlaceTile(Coord{0, 0}, tile))

	// Reset phase to allow tile placement again
	board.Turn.Phase = PhasePlace
	err := board.PlaceTile(Coord{0, 0}, tile)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "already exists")
}

func TestRebuildFeatureMap_WithMeeple(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	_ = board.StartGame()

	// Clear tile racks for testing since we want to place custom tiles
	for _, player := range board.Players {
		player.TileRack = []Tile{}
	}

	tile := Tile{
		ID: "T100",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
			{Type: FeatureRoad, Edges: []EdgeSegment{SouthFull}},
		},
	}
	coord := Coord{0, 0}
	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(coord, tile))

	board.Turn.Phase = PhaseMeeple
	currentPlayerID := board.Turn.PlayerID
	require.NoError(t, board.PlaceMeeple(coord, 0, currentPlayerID))

	featureMap := board.RebuildFeatureMap()

	// Find the city feature group
	var cityGroup *FeatureGroup
	for _, fg := range featureMap {
		if fg.Type == FeatureCity {
			cityGroup = fg
			break
		}
	}
	require.NotNil(t, cityGroup, "expected city feature group")
	assert.Len(t, cityGroup.Zones, 1)
	assert.Len(t, cityGroup.Meeples, 1)
	assert.Equal(t, currentPlayerID, cityGroup.Meeples[0].PlayerID)
	assert.Equal(t, 0, cityGroup.Meeples[0].ZoneIndex)
	assert.Equal(t, coord, cityGroup.Meeples[0].Coord)
}

func TestRebuildFeatureMap_MultiTileFeature(t *testing.T) {
	t.Parallel()
	// This test verifies that when features get connected after meeples are placed,
	// the feature map correctly shows multiple meeples in the same feature
	board := newBoardWithPlayers(t)

	// Manually set up the board state to test feature map building
	board.Tiles = []PlacedTile{
		{
			Coord: Coord{0, 0},
			Tile: Tile{
				ID: "R1",
				Zones: []FeatureZone{
					{Type: FeatureRoad, Edges: []EdgeSegment{EastFull}},
				},
			},
		},
		{
			Coord: Coord{1, 0},
			Tile: Tile{
				ID: "R2",
				Zones: []FeatureZone{
					{Type: FeatureRoad, Edges: []EdgeSegment{WestFull}},
				},
			},
		},
	}

	// Add meeples that were placed before the features were connected
	board.Meeples = []*Meeple{
		{
			PlayerID:  "p1",
			Coord:     Coord{0, 0},
			ZoneIndex: 0,
			Type:      "default",
			Active:    true,
		},
		{
			PlayerID:  "p2",
			Coord:     Coord{1, 0},
			ZoneIndex: 0,
			Type:      "default",
			Active:    true,
		},
	}

	board.RebuildTileMap()
	featureMap := board.RebuildFeatureMap()

	// We expect a single feature group of type road with 2 zones and 2 meeples
	var roadGroup *FeatureGroup
	for _, fg := range featureMap {
		if fg.Type == FeatureRoad && len(fg.Zones) == 2 {
			roadGroup = fg
			break
		}
	}
	require.NotNil(t, roadGroup, "expected road group with 2 zones")
	assert.Len(t, roadGroup.Zones, 2)
	assert.Len(t, roadGroup.Meeples, 2)

	// Both players should have meeples in the feature
	playerIDs := make([]string, len(roadGroup.Meeples))
	for i, m := range roadGroup.Meeples {
		playerIDs[i] = m.PlayerID
	}
	assert.ElementsMatch(t, []string{"p1", "p2"}, playerIDs)
}

func TestRebuildFeatureMap_LShapedCity(t *testing.T) {
	t.Parallel()
	// This test verifies L-shaped feature detection
	board := newBoardWithPlayers(t)

	// Manually set up an L-shaped city
	board.Tiles = []PlacedTile{
		{
			Coord: Coord{0, 0},
			Tile: Tile{
				ID: "C1",
				Zones: []FeatureZone{
					{Type: FeatureCity, Edges: []EdgeSegment{EastFull, SouthFull}},
				},
			},
		},
		{
			Coord: Coord{1, 0},
			Tile: Tile{
				ID: "C2",
				Zones: []FeatureZone{
					{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
				},
			},
		},
		{
			Coord: Coord{0, -1},
			Tile: Tile{
				ID: "C3",
				Zones: []FeatureZone{
					{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
				},
			},
		},
	}

	// Add meeples
	board.Meeples = []*Meeple{
		{
			PlayerID:  "p1",
			Coord:     Coord{0, 0},
			ZoneIndex: 0,
			Type:      "default",
			Active:    true,
		},
		{
			PlayerID:  "p2",
			Coord:     Coord{1, 0},
			ZoneIndex: 0,
			Type:      "default",
			Active:    true,
		},
	}

	board.RebuildTileMap()
	featureMap := board.RebuildFeatureMap()

	var cityGroup *FeatureGroup
	for _, fg := range featureMap {
		if fg.Type == FeatureCity && len(fg.Zones) == 3 {
			cityGroup = fg
			break
		}
	}

	require.NotNil(t, cityGroup, "expected a single L-shaped city group")
	assert.Len(t, cityGroup.Zones, 3)
	assert.Len(t, cityGroup.Meeples, 2)

	// Both meeples should be from p1 and p2
	playerIDs := make([]string, len(cityGroup.Meeples))
	for i, m := range cityGroup.Meeples {
		playerIDs[i] = m.PlayerID
	}
	assert.ElementsMatch(t, []string{"p1", "p2"}, playerIDs)
}

func TestIsCityComplete_SingleTileClosed(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.Turn.Phase = PhasePlace
	tile := Tile{
		ID: "C",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{}}, // no edges = trivially complete
		},
	}
	require.NoError(t, board.PlaceTile(Coord{0, 0}, tile))

	group := &FeatureGroup{
		Type:  FeatureCity,
		Zones: []FeatureZoneCoord{{Coord: Coord{0, 0}, ZoneIndex: 0}},
	}
	assert.True(t, board.IsCityComplete(group))
}

func TestIsCityComplete_TwoTileCity(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.Turn.Phase = PhasePlace

	// Tile 1 at (0,0) — city with east edge
	tile1 := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}
	require.NoError(t, board.PlaceTile(Coord{0, 0}, tile1))

	// Tile 2 at (1,0) — city with west edge
	tile2 := Tile{
		ID: "C2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}
	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{1, 0}, tile2))

	group := &FeatureGroup{
		Type: FeatureCity,
		Zones: []FeatureZoneCoord{
			{Coord: Coord{0, 0}, ZoneIndex: 0},
			{Coord: Coord{1, 0}, ZoneIndex: 0},
		},
	}

	assert.True(t, board.IsCityComplete(group), "expected two-tile city to be complete")
}

func TestIsCityComplete_IncompleteDueToMissingTile(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.Turn.Phase = PhasePlace

	tile := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}
	require.NoError(t, board.PlaceTile(Coord{0, 0}, tile))

	group := &FeatureGroup{
		Type: FeatureCity,
		Zones: []FeatureZoneCoord{
			{Coord: Coord{0, 0}, ZoneIndex: 0},
		},
	}

	assert.False(t, board.IsCityComplete(group), "expected incomplete city due to missing neighbor")
}

func TestIsCityComplete_FourTileSquare(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Define 4 tiles forming a closed city square
	tile00 := Tile{
		ID: "C00",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, EastFull}},
		},
	}
	tile10 := Tile{
		ID: "C10",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, WestFull}},
		},
	}
	tile11 := Tile{
		ID: "C11",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull, WestFull}},
		},
	}
	tile01 := Tile{
		ID: "C01",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, SouthFull}},
		},
	}

	// Place tiles in the correct positions
	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{0, 0}, tile00))

	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{1, 0}, tile10))

	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{1, 1}, tile11))

	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{0, 1}, tile01))

	// Define feature group with all zones
	group := &FeatureGroup{
		Type: FeatureCity,
		Zones: []FeatureZoneCoord{
			{Coord: Coord{0, 0}, ZoneIndex: 0},
			{Coord: Coord{1, 0}, ZoneIndex: 0},
			{Coord: Coord{1, 1}, ZoneIndex: 0},
			{Coord: Coord{0, 1}, ZoneIndex: 0},
		},
	}

	assert.True(t, board.IsCityComplete(group), "expected 4-tile loop city to be complete")
}

func TestIsCityComplete_FourTileSquare_MissingOneTile(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Define 3 of the 4 tiles (omit the top-right corner)
	tile00 := Tile{
		ID: "C00",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, EastFull}},
		},
	}
	tile10 := Tile{
		ID: "C10",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, WestFull}},
		},
	}
	tile01 := Tile{
		ID: "C01",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, SouthFull}},
		},
	}

	// Place only 3 tiles
	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{0, 0}, tile00))

	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{1, 0}, tile10))

	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{0, 1}, tile01))

	// Define feature group — includes the zone from the missing tile
	group := &FeatureGroup{
		Type: FeatureCity,
		Zones: []FeatureZoneCoord{
			{Coord: Coord{0, 0}, ZoneIndex: 0},
			{Coord: Coord{1, 0}, ZoneIndex: 0},
			{Coord: Coord{0, 1}, ZoneIndex: 0},
			{Coord: Coord{1, 1}, ZoneIndex: 0}, // <- not placed!
		},
	}

	assert.False(t, board.IsCityComplete(group), "expected incomplete city due to missing tile")
}

func TestIsRoadComplete_TwoTileStraight(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	tile1 := Tile{
		ID: "R1",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
		},
	}
	tile2 := Tile{
		ID: "R2",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
		{Coord: Coord{1, 0}, Tile: tile2},
	}
	board.RebuildTileMap()

	group := &FeatureGroup{
		Type: FeatureRoad,
		Zones: []FeatureZoneCoord{
			{Coord: Coord{0, 0}, ZoneIndex: 0},
			{Coord: Coord{1, 0}, ZoneIndex: 0},
		},
	}

	assert.False(t, board.IsRoadComplete(group), "expected 2-tile straight road to be incomplete")
}

func TestIsRoadComplete_FourTileLoop(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: Tile{ID: "T00", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{NorthFull, EastFull}}}}},
		{Coord: Coord{1, 0}, Tile: Tile{ID: "T10", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{NorthFull, WestFull}}}}},
		{Coord: Coord{1, 1}, Tile: Tile{ID: "T11", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{SouthFull, WestFull}}}}},
		{Coord: Coord{0, 1}, Tile: Tile{ID: "T01", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{EastFull, SouthFull}}}}},
	}
	board.RebuildTileMap()

	group := &FeatureGroup{
		Type: FeatureRoad,
		Zones: []FeatureZoneCoord{
			{Coord: Coord{0, 0}, ZoneIndex: 0},
			{Coord: Coord{1, 0}, ZoneIndex: 0},
			{Coord: Coord{1, 1}, ZoneIndex: 0},
			{Coord: Coord{0, 1}, ZoneIndex: 0},
		},
	}

	assert.True(t, board.IsRoadComplete(group), "expected 4-tile road loop to be complete")
}

func TestIsRoadComplete_IncompleteOpenEnd(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	tile := Tile{
		ID: "R1",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{EastFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile},
	}
	board.RebuildTileMap()

	group := &FeatureGroup{
		Type: FeatureRoad,
		Zones: []FeatureZoneCoord{
			{Coord: Coord{0, 0}, ZoneIndex: 0},
		},
	}

	assert.False(t, board.IsRoadComplete(group), "expected open-ended road to be incomplete")
}

func TestScoreCompletedFeatures_StraightRoad(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.ScoredFeatures = make(map[string]bool)

	tile1 := Tile{
		ID: "R1",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
		},
	}
	tile2 := Tile{
		ID: "R2",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
		},
	}
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
		{Coord: Coord{1, 0}, Tile: tile2},
	}
	board.RebuildTileMap()

	board.Meeples = []*Meeple{
		{
			PlayerID:  "p1",
			Coord:     Coord{0, 0},
			ZoneIndex: 0,
			Type:      "default",
			Active:    true,
		},
	}
	board.Players["p1"].Meeples = 6 // spent 1

	_ = board.ScoreCompletedFeatures()

	assert.Equal(t, 0, board.Players["p1"].InGameScore, "expected 0 points for incomplete 2-tile road")
	assert.True(t, board.Meeples[0].Active, "meeple should remain active on incomplete road")
	assert.Equal(t, 6, board.Players["p1"].Meeples, "meeple count should remain unchanged")
}

func TestScoreCompletedFeatures_ContestedRoad(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.ScoredFeatures = make(map[string]bool)

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: Tile{ID: "R1", Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
		}}},
		{Coord: Coord{1, 0}, Tile: Tile{ID: "R2", Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
		}}},
	}
	board.RebuildTileMap()

	board.Meeples = []*Meeple{
		{PlayerID: "p1", Coord: Coord{0, 0}, Type: "default", Active: true},
		{PlayerID: "p2", Coord: Coord{1, 0}, Type: "default", Active: true},
	}
	board.Players["p1"].Meeples = 6
	board.Players["p2"].Meeples = 6

	_ = board.ScoreCompletedFeatures()

	assert.Equal(t, 0, board.Players["p1"].InGameScore)
	assert.Equal(t, 0, board.Players["p2"].InGameScore)
	assert.True(t, board.Meeples[0].Active)
	assert.True(t, board.Meeples[1].Active)
	assert.Equal(t, 6, board.Players["p1"].Meeples)
	assert.Equal(t, 6, board.Players["p2"].Meeples)
}

func TestScoreCompletedFeatures_IncompleteRoad(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.ScoredFeatures = make(map[string]bool)

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: Tile{ID: "R1", Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{EastFull}},
		}}},
	}
	board.RebuildTileMap()

	board.Meeples = []*Meeple{
		{PlayerID: "p1", Coord: Coord{0, 0}, Type: "default", Active: true},
	}
	board.Players["p1"].Meeples = 6

	_ = board.ScoreCompletedFeatures()

	assert.Equal(t, 0, board.Players["p1"].InGameScore)
	assert.True(t, board.Meeples[0].Active)
	assert.Equal(t, 6, board.Players["p1"].Meeples)
}

func TestScoreCompletedFeatures_FourTileRoadLoop(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.ScoredFeatures = make(map[string]bool)

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: Tile{ID: "T00", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{NorthFull, EastFull}}}}},
		{Coord: Coord{1, 0}, Tile: Tile{ID: "T10", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{NorthFull, WestFull}}}}},
		{Coord: Coord{1, 1}, Tile: Tile{ID: "T11", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{SouthFull, WestFull}}}}},
		{Coord: Coord{0, 1}, Tile: Tile{ID: "T01", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{EastFull, SouthFull}}}}},
	}
	board.RebuildTileMap()

	board.Meeples = []*Meeple{
		{PlayerID: "p1", Coord: Coord{0, 0}, Type: "default", Active: true},
	}
	board.Players["p1"].Meeples = 6 // 1 placed

	_ = board.ScoreCompletedFeatures()

	assert.Equal(t, 4, board.Players["p1"].InGameScore, "expected 4 points for 4-tile road loop")
	assert.False(t, board.Meeples[0].Active, "meeple should be returned")
	assert.Equal(t, 7, board.Players["p1"].Meeples, "meeple should be returned to pool")
}

func TestScoreCompletedFeatures_CompleteMonastery(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	center := Coord{0, 0}
	board.Tiles = append(board.Tiles, PlacedTile{
		Coord: center,
		Tile: Tile{
			ID: "MONASTERY_TILE",
			Zones: []FeatureZone{
				{Type: FeatureMonastery, Center: true},
			},
		},
	})
	board.RebuildTileMap()

	// Place surrounding 8 tiles
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if dx == 0 && dy == 0 {
				continue
			}
			c := Coord{center.X + dx, center.Y + dy}
			board.Tiles = append(board.Tiles, PlacedTile{
				Coord: c,
				Tile:  Tile{ID: fmt.Sprintf("FILLER_%d_%d", dx, dy)}, // doesn't matter what's on them
			})
		}
	}
	board.RebuildTileMap()

	board.Meeples = []*Meeple{
		{
			PlayerID:  "p1",
			Coord:     center,
			ZoneIndex: 0,
			Type:      "default",
			Active:    true,
		},
	}
	board.Players["p1"].Meeples = 6

	_ = board.ScoreCompletedFeatures()

	assert.Equal(t, 9, board.Players["p1"].InGameScore)
	assert.False(t, board.Meeples[0].Active)
	assert.Equal(t, 7, board.Players["p1"].Meeples)
}

func TestScoreIncompleteFeatures_Monastery(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Manually place monastery tile at (0,0)
	coord := Coord{0, 0}
	tile := Tile{
		ID: "MONASTERY_TILE",
		Zones: []FeatureZone{
			{Type: FeatureMonastery},
		},
	}
	board.Tiles = []PlacedTile{
		{Coord: coord, Tile: tile},
	}
	board.RebuildTileMap()

	// Add 5 surrounding tiles (less than the 8 needed)
	surrounds := []Coord{
		{0, 1},  // N
		{1, 0},  // E
		{0, -1}, // S
		{-1, 0}, // W
		{1, 1},  // NE
	}
	for _, c := range surrounds {
		board.Tiles = append(board.Tiles, PlacedTile{Coord: c, Tile: Tile{ID: fmt.Sprintf("FILLER_%d_%d", c.X, c.Y)}})
	}
	board.RebuildTileMap()

	// Place a meeple on the monastery
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     coord,
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6 // one placed

	_ = board.ScoreIncompleteFeatures()

	assert.Equal(t, 6, board.Players["p1"].TotalScore, "should get 1pt per surrounding + self")
	assert.True(t, board.Meeples[0].Active)         // Meeples stay active and visible at game end
	assert.Equal(t, 6, board.Players["p1"].Meeples) // Meeples stay on board at game end
}

func TestScoreIncompleteFeatures_City(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Create a 2-tile city that is incomplete (missing closing tile)
	tile1 := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}
	tile2 := Tile{
		ID: "C2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
		{Coord: Coord{1, 0}, Tile: tile2},
	}
	board.RebuildTileMap()

	// Add meeple to the first tile
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	_ = board.ScoreIncompleteFeatures()

	assert.Equal(t, 2, board.Players["p1"].TotalScore, "incomplete city should score 1pt per tile")
	assert.True(t, board.Meeples[0].Active)         // Meeples stay active and visible at game end
	assert.Equal(t, 6, board.Players["p1"].Meeples) // Meeples stay on board at game end
}

func TestScoreIncompleteFeatures_Road(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Create a 3-tile open road
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: Tile{
			ID:    "R1",
			Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{EastFull}}},
		}},
		{Coord: Coord{1, 0}, Tile: Tile{
			ID:    "R2",
			Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{EastFull, WestFull}}},
		}},
		{Coord: Coord{2, 0}, Tile: Tile{
			ID:    "R3",
			Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{WestFull}}},
		}},
	}
	board.RebuildTileMap()

	// Add meeple to middle tile
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{1, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	_ = board.ScoreIncompleteFeatures()

	assert.Equal(t, 3, board.Players["p1"].TotalScore, "incomplete road should score 1pt per tile")
	assert.True(t, board.Meeples[0].Active)         // Meeples stay active and visible at game end
	assert.Equal(t, 6, board.Players["p1"].Meeples) // Meeples stay on board at game end
}

func TestScoreIncompleteFeatures_ContestedCity(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Incomplete city across 2 tiles
	tile1 := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}
	tile2 := Tile{
		ID: "C2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
		{Coord: Coord{1, 0}, Tile: tile2},
	}
	board.RebuildTileMap()

	// One meeple each from p1 and p2
	board.Meeples = []*Meeple{
		{PlayerID: "p1", Coord: Coord{0, 0}, Type: "default", Active: true},
		{PlayerID: "p2", Coord: Coord{1, 0}, Type: "default", Active: true},
	}
	board.Players["p1"].Meeples = 6
	board.Players["p2"].Meeples = 6

	_ = board.ScoreIncompleteFeatures()

	// Both should get 2 points (1 per tile)
	assert.Equal(t, 2, board.Players["p1"].TotalScore)
	assert.Equal(t, 2, board.Players["p2"].TotalScore)
	assert.True(t, board.Meeples[0].Active)         // Meeples stay active and visible at game end
	assert.True(t, board.Meeples[1].Active)         // Meeples stay active and visible at game end
	assert.Equal(t, 6, board.Players["p1"].Meeples) // Meeples stay on board at game end
	assert.Equal(t, 6, board.Players["p2"].Meeples) // Meeples stay on board at game end
}

func TestScoreIncompleteFeatures_CityWithShields(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Create a 2-tile incomplete city with 1 shield
	// The city is incomplete because it's missing a closing tile
	tile1 := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}, Bonus: &ZoneBonus{Type: BonusShield, X: 50.0, Y: 50.0}, X: 50.0, Y: 50.0},
		},
	}
	tile2 := Tile{
		ID: "C2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}, X: 50.0, Y: 50.0},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
		{Coord: Coord{1, 0}, Tile: tile2},
	}
	board.RebuildTileMap()

	// Add meeple to the first tile (the one with the shield)
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	_ = board.ScoreIncompleteFeatures()

	// Should score 3 points: 2 tiles (1pt each) + 1 shield (1pt)
	// NOT 4 points (which would be 2 tiles + 2*shieldCount)
	assert.Equal(t, 3, board.Players["p1"].TotalScore, "incomplete city with 1 shield should score 2 tiles + 1 shield = 3 points")
	assert.True(t, board.Meeples[0].Active)         // Meeples stay active and visible at game end
	assert.Equal(t, 6, board.Players["p1"].Meeples) // Meeples stay on board at game end
}

func TestEndGameTriggersScoring(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Two-tile incomplete road
	tile1 := Tile{
		ID: "R1",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{EastFull}},
		},
	}
	tile2 := Tile{
		ID: "R2",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull}},
		},
	}
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
		{Coord: Coord{1, 0}, Tile: tile2},
	}
	board.RebuildTileMap()

	board.Meeples = []*Meeple{
		{PlayerID: "p1", Coord: Coord{0, 0}, Type: "default", Active: true},
	}
	board.Players["p1"].Meeples = 6
	board.State = GameStatePlaying

	_ = board.EndGame()

	assert.Equal(t, GameStateFinished, board.State)
	assert.Equal(t, 2, board.Players["p1"].TotalScore)
	assert.True(t, board.Meeples[0].Active)         // Meeples stay active and visible at game end
	assert.Equal(t, 6, board.Players["p1"].Meeples) // Meeples stay on board at game end
}

func TestGameEndsWhenAllTileRacksAreDepleted(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	player1 := &Player{ID: "p1", Name: "Alice", Meeples: 7, TileRack: []Tile{}}
	player2 := &Player{ID: "p2", Name: "Bob", Meeples: 7, TileRack: []Tile{}}

	board.Players["p1"] = player1
	board.Players["p2"] = player2
	board.Order = []string{"p1", "p2"}
	board.State = GameStatePlaying
	board.Turn = Turn{PlayerID: "p1", Phase: PhaseEnd}
	board.Index = 0

	// Initially, both players have empty tile racks
	// Game should end when we advance the turn
	_ = board.AdvanceTurn()

	assert.Equal(t, GameStateFinished, board.State)

	// Test the opposite: game should NOT end if any player still has tiles
	board2 := NewGameBoard("test-creator")
	player1_v2 := &Player{ID: "p1", Name: "Alice", Meeples: 7, TileRack: []Tile{{ID: "test-tile"}}}
	player2_v2 := &Player{ID: "p2", Name: "Bob", Meeples: 7, TileRack: []Tile{}}

	board2.Players["p1"] = player1_v2
	board2.Players["p2"] = player2_v2
	board2.Order = []string{"p1", "p2"}
	board2.State = GameStatePlaying
	board2.Turn = Turn{PlayerID: "p1", Phase: PhaseEnd}
	board2.Index = 0

	// Player 1 still has a tile, so game should continue
	_ = board2.AdvanceTurn()

	assert.Equal(t, GameStatePlaying, board2.State)
	assert.Equal(t, "p2", board2.Turn.PlayerID)
	assert.Equal(t, PhaseDraw, board2.Turn.Phase)
}

func TestFinalTilePlacementAndScoring(t *testing.T) {
	t.Parallel()
	// Create test tiles
	catalog := map[string]Tile{
		"R1": {
			ID: "R1",
			Zones: []FeatureZone{
				{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
			},
		},
		"R2": {
			ID: "R2",
			Zones: []FeatureZone{
				{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
			},
		},
	}

	board := newBoardWithTestCatalog(t, catalog)
	require.NoError(t, board.StartGame())

	// Prepare a complete 2-tile road
	tile1 := Tile{ID: "R1", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}}}}
	tile2 := Tile{ID: "R2", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}}}}

	// Set up both players with one tile each in their racks
	board.Players["p1"].TileRack = []Tile{tile1}
	board.Players["p2"].TileRack = []Tile{tile2}
	board.DrawPile = []string{} // Empty draw pile

	// Place first tile manually
	board.Turn.PlayerID = "p1"
	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{0, 0}, tile1))
	board.Turn.Phase = PhaseMeeple
	require.NoError(t, board.PlaceMeeple(Coord{0, 0}, 0, "p1"))
	board.Turn.Phase = PhaseScore
	_ = board.ScoreCompletedFeatures()
	_ = board.AdvanceTurn() // to PhaseEnd
	_ = board.AdvanceTurn() // p2's turn

	// p2 places final tile (no drawing needed, it's already in rack)
	board.Turn.PlayerID = "p2"
	board.Turn.Phase = PhasePlace
	require.NoError(t, board.PlaceTile(Coord{1, 0}, tile2))
	board.Turn.Phase = PhaseScore
	_ = board.ScoreCompletedFeatures()
	_ = board.AdvanceTurn() // PhaseEnd
	_ = board.AdvanceTurn() // trigger game end check (all racks now empty)

	// Verify game is finished
	assert.Equal(t, GameStateFinished, board.State)
	assert.Equal(t, 2, board.Players["p1"].TotalScore)
	assert.Equal(t, 6, board.Players["p1"].Meeples) // Meeples stay on board at game end
}

func TestCanPlaceMeepleAt_PreventsSamePlayerMultipleMeeples(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	_ = board.AddPlayer("p1", "Alice")
	_ = board.StartGame()

	board.Turn.Phase = PhaseMeeple
	board.Turn.PlayerID = "p1"

	// Create two tiles with connected city zones
	board.Tiles = []PlacedTile{
		{
			Coord: Coord{0, 0},
			Tile: Tile{
				ID: "C1",
				Zones: []FeatureZone{
					{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
				},
			},
		},
		{
			Coord: Coord{1, 0},
			Tile: Tile{
				ID: "C2",
				Zones: []FeatureZone{
					{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
				},
			},
		},
	}

	// Place a meeple from the SAME player (p1) on the first city
	board.Meeples = []*Meeple{{
		PlayerID:  "p1", // Same player
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}

	board.RebuildTileMap()
	lastPlaced := Coord{1, 0}
	board.LastPlacedTile = &lastPlaced

	// Should fail - even the same player cannot place multiple meeples on connected features
	err := board.CanPlaceMeepleAt("p1", Coord{1, 0}, 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "feature already has a meeple")
}

func TestCanPlaceMeepleAt_PreventsMultipleMeeplesOnConnectedField(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	_ = board.AddPlayer("p1", "Alice")
	_ = board.StartGame()

	board.Turn.Phase = PhaseMeeple
	board.Turn.PlayerID = "p1"

	// This test simulates the exact scenario from the bug report screenshot:
	// Three tiles in a row, each with a field zone that connects to form
	// one continuous field feature. Player places a meeple on tile 1's field,
	// then tries to place another meeple on tile 3's field (same connected feature).
	board.Tiles = []PlacedTile{
		{
			Coord: Coord{0, 0},
			Tile: Tile{
				ID: "tile-1-with-field",
				Zones: []FeatureZone{
					// A road going through the middle
					{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
					// Field on the north side, connecting east
					{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastMid}},
					// Field on the south side
					{Type: FeatureField, Edges: []EdgeSegment{SouthFull}},
				},
			},
		},
		{
			Coord: Coord{1, 0},
			Tile: Tile{
				ID: "tile-2-middle",
				Zones: []FeatureZone{
					// Road continuing through
					{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
					// Field on north connecting both sides - THIS IS THE KEY
					{Type: FeatureField, Edges: []EdgeSegment{NorthFull, WestMid, EastMid}},
					// Field on south
					{Type: FeatureField, Edges: []EdgeSegment{SouthFull}},
				},
			},
		},
		{
			Coord: Coord{2, 0},
			Tile: Tile{
				ID: "tile-3-with-field",
				Zones: []FeatureZone{
					// Road ending
					{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
					// Field on north side, connecting west
					{Type: FeatureField, Edges: []EdgeSegment{NorthFull, WestMid}},
					// Field on south
					{Type: FeatureField, Edges: []EdgeSegment{SouthFull}},
				},
			},
		},
	}

	// Place a meeple on the first tile's north field (zone 1)
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 1,
		Type:      "default",
		Active:    true,
	}}

	board.RebuildTileMap()

	// Now player tries to place on the third tile's north field (zone 1)
	// This should fail because tile-1 zone 1, tile-2 zone 1, and tile-3 zone 1
	// are all connected via matching field edges
	lastPlaced := Coord{2, 0}
	board.LastPlacedTile = &lastPlaced

	err := board.CanPlaceMeepleAt("p1", Coord{2, 0}, 1)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "feature already has a meeple")
}

func TestIsCreator(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")

	require.NoError(t, board.AddPlayer("creator", "Alice"))
	require.NoError(t, board.AddPlayer("player", "Bob"))

	assert.True(t, board.IsCreator("test-creator"))
	assert.False(t, board.IsCreator("creator"))
	assert.False(t, board.IsCreator("player"))
	assert.False(t, board.IsCreator("nonexistent"))
}

func TestCanPlaceMeepleAt_FailsIfFeatureAlreadyClaimed(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	_ = board.AddPlayer("p1", "Alice")
	_ = board.AddPlayer("p2", "Bob")
	_ = board.StartGame()

	board.Turn.Phase = PhaseMeeple
	board.Turn.PlayerID = "p1"

	// Create two tiles with connected city zones
	board.Tiles = []PlacedTile{
		{
			Coord: Coord{0, 0},
			Tile: Tile{
				ID: "C1",
				Zones: []FeatureZone{
					{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
				},
			},
		},
		{
			Coord: Coord{1, 0},
			Tile: Tile{
				ID: "C2",
				Zones: []FeatureZone{
					{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
				},
			},
		},
	}

	// Place a meeple on the first city
	board.Meeples = []*Meeple{{
		PlayerID:  "p2",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}

	board.RebuildTileMap()
	lastPlaced := Coord{1, 0}
	board.LastPlacedTile = &lastPlaced

	// Should fail - connected city already has meeple
	err := board.CanPlaceMeepleAt("p1", Coord{1, 0}, 0)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "feature already has a meeple")
}

func TestNewGameBoard(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	if board == nil {
		t.Error("NewGameBoard returned nil")
		return
	}
	if board.State != GameStateWaiting {
		t.Errorf("Expected state to be %v, got %v", GameStateWaiting, board.State)
	}
	if board.CreatorID != "test-creator" {
		t.Errorf("Expected creator ID to be 'test-creator', got %v", board.CreatorID)
	}
}

func TestAddPlayer(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	err := board.AddPlayer("p1", "Player 1")
	if err != nil {
		t.Errorf("AddPlayer failed: %v", err)
	}

	player, exists := board.Players["p1"]
	if !exists {
		t.Error("Player was not added to the board")
	}
	if player.Name != "Player 1" {
		t.Errorf("Expected player name to be 'Player 1', got %v", player.Name)
	}
}

func TestAddPlayerDuplicate(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	err := board.AddPlayer("p1", "Player 1")
	require.NoError(t, err)

	err = board.AddPlayer("p1", "Player 2")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "player already exists")
}

func TestStartGame(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	board.AddPlayer("p1", "Player 1")
	board.AddPlayer("p2", "Player 2")

	err := board.StartGame()
	if err != nil {
		t.Errorf("StartGame failed: %v", err)
	}
	if board.State != GameStatePlaying {
		t.Errorf("Expected state to be %v, got %v", GameStatePlaying, board.State)
	}
}

func TestStartGameInsufficientPlayers(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	board.AddPlayer("p1", "Player 1")

	err := board.StartGame()
	if err == nil {
		t.Error("Expected error when starting game with insufficient players")
	}
}

func TestStartGameAlreadyStarted(t *testing.T) {
	t.Parallel()
	board := NewGameBoard("test-creator")
	board.AddPlayer("p1", "Player 1")
	board.AddPlayer("p2", "Player 2")
	board.StartGame()

	err := board.StartGame()
	if err == nil {
		t.Error("Expected error when starting game that's already started")
	}
}

func TestEndGameScoringEventsReturned(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Create a 2-tile incomplete road
	tile1 := Tile{
		ID: "R1",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
		},
	}
	tile2 := Tile{
		ID: "R2",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestFull, EastFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
		{Coord: Coord{1, 0}, Tile: tile2},
	}
	board.RebuildTileMap()

	// Add meeple to the road
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6
	board.State = GameStatePlaying

	// Test ScoreIncompleteFeatures returns events
	events := board.ScoreIncompleteFeatures()
	assert.Len(t, events, 1, "should return one scoring event")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, "Alice", events[0].GetPlayerName())
	assert.Equal(t, "incomplete_road", events[0].GetFeatureType())
	assert.Equal(t, 2, events[0].GetPoints())

	// Reset for EndGame test
	board.State = GameStatePlaying
	board.Players["p1"].InGameScore = 0
	board.Meeples[0].Active = true
	board.Players["p1"].Meeples = 6
	board.ScoredFeatures = make(map[string]bool) // Reset scored features

	// Test EndGame returns events
	endGameEvents := board.EndGame()
	assert.Len(t, endGameEvents, 1, "EndGame should return scoring events")
	assert.Equal(t, "p1", endGameEvents[0].GetPlayerID())
	assert.Equal(t, "Alice", endGameEvents[0].GetPlayerName())
	assert.Equal(t, "incomplete_road", endGameEvents[0].GetFeatureType())
	assert.Equal(t, 2, endGameEvents[0].GetPoints())
	assert.Equal(t, GameStateFinished, board.State)
}

func TestScoreIncompleteFeatures_Field(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Strategy: Create a complete city where the field touches via an edge that is
	// on a tile that ALSO has a city zone connecting to another city.
	// Use a tile with multiple zones - one city zone that connects to cities (seals completion)
	// and a field zone on an adjacent tile that matches the city edge for touching.

	// Complete city: 3 tiles where the middle tile has a city zone edge that
	// connects to other cities AND can be matched by a field

	// City tile 1: connects east to city tile 2, all edges sealed by cities
	cityTile1 := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, NorthFull, SouthFull}},
		},
	}

	// City tile 2: has WestFull (connects to C1), EastFull (connects to C3),
	// NorthFull (sealed), SouthFull (can be matched by field)
	cityTile2 := Tile{
		ID: "C2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull, EastFull, NorthFull, SouthFull}},
		},
	}

	// City tile 3: connects west to city tile 2
	cityTile3 := Tile{
		ID: "C3",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull, NorthFull, SouthFull}},
		},
	}

	// Close north edges of all city tiles
	cityCloserN1 := Tile{
		ID: "CCN1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	cityCloserN2 := Tile{
		ID: "CCN2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	cityCloserN3 := Tile{
		ID: "CCN3",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}

	// Close south edges of C1 and C3
	cityCloserS1 := Tile{
		ID: "CCS1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}
	cityCloserS3 := Tile{
		ID: "CCS3",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}

	// Field tile at (1,0): Has BOTH a city zone (to seal cityTile2's SouthFull)
	// AND a field zone (for the field to touch and match cityTile2's SouthFull)
	// This tile seals the city AND allows the field to touch
	fieldTile := Tile{
		ID: "F1",
		Zones: []FeatureZone{
			// City zone: seals cityTile2's SouthFull edge (for city completion)
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
			// Field zone: matches cityTile2's SouthFull edge (for field touching)
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull}},
		},
	}

	// Layout:
	//    [CCN1][CCN2][CCN3]   <- North closers
	//    [C1 ][C2 ][C3 ]       <- City row (all edges sealed by cities)
	//    [CCS1]    [CCS3]     <- South closers (C2's south is open for field)
	//    [F1  ]                <- Field (touches C2 via NorthFull matching C2's SouthFull)
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 2}, Tile: cityCloserN1}, // North closer for C1
		{Coord: Coord{1, 2}, Tile: cityCloserN2}, // North closer for C2
		{Coord: Coord{2, 2}, Tile: cityCloserN3}, // North closer for C3
		{Coord: Coord{0, 1}, Tile: cityTile1},    // City 1
		{Coord: Coord{1, 1}, Tile: cityTile2},    // City 2 (touched by field below)
		{Coord: Coord{2, 1}, Tile: cityTile3},    // City 3
		{Coord: Coord{0, 0}, Tile: cityCloserS1}, // South closer for C1
		{Coord: Coord{2, 0}, Tile: cityCloserS3}, // South closer for C3
		{Coord: Coord{1, 0}, Tile: fieldTile},    // Field touches C2
	}
	board.RebuildTileMap()

	// Add a meeple (farmer) to the field zone (zone index 1, the field zone)
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{1, 0},
		ZoneIndex: 1, // Zone 1 is the field zone
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6
	board.State = GameStatePlaying

	// Verify the city is complete
	featureMap := board.RebuildFeatureMap()
	var cityGroup *FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureCity {
			cityGroup = group
			break
		}
	}
	require.NotNil(t, cityGroup, "Should find city group")
	assert.True(t, board.IsCityComplete(cityGroup), "City should be complete")

	// Score incomplete features (which includes fields at end game)
	events := board.ScoreIncompleteFeatures()

	// Should score 3 points (3 points per completed city × 1 completed city)
	assert.Len(t, events, 1, "should return one scoring event")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, "Alice", events[0].GetPlayerName())
	assert.Equal(t, "field", events[0].GetFeatureType())
	assert.Equal(t, 3, events[0].GetPoints())
	assert.Equal(t, 3, board.Players["p1"].TotalScore)
}

func TestScoreIncompleteFeatures_FieldNoCompletedCities(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Create an incomplete city (missing closing edge)
	cityTile := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}}, // Incomplete city
		},
	}

	// Create field tile adjacent to the incomplete city
	fieldTile := Tile{
		ID: "F1",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{WestFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: fieldTile},
		{Coord: Coord{1, 0}, Tile: cityTile},
	}
	board.RebuildTileMap()

	// Add a meeple (farmer) to the field
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	// Score incomplete features
	events := board.ScoreIncompleteFeatures()

	// Should score 0 points (no completed cities to score from)
	// No scoring event should be created for 0 points
	assert.Len(t, events, 0, "should not return any scoring events for 0 points")
	assert.Equal(t, 0, board.Players["p1"].InGameScore)

	// Verify that the meeple stays on the board at game end
	assert.Equal(t, 6, board.Players["p1"].Meeples, "meeple should stay on board at game end even when scoring 0 points")
	assert.True(t, board.Meeples[0].Active, "meeple should stay active and visible at game end")
}

func TestScoreIncompleteFeatures_FieldMultipleCities(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Strategy: Two complete cities, field network touches both
	// Use multi-zone tiles where field tiles have both city zones (to seal cities)
	// and field zones (for field touching)

	// City 1: 2-tile complete city
	city1Tile1 := Tile{
		ID: "C1T1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, NorthFull, SouthFull}},
		},
	}
	city1Tile2 := Tile{
		ID: "C1T2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull, NorthFull, SouthFull}},
		},
	}
	// Close city 1 north edges
	city1CloserN1 := Tile{
		ID: "C1CN1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	city1CloserN2 := Tile{
		ID: "C1CN2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	// Close city 1 south edge for city1Tile2 (the one without field touching)
	city1CloserS2 := Tile{
		ID: "C1CS2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}

	// City 2: 2-tile complete city
	city2Tile1 := Tile{
		ID: "C2T1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, NorthFull, SouthFull}},
		},
	}
	city2Tile2 := Tile{
		ID: "C2T2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull, NorthFull, SouthFull}},
		},
	}
	// Close city 2 south edges
	city2CloserS1 := Tile{
		ID: "C2CS1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}
	city2CloserS2 := Tile{
		ID: "C2CS2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}
	// Close city 2 north edge for city2Tile2 (the one without field touching)
	city2CloserN2 := Tile{
		ID: "C2CN2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}

	// Field tiles: Multi-zone tiles that seal cities AND provide field zones for touching
	// Field 1: Has city zone (seals city1's south) and field zone (matches city1's south for touching)
	fieldTile1 := Tile{
		ID: "F1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},             // Seals city1
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, SouthFull}}, // Field zone for touching
		},
	}
	// Field 2: Connects field network
	fieldTile2 := Tile{
		ID: "F2",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, SouthFull}},
		},
	}
	// Field 3: Has city zone (seals city2's north) and field zone (matches city2's north for touching)
	fieldTile3 := Tile{
		ID: "F3",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},             // Seals city2
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, SouthFull}}, // Field zone for touching
		},
	}

	// Layout:
	//    [C1CN1][C1CN2]      <- City 1 north closers
	//    [C1T1 ][C1T2 ]      <- City 1 (complete, has SouthFull edges)
	// [F1 ][C1CS2]           <- Field 1 (seals C1T1's south), closer seals C1T2's south
	//    [F2  ]              <- Field 2 (connects F1 to F3)
	// [F3  ][C2CN2]          <- Field 3 (seals C2T1's north), closer seals C2T2's north
	//    [C2T1 ][C2T2 ]      <- City 2 (complete, has NorthFull edges)
	//    [C2CS1][C2CS2]      <- City 2 south closers
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 3}, Tile: city1CloserN1},
		{Coord: Coord{1, 3}, Tile: city1CloserN2},
		{Coord: Coord{0, 2}, Tile: city1Tile1},
		{Coord: Coord{1, 2}, Tile: city1Tile2},
		{Coord: Coord{0, 1}, Tile: fieldTile1},     // Field 1 touches City 1 (field zone index 1)
		{Coord: Coord{1, 1}, Tile: city1CloserS2},  // Seals city1Tile2's south
		{Coord: Coord{0, 0}, Tile: fieldTile2},     // Field 2
		{Coord: Coord{0, -1}, Tile: fieldTile3},    // Field 3 touches City 2 (field zone index 1)
		{Coord: Coord{1, -1}, Tile: city2CloserN2}, // Seals city2Tile2's north
		{Coord: Coord{0, -2}, Tile: city2Tile1},
		{Coord: Coord{1, -2}, Tile: city2Tile2},
		{Coord: Coord{0, -3}, Tile: city2CloserS1},
		{Coord: Coord{1, -3}, Tile: city2CloserS2},
	}
	board.RebuildTileMap()

	// Add a meeple (farmer) to the field zone of fieldTile1 (zone index 1)
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 1},
		ZoneIndex: 1, // Field zone (index 1)
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	// Verify both cities are complete
	featureMap := board.RebuildFeatureMap()
	var cityGroups []*FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureCity {
			cityGroups = append(cityGroups, group)
		}
	}
	require.Len(t, cityGroups, 2, "Should find 2 city groups")
	assert.True(t, board.IsCityComplete(cityGroups[0]), "City 1 should be complete")
	assert.True(t, board.IsCityComplete(cityGroups[1]), "City 2 should be complete")

	// Score incomplete features
	events := board.ScoreIncompleteFeatures()

	// Should score 6 points (3 points per completed city × 2 completed cities)
	assert.Len(t, events, 1, "should return one scoring event")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, "Alice", events[0].GetPlayerName())
	assert.Equal(t, "field", events[0].GetFeatureType())
	assert.Equal(t, 6, events[0].GetPoints())
	assert.Equal(t, 6, board.Players["p1"].TotalScore)
}

func TestScoreIncompleteFeatures_FieldMultipleMeeplesSamePlayer(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// This test verifies that if a player has multiple meeples in the same field,
	// they only score the field once (not once per meeple).
	// In normal gameplay, placement rules prevent this, but we test it defensively.

	// Create a simple complete city - 2 tiles connecting east-west, fully closed
	cityTile1 := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, NorthFull, SouthFull}},
		},
	}
	cityTile2 := Tile{
		ID: "C2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull, NorthFull, SouthFull}},
		},
	}

	// Close north and south edges
	cityCloserN1 := Tile{
		ID: "CCN1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	cityCloserN2 := Tile{
		ID: "CCN2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	cityCloserS1 := Tile{
		ID: "CCS1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}

	// Field tile that touches the city
	// This tile has BOTH a city zone (to seal cityTile2's south edge) AND a field zone (for scoring)
	// Positioned at (1, 0) to seal the south edge of cityTile2 and provide a field that touches the city
	fieldTile := Tile{
		ID: "F1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},  // Seals cityTile2's south
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull}}, // Field touches city via matching edges
		},
	}

	// Layout:
	//    [CCN1][CCN2]   <- North closers
	//    [C1 ][C2  ]    <- City row
	//    [CCS1][F1  ]   <- South: C1 sealed by closer, C2 sealed by fieldTile's city zone
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 2}, Tile: cityCloserN1},
		{Coord: Coord{1, 2}, Tile: cityCloserN2},
		{Coord: Coord{0, 1}, Tile: cityTile1},
		{Coord: Coord{1, 1}, Tile: cityTile2},
		{Coord: Coord{0, 0}, Tile: cityCloserS1}, // Seals cityTile1's south
		{Coord: Coord{1, 0}, Tile: fieldTile},    // Seals cityTile2's south AND provides field
	}
	board.RebuildTileMap()

	// Find the field group to verify it's all one connected feature
	featureMap := board.RebuildFeatureMap()
	var fieldGroup *FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureField {
			fieldGroup = group
			break
		}
	}
	require.NotNil(t, fieldGroup, "Should find field group")

	// Verify the city is complete
	var cityGroup *FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureCity {
			cityGroup = group
			break
		}
	}
	require.NotNil(t, cityGroup, "Should find city group")
	assert.True(t, board.IsCityComplete(cityGroup), "City should be complete")

	// Manually add TWO meeples from the same player to the same field
	// (Bypassing placement validation for testing purposes)
	// Both are placed on the field tile at (1, 0), zone index 1 (the field zone)
	board.Meeples = []*Meeple{
		{
			PlayerID:  "p1",
			Coord:     Coord{1, 0},
			ZoneIndex: 1, // Field zone (index 1)
			Type:      "default",
			Active:    true,
		},
		{
			PlayerID:  "p1",
			Coord:     Coord{1, 0},
			ZoneIndex: 1, // Same field zone (simulating both in same field)
			Type:      "default",
			Active:    true,
		},
	}
	board.Players["p1"].Meeples = 5 // 2 meeples on board = 5 remaining

	// Score incomplete features
	events := board.ScoreIncompleteFeatures()

	// Should score 3 points only once (3 points per completed city × 1 completed city)
	// NOT 6 points (which would be scoring twice)
	assert.Len(t, events, 1, "should return exactly one scoring event for one field")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, "Alice", events[0].GetPlayerName())
	assert.Equal(t, "field", events[0].GetFeatureType())
	assert.Equal(t, 3, events[0].GetPoints(), "should score 3 points once, not 6 points")
	assert.Equal(t, 3, board.Players["p1"].TotalScore, "player should score 3 points total, not 6")
}

func TestScoreIncompleteFeatures_FieldEdgeConnectionRequired(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// This test verifies that fields only score when their edges actually connect
	// to city edges, not just when there's a city on an adjacent tile.
	// This tests the fix for the bug where fields were incorrectly counting
	// cities just because they were on neighboring tiles.

	// Create a simple complete city - 2 tiles connecting east-west, fully closed
	cityTile1 := Tile{
		ID: "C1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}
	cityTile2 := Tile{
		ID: "C2",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}

	// Create a field tile far away from the city, so no edges can connect
	// Even though there's a completed city on the board, the field shouldn't score it
	fieldTile := Tile{
		ID: "F1",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, SouthFull}}, // Field with only north-south edges
		},
	}

	// Layout: City at (0,0) and (1,0), Field far away at (0, 10)
	// They are completely separate, so no edges can connect
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: cityTile1},  // City part 1
		{Coord: Coord{1, 0}, Tile: cityTile2},  // City part 2
		{Coord: Coord{0, 10}, Tile: fieldTile}, // Field far away - no connection possible
	}
	board.RebuildTileMap()

	// Add a meeple (farmer) to the field
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 10},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	// Verify the city is complete
	featureMap := board.RebuildFeatureMap()
	var cityGroup *FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureCity {
			cityGroup = group
			break
		}
	}
	require.NotNil(t, cityGroup, "Should find city group")
	assert.True(t, board.IsCityComplete(cityGroup), "City should be complete")

	// Score incomplete features
	events := board.ScoreIncompleteFeatures()

	// Should score 0 points because field edges don't connect to city edges
	// Field is far away and has no matching edge connections
	// Note: Scoring events are only created when points > 0, so no event should be created for 0 points
	assert.Len(t, events, 0, "should not return any scoring events when field scores 0 points")
	assert.Equal(t, 0, board.Players["p1"].InGameScore, "field should score 0 points when edges don't connect")
}

func TestScoreIncompleteFeatures_FieldSameTileAdjacency(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// This test verifies same-tile adjacency: a field zone and city zone on the same tile
	// are adjacent if their edge segments are physically next to each other
	// Example: tile-11 has NorthFull field and EastFull/SouthFull/WestFull city
	// The field's NorthFull is adjacent to the city's WestFull and EastFull

	// Create tile-11 style: field on north, city on other three sides
	tile11 := Tile{
		ID: "tile-11",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull}},
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, SouthFull, WestFull}},
		},
	}

	// Complete the city with surrounding tiles
	cityCloserEast := Tile{
		ID: "CE",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}
	cityCloserSouth := Tile{
		ID: "CS",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}
	cityCloserWest := Tile{
		ID: "CW",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile11},
		{Coord: Coord{1, 0}, Tile: cityCloserEast},
		{Coord: Coord{0, -1}, Tile: cityCloserSouth},
		{Coord: Coord{-1, 0}, Tile: cityCloserWest},
	}
	board.RebuildTileMap()

	// Add farmer to the field
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	// Verify city is complete
	featureMap := board.RebuildFeatureMap()
	var cityGroup *FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureCity {
			cityGroup = group
			break
		}
	}
	require.NotNil(t, cityGroup, "Should find city group")
	assert.True(t, board.IsCityComplete(cityGroup), "City should be complete")

	// Score
	events := board.ScoreIncompleteFeatures()

	// Should score 3 points (field touches city via same-tile adjacency)
	assert.Len(t, events, 1, "should return one scoring event")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, 3, events[0].GetPoints())
	assert.Equal(t, 3, board.Players["p1"].TotalScore)
}

func TestScoreIncompleteFeatures_FieldCenterZone(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// This test verifies that center field zones (like tile-14) touch ALL other zones on the same tile
	// tile-14 has: center field + two separate cities (NorthFull/WestFull and EastFull/SouthFull)

	// Create tile-14
	tile14 := Tile{
		ID: "tile-14",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{}, Center: true}, // Center field
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, WestFull}},
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, SouthFull}},
		},
	}

	// Complete both cities
	cityCloserNorth := Tile{
		ID: "CN",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	cityCloserWest := Tile{
		ID: "CW",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}
	cityCloserEast := Tile{
		ID: "CE",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}
	cityCloserSouth := Tile{
		ID: "CS",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile14},
		{Coord: Coord{0, 1}, Tile: cityCloserNorth},
		{Coord: Coord{-1, 0}, Tile: cityCloserWest},
		{Coord: Coord{1, 0}, Tile: cityCloserEast},
		{Coord: Coord{0, -1}, Tile: cityCloserSouth},
	}
	board.RebuildTileMap()

	// Add farmer to center field (zone 0)
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	// Verify both cities are complete
	featureMap := board.RebuildFeatureMap()
	completedCities := 0
	for _, group := range featureMap {
		if group.Type == FeatureCity && board.IsCityComplete(group) {
			completedCities++
		}
	}
	assert.Equal(t, 2, completedCities, "Should have 2 completed cities")

	// Score
	events := board.ScoreIncompleteFeatures()

	// Should score 6 points (3 points × 2 completed cities, center field touches both)
	assert.Len(t, events, 1, "should return one scoring event")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, 6, events[0].GetPoints())
	assert.Equal(t, 6, board.Players["p1"].TotalScore)
}

// TestScoreIncompleteFeatures_FieldTile15NorthCity reproduces the bug where tile-15's South field
// touches the North city (complete) but doesn't score for it. Minimal layout: tile-15 shape + north closer.
func TestScoreIncompleteFeatures_FieldTile15NorthCity(t *testing.T) {
	t.Parallel()

	// Tile-15 shape: North, East, West cities + South field (zone 3)
	tile15 := Tile{
		ID: "t15",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, Center: false, X: 60.0, Y: 88.0},
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}, Center: false, X: 93.0, Y: 50.0},
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}, Center: false, X: 9.0, Y: 59.0},
			{Type: FeatureField, Edges: []EdgeSegment{SouthFull}, Center: false, X: 50.0, Y: 45.0},
		},
		Bonus: BonusNone,
		Count: 1,
	}
	// North closer: city on South edge only, closes North city when placed at (0,1)
	northCloser := Tile{
		ID: "north-closer",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}, Center: false, X: 50.0, Y: 15.0},
		},
		Bonus: BonusNone,
		Count: 1,
	}
	catalog := map[string]Tile{"t15": tile15, "north-closer": northCloser}

	board := newBoardWithTestCatalog(t, catalog)

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile15},
		{Coord: Coord{0, 1}, Tile: northCloser},
	}
	board.RebuildTileMap()

	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 3,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	featureMap := board.RebuildFeatureMap()
	var northComplete bool
	for _, g := range featureMap {
		if g.Type == FeatureCity && board.IsCityComplete(g) {
			for _, z := range g.Zones {
				if z.Coord == (Coord{0, 0}) && z.ZoneIndex == 0 {
					northComplete = true
					break
				}
			}
		}
	}
	assert.True(t, northComplete, "North city should be complete")

	events := board.ScoreIncompleteFeatures()

	// Field touches North city. Should score 3. Bug: North not counted → 0 pts, no event created.
	require.Len(t, events, 1, "should return one scoring event (field scores 3); bug yields 0 events")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, 3, events[0].GetPoints(), "field should score 3 (North city)")
	assert.Equal(t, 3, board.Players["p1"].TotalScore)
}

func TestScoreIncompleteFeatures_FieldSameTileNonAdjacent(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// This test verifies that fields and cities on the same tile are NOT adjacent
	// if their edge segments are not physically next to each other
	// Example: tile with field on NorthFull, road in middle, city on SouthFull
	// The field and city are on the same tile but separated by the road

	// Create tile with field and city separated by road
	tile := Tile{
		ID: "separated",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull}},
			{Type: FeatureRoad, Edges: []EdgeSegment{EastMid, WestMid}},
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
			{Type: FeatureField, Edges: []EdgeSegment{EastNorth, EastSouth, WestNorth, WestSouth}},
		},
	}

	// Complete the city
	cityCloser := Tile{
		ID: "CC",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile},
		{Coord: Coord{0, -1}, Tile: cityCloser},
	}
	board.RebuildTileMap()

	// Add farmer to north field (zone 0)
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	// Verify city is complete
	featureMap := board.RebuildFeatureMap()
	var cityGroup *FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureCity {
			cityGroup = group
			break
		}
	}
	require.NotNil(t, cityGroup, "Should find city group")
	assert.True(t, board.IsCityComplete(cityGroup), "City should be complete")

	// Score
	events := board.ScoreIncompleteFeatures()

	// Should score 0 points (field and city are on same tile but not adjacent - separated by road)
	assert.Len(t, events, 0, "should not return scoring event for 0 points")
	assert.Equal(t, 0, board.Players["p1"].TotalScore)
}

func TestScoreIncompleteFeatures_FieldBothCrossTileAndSameTile(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// This test verifies that fields can score from both cross-tile and same-tile adjacency
	// Example: A field connects across tiles AND touches cities on the same tile

	// Tile 1: Field with city on same tile
	tile1 := Tile{
		ID: "T1",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull}},
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull, WestFull}}, // Adjacent to field via corners
		},
	}

	// Tile 2: Connects to tile1's field via EastFull
	tile2 := Tile{
		ID: "T2",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{WestFull}}, // Connects to tile1 field
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull}},
		},
	}

	// Complete both cities
	city1CloserS := Tile{
		ID: "C1S",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}
	city1CloserW := Tile{
		ID: "C1W",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}
	city2CloserN := Tile{
		ID: "C2N",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	city2CloserE := Tile{
		ID: "C2E",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}
	city2CloserS := Tile{
		ID: "C2S",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
		{Coord: Coord{1, 0}, Tile: tile2},
		{Coord: Coord{0, -1}, Tile: city1CloserS},
		{Coord: Coord{-1, 0}, Tile: city1CloserW},
		{Coord: Coord{1, 1}, Tile: city2CloserN},
		{Coord: Coord{2, 0}, Tile: city2CloserE},
		{Coord: Coord{1, -1}, Tile: city2CloserS},
	}
	board.RebuildTileMap()

	// Add farmer to tile1's field
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	// Verify both cities are complete
	featureMap := board.RebuildFeatureMap()
	completedCities := 0
	for _, group := range featureMap {
		if group.Type == FeatureCity && board.IsCityComplete(group) {
			completedCities++
		}
	}
	assert.Equal(t, 2, completedCities, "Should have 2 completed cities")

	// Score
	events := board.ScoreIncompleteFeatures()

	// Should score 6 points (3 × 2 cities: one from same-tile adjacency, one from cross-tile)
	assert.Len(t, events, 1, "should return one scoring event")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, 6, events[0].GetPoints())
	assert.Equal(t, 6, board.Players["p1"].TotalScore)
}

func TestScoreIncompleteFeatures_FieldSegmentAdjacencyExamples(t *testing.T) {
	t.Parallel()

	// This test documents specific examples of which edge segments are considered adjacent
	// NorthFull is adjacent to: WestNorth, WestFull, EastFull, EastNorth
	// NorthFull is NOT adjacent to: NorthMid (same edge), SouthFull (opposite), etc.

	testCases := []struct {
		name             string
		fieldEdges       []EdgeSegment
		cityEdges        []EdgeSegment
		shouldBeAdjacent bool
	}{
		{
			name:             "NorthFull field adjacent to WestFull city",
			fieldEdges:       []EdgeSegment{NorthFull},
			cityEdges:        []EdgeSegment{WestFull},
			shouldBeAdjacent: true,
		},
		{
			name:             "NorthFull field adjacent to EastFull city",
			fieldEdges:       []EdgeSegment{NorthFull},
			cityEdges:        []EdgeSegment{EastFull},
			shouldBeAdjacent: true,
		},
		{
			name:             "NorthFull field adjacent to WestNorth city",
			fieldEdges:       []EdgeSegment{NorthFull},
			cityEdges:        []EdgeSegment{WestNorth},
			shouldBeAdjacent: true,
		},
		{
			name:             "NorthFull field adjacent to EastNorth city",
			fieldEdges:       []EdgeSegment{NorthFull},
			cityEdges:        []EdgeSegment{EastNorth},
			shouldBeAdjacent: true,
		},
		{
			name:             "NorthFull field adjacent to SouthFull city when no separator",
			fieldEdges:       []EdgeSegment{NorthFull},
			cityEdges:        []EdgeSegment{SouthFull},
			shouldBeAdjacent: true,
		},
		{
			name:             "NorthFull field NOT adjacent to NorthMid city (same edge)",
			fieldEdges:       []EdgeSegment{NorthFull},
			cityEdges:        []EdgeSegment{NorthMid},
			shouldBeAdjacent: false,
		},
		{
			name:             "EastNorth field adjacent to NorthFull city",
			fieldEdges:       []EdgeSegment{EastNorth},
			cityEdges:        []EdgeSegment{NorthFull},
			shouldBeAdjacent: true,
		},
		{
			name:             "EastNorth field adjacent to EastMid city",
			fieldEdges:       []EdgeSegment{EastNorth},
			cityEdges:        []EdgeSegment{EastMid},
			shouldBeAdjacent: true,
		},
		{
			name:             "Multiple field edges, one adjacent",
			fieldEdges:       []EdgeSegment{NorthFull, SouthFull},
			cityEdges:        []EdgeSegment{WestFull},
			shouldBeAdjacent: true, // NorthFull is adjacent to WestFull
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			board := newBoardWithPlayers(t)

			// Create tile with field and city zones
			tile := Tile{
				ID: "test-tile",
				Zones: []FeatureZone{
					{Type: FeatureField, Edges: tc.fieldEdges},
					{Type: FeatureCity, Edges: tc.cityEdges},
				},
			}

			// Add closing tiles for all edges of the city to ensure it's complete
			board.Tiles = []PlacedTile{
				{Coord: Coord{0, 0}, Tile: tile},
			}

			// Track which directions we've added closers for (to avoid duplicates)
			addedClosers := make(map[Direction]bool)

			// Add closers for each direction the city has edges
			for _, edge := range tc.cityEdges {
				dir := edge.BaseDirection()
				if !addedClosers[dir] {
					neighborCoord := Coord{0, 0}.Neighbors()[dir]
					// Create a closer that matches the opposite segment
					oppositeEdge := OppositeSegments[edge]
					cityCloser := Tile{
						ID: fmt.Sprintf("closer-%s", dir),
						Zones: []FeatureZone{
							{Type: FeatureCity, Edges: []EdgeSegment{oppositeEdge}},
						},
					}
					board.Tiles = append(board.Tiles, PlacedTile{
						Coord: neighborCoord,
						Tile:  cityCloser,
					})
					addedClosers[dir] = true
				}
			}

			board.RebuildTileMap()

			// Add farmer to field
			board.Meeples = []*Meeple{{
				PlayerID:  "p1",
				Coord:     Coord{0, 0},
				ZoneIndex: 0,
				Type:      "default",
				Active:    true,
			}}
			board.Players["p1"].Meeples = 6

			// Verify city is complete
			featureMap := board.RebuildFeatureMap()
			var cityGroup *FeatureGroup
			for _, group := range featureMap {
				if group.Type == FeatureCity {
					cityGroup = group
					break
				}
			}
			require.NotNil(t, cityGroup, "Should find city group")
			require.True(t, board.IsCityComplete(cityGroup), "City should be complete")

			// Score
			events := board.ScoreIncompleteFeatures()

			if tc.shouldBeAdjacent {
				assert.Len(t, events, 1, "should score when adjacent")
				assert.Equal(t, 3, events[0].GetPoints(), "should score 3 points for 1 completed city")
			} else {
				assert.Len(t, events, 0, "should not score when not adjacent")
				assert.Equal(t, 0, board.Players["p1"].InGameScore)
			}
		})
	}
}

func TestScoreIncompleteFeatures_FieldTile12Example(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// This test verifies tile-12 scenario: field on SouthFull, two separate cities
	// City 1: NorthFull + EastFull
	// City 2: WestFull
	// Field should touch both cities via corner adjacency

	tile12 := Tile{
		ID: "tile-12",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{SouthFull}},
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, EastFull}},
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}

	// Complete city 1 (NorthFull + EastFull)
	cityCloserNorth := Tile{
		ID: "CN",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}},
		},
	}
	cityCloserEast := Tile{
		ID: "CE",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}},
		},
	}

	// Complete city 2 (WestFull)
	cityCloserWest := Tile{
		ID: "CW",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile12},
		{Coord: Coord{0, 1}, Tile: cityCloserNorth},
		{Coord: Coord{1, 0}, Tile: cityCloserEast},
		{Coord: Coord{-1, 0}, Tile: cityCloserWest},
	}
	board.RebuildTileMap()

	// Add farmer to field
	board.Meeples = []*Meeple{{
		PlayerID:  "p1",
		Coord:     Coord{0, 0},
		ZoneIndex: 0,
		Type:      "default",
		Active:    true,
	}}
	board.Players["p1"].Meeples = 6

	// Verify both cities are complete
	featureMap := board.RebuildFeatureMap()
	completedCities := 0
	for _, group := range featureMap {
		if group.Type == FeatureCity && board.IsCityComplete(group) {
			completedCities++
		}
	}
	assert.Equal(t, 2, completedCities, "Should have 2 completed cities")

	// Score - field should touch both cities
	events := board.ScoreIncompleteFeatures()

	// SouthFull is adjacent to WestFull and EastFull (via WestSouth and EastSouth respectively)
	// So the field touches both cities
	assert.Len(t, events, 1, "should return one scoring event")
	assert.Equal(t, "p1", events[0].GetPlayerID())
	assert.Equal(t, 6, events[0].GetPoints(), "should score 6 points (3 per city × 2 cities)")
	assert.Equal(t, 6, board.Players["p1"].TotalScore)
}

func TestGetWinners(t *testing.T) {
	t.Parallel()

	t.Run("no winners when game not finished", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.State = GameStatePlaying

		winners := board.GetWinners()
		assert.Empty(t, winners, "should return empty slice when game not finished")
	})

	t.Run("single winner", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.State = GameStateFinished

		// Set up players with different scores
		board.Players["p1"].TotalScore = 10
		board.Players["p2"].TotalScore = 5

		winners := board.GetWinners()
		assert.Len(t, winners, 1, "should return single winner")
		assert.Contains(t, winners, "p1", "p1 should be the winner")
		assert.NotContains(t, winners, "p2", "p2 should not be a winner")
	})

	t.Run("tie between two players", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.State = GameStateFinished

		// Set up players with same score
		board.Players["p1"].TotalScore = 10
		board.Players["p2"].TotalScore = 10

		winners := board.GetWinners()
		assert.Len(t, winners, 2, "should return both players as winners")
		assert.Contains(t, winners, "p1", "p1 should be a winner")
		assert.Contains(t, winners, "p2", "p2 should be a winner")
	})

	t.Run("tie between three players out of five", func(t *testing.T) {
		board := newBoardWithPlayers(t)

		// Add more players before finishing the game
		require.NoError(t, board.AddPlayer("p3", "Charlie"))
		require.NoError(t, board.AddPlayer("p4", "Diana"))
		require.NoError(t, board.AddPlayer("p5", "Eve"))

		// Now set the game as finished
		board.State = GameStateFinished

		// Set up scores: 3 players tie for first, 2 players have lower scores
		board.Players["p1"].TotalScore = 15
		board.Players["p2"].TotalScore = 15
		board.Players["p3"].TotalScore = 15
		board.Players["p4"].TotalScore = 10
		board.Players["p5"].TotalScore = 5

		winners := board.GetWinners()
		assert.Len(t, winners, 3, "should return three winners")
		assert.Contains(t, winners, "p1", "p1 should be a winner")
		assert.Contains(t, winners, "p2", "p2 should be a winner")
		assert.Contains(t, winners, "p3", "p3 should be a winner")
		assert.NotContains(t, winners, "p4", "p4 should not be a winner")
		assert.NotContains(t, winners, "p5", "p5 should not be a winner")
	})

	t.Run("all players tie", func(t *testing.T) {
		board := newBoardWithPlayers(t)

		// Add more players before finishing the game
		require.NoError(t, board.AddPlayer("p3", "Charlie"))

		// Now set the game as finished
		board.State = GameStateFinished

		// All players have the same score
		board.Players["p1"].TotalScore = 10
		board.Players["p2"].TotalScore = 10
		board.Players["p3"].TotalScore = 10

		winners := board.GetWinners()
		assert.Len(t, winners, 3, "should return all players as winners")
		assert.Contains(t, winners, "p1", "p1 should be a winner")
		assert.Contains(t, winners, "p2", "p2 should be a winner")
		assert.Contains(t, winners, "p3", "p3 should be a winner")
	})

	t.Run("winners included in game state response", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.State = GameStateFinished

		// Set up players with different scores
		board.Players["p1"].TotalScore = 15
		board.Players["p2"].TotalScore = 10

		response := board.GameStateResponse()
		assert.Equal(t, GameStateFinished, response.State)
		assert.Len(t, response.Winners, 1, "should include single winner in response")
		assert.Contains(t, response.Winners, "p1", "p1 should be the winner in response")
	})

	t.Run("tie included in game state response", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.State = GameStateFinished

		// Set up players with same score
		board.Players["p1"].TotalScore = 10
		board.Players["p2"].TotalScore = 10

		response := board.GameStateResponse()
		assert.Equal(t, GameStateFinished, response.State)
		assert.Len(t, response.Winners, 2, "should include both winners in response")
		assert.Contains(t, response.Winners, "p1", "p1 should be a winner in response")
		assert.Contains(t, response.Winners, "p2", "p2 should be a winner in response")
	})

	t.Run("winners field populated in GameBoard struct after EndGame", func(t *testing.T) {
		board := newBoardWithPlayers(t)
		board.State = GameStatePlaying

		// Set up players with different scores (use InGameScore since EndGame copies it to TotalScore)
		board.Players["p1"].InGameScore = 15
		board.Players["p2"].InGameScore = 10

		// Call EndGame to populate the Winners field
		_ = board.EndGame()

		// Check that the Winners field is populated in the actual GameBoard struct
		assert.Equal(t, GameStateFinished, board.State)
		assert.Len(t, board.Winners, 1, "should populate Winners field in GameBoard struct")
		assert.Contains(t, board.Winners, "p1", "p1 should be the winner in GameBoard struct")
		assert.NotContains(t, board.Winners, "p2", "p2 should not be a winner in GameBoard struct")
	})
}

func TestPopulateTileRacks_RoundRobinDistribution(t *testing.T) {
	t.Parallel()
	t.Run("basic two player equal distribution", func(t *testing.T) {
		// Create 4 tiles in catalog
		catalog := map[string]Tile{
			"T1": {ID: "T1"},
			"T2": {ID: "T2"},
			"T3": {ID: "T3"},
			"T4": {ID: "T4"},
		}

		board := newBoardWithTestCatalog(t, catalog)
		board.Config = GameConfig{
			MaxPlayers:       2,
			TileLookahead:    2,
			MeeplesPerPlayer: 7,
		}

		board.PopulateTileRacks()

		// Each player should have exactly 2 tiles (equal distribution)
		assert.Len(t, board.Players["p1"].TileRack, 2, "p1 should have 2 tiles")
		assert.Len(t, board.Players["p2"].TileRack, 2, "p2 should have 2 tiles")

		// Verify all 4 tiles were distributed (no duplicates)
		distributedTiles := make(map[string]bool)
		for _, tile := range board.Players["p1"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		for _, tile := range board.Players["p2"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		assert.Len(t, distributedTiles, 4, "all 4 tiles should be distributed")

		// DrawPile should be empty
		assert.Len(t, board.DrawPile, 0)
	})

	t.Run("contrived case: 3 tiles, 3 lookahead, 2 players", func(t *testing.T) {
		// Create exactly 3 tiles
		catalog := map[string]Tile{
			"T1": {ID: "T1"},
			"T2": {ID: "T2"},
			"T3": {ID: "T3"},
		}

		board := newBoardWithTestCatalog(t, catalog)
		board.Config = GameConfig{
			MaxPlayers:       2,
			TileLookahead:    3,
			MeeplesPerPlayer: 7,
		}

		board.PopulateTileRacks()

		// With 3 tiles and 3 lookahead for 2 players:
		// Total tiles (3) < (players * lookahead) = 2*3 = 6
		// Round 1: p1 gets 1 tile, p2 gets 1 tile (2 tiles used)
		// Round 2: p1 gets 1 tile, p2 gets nothing (3 tiles used, pile empty)
		// So p1 should have 2 tiles, p2 should have 1 tile

		p1Tiles := len(board.Players["p1"].TileRack)
		p2Tiles := len(board.Players["p2"].TileRack)
		totalTiles := p1Tiles + p2Tiles

		assert.Equal(t, 3, totalTiles, "all 3 tiles should be distributed")
		// p1 should get one more tile than p2 due to round-robin with odd number
		assert.Greater(t, p1Tiles, p2Tiles, "p1 should get more tiles than p2 with 3 tiles and round-robin")

		// Verify all tiles are unique
		distributedTiles := make(map[string]bool)
		for _, tile := range board.Players["p1"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		for _, tile := range board.Players["p2"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		assert.Len(t, distributedTiles, 3, "all 3 tiles should be distributed to players")

		// DrawPile should be empty
		assert.Len(t, board.DrawPile, 0)
	})

	t.Run("three players equal distribution", func(t *testing.T) {
		// Create 9 tiles
		catalog := map[string]Tile{
			"T1": {ID: "T1"},
			"T2": {ID: "T2"},
			"T3": {ID: "T3"},
			"T4": {ID: "T4"},
			"T5": {ID: "T5"},
			"T6": {ID: "T6"},
			"T7": {ID: "T7"},
			"T8": {ID: "T8"},
			"T9": {ID: "T9"},
		}

		board := newBoardWithTestCatalog(t, catalog)
		board.Config = GameConfig{
			MaxPlayers:       3,
			TileLookahead:    3,
			MeeplesPerPlayer: 7,
		}
		require.NoError(t, board.AddPlayer("p3", "Charlie"))

		board.PopulateTileRacks()

		// Each player should have exactly 3 tiles (9 tiles / 3 players)
		assert.Len(t, board.Players["p1"].TileRack, 3, "p1 should have 3 tiles")
		assert.Len(t, board.Players["p2"].TileRack, 3, "p2 should have 3 tiles")
		assert.Len(t, board.Players["p3"].TileRack, 3, "p3 should have 3 tiles")

		// Verify all 9 tiles are unique and distributed
		distributedTiles := make(map[string]bool)
		for _, tile := range board.Players["p1"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		for _, tile := range board.Players["p2"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		for _, tile := range board.Players["p3"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		assert.Len(t, distributedTiles, 9, "all 9 tiles should be distributed")

		// DrawPile should be empty
		assert.Len(t, board.DrawPile, 0)
	})

	t.Run("insufficient tiles for all lookahead", func(t *testing.T) {
		// Create only 2 tiles for 3 players with 2 lookahead each
		catalog := map[string]Tile{
			"T1": {ID: "T1"},
			"T2": {ID: "T2"},
		}

		board := newBoardWithTestCatalog(t, catalog)
		board.Config = GameConfig{
			MaxPlayers:       3,
			TileLookahead:    2,
			MeeplesPerPlayer: 7,
		}
		require.NoError(t, board.AddPlayer("p3", "Charlie"))

		board.PopulateTileRacks()

		// Only 2 tiles available, distributed round-robin
		// Round 1: p1 gets T1, p2 gets T2, p3 gets nothing (pile empty)
		p1Tiles := len(board.Players["p1"].TileRack)
		p2Tiles := len(board.Players["p2"].TileRack)
		p3Tiles := len(board.Players["p3"].TileRack)

		assert.Equal(t, 1, p1Tiles, "p1 should have 1 tile")
		assert.Equal(t, 1, p2Tiles, "p2 should have 1 tile")
		assert.Equal(t, 0, p3Tiles, "p3 should have 0 tiles")

		// Verify all tiles are unique
		distributedTiles := make(map[string]bool)
		for _, tile := range board.Players["p1"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		for _, tile := range board.Players["p2"].TileRack {
			assert.False(t, distributedTiles[tile.ID], "tile %s should not be duplicated", tile.ID)
			distributedTiles[tile.ID] = true
		}
		assert.Len(t, distributedTiles, 2, "all 2 tiles should be distributed")

		// DrawPile should be empty
		assert.Len(t, board.DrawPile, 0)
	})
}

func TestSegmentedFieldConnection(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Place two tiles with split fields - left fields should connect, right fields should NOT connect
	board.Tiles = []PlacedTile{
		{
			Coord: Coord{0, 0},
			Tile: Tile{
				ID: "SPLIT1",
				Zones: []FeatureZone{
					{Type: FeatureRoad, Edges: []EdgeSegment{NorthEast, SouthEast}},
					{Type: FeatureField, Edges: []EdgeSegment{NorthWest, WestFull, SouthWest}}, // Left field
					{Type: FeatureField, Edges: []EdgeSegment{EastFull}},                       // Right field
				},
			},
		},
		{
			Coord: Coord{0, 1}, // North neighbor
			Tile: Tile{
				ID: "SPLIT2",
				Zones: []FeatureZone{
					{Type: FeatureRoad, Edges: []EdgeSegment{NorthEast, SouthEast}},
					{Type: FeatureField, Edges: []EdgeSegment{NorthWest, WestFull, SouthWest}}, // Left field (should connect)
					{Type: FeatureField, Edges: []EdgeSegment{EastFull}},                       // Right field (should NOT connect)
				},
			},
		},
	}

	board.RebuildTileMap()
	featureMap := board.RebuildFeatureMap()

	// Find field groups
	var leftFieldGroup, rightFieldGroup1, rightFieldGroup2 *FeatureGroup
	for _, group := range featureMap {
		if group.Type != FeatureField {
			continue
		}
		if len(group.Zones) == 2 {
			leftFieldGroup = group // The connected left fields
		}
		if len(group.Zones) == 1 {
			if rightFieldGroup1 == nil {
				rightFieldGroup1 = group
			} else {
				rightFieldGroup2 = group
			}
		}
	}

	// Verify left fields connected
	require.NotNil(t, leftFieldGroup, "left fields should be connected into one group")
	assert.Len(t, leftFieldGroup.Zones, 2, "left field group should have 2 zones")

	// Verify right fields did NOT connect
	require.NotNil(t, rightFieldGroup1, "right field 1 should exist as separate group")
	require.NotNil(t, rightFieldGroup2, "right field 2 should exist as separate group")
	assert.Len(t, rightFieldGroup1.Zones, 1, "right field 1 should be isolated")
	assert.Len(t, rightFieldGroup2.Zones, 1, "right field 2 should be isolated")
}

func TestSegmentedFieldMeeplePlacement(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.State = GameStatePlaying
	board.Turn = Turn{PlayerID: "p1", Phase: PhaseMeeple}

	// Place a tile with split fields
	splitTile := Tile{
		ID: "SPLIT",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthEast, SouthEast}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, WestFull, SouthWest}}, // Zone 1: Left field
			{Type: FeatureField, Edges: []EdgeSegment{EastFull}},                       // Zone 2: Right field
		},
	}

	coord := Coord{0, 0}
	board.Tiles = []PlacedTile{{Coord: coord, Tile: splitTile}}
	board.RebuildTileMap()
	board.LastPlacedTile = &coord

	// Should be able to place meeple on left field (zone 1)
	err := board.PlaceMeeple(coord, 1, "p1")
	require.NoError(t, err)

	// Reset for second test
	board = newBoardWithPlayers(t)
	board.State = GameStatePlaying
	board.Turn = Turn{PlayerID: "p1", Phase: PhaseMeeple}
	board.Tiles = []PlacedTile{{Coord: coord, Tile: splitTile}}
	board.RebuildTileMap()
	board.LastPlacedTile = &coord

	// Should also be able to place meeple on right field (zone 2) - it's a different field
	err = board.PlaceMeeple(coord, 2, "p1")
	require.NoError(t, err)
}

func TestTilePlacementWithSegments(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.State = GameStatePlaying
	board.Turn = Turn{PlayerID: "p1", Phase: PhasePlace}

	// Place first tile with NorthWest and NorthEast segments
	firstTile := Tile{
		ID: "FIRST",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthEast, SouthEast}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, WestFull, SouthWest}},
		},
	}

	coord1 := Coord{0, 0}
	board.Tiles = []PlacedTile{{Coord: coord1, Tile: firstTile}}
	board.RebuildTileMap()

	// Try to place matching tile to the north - should succeed
	matchingTile := Tile{
		ID: "MATCH",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthEast, SouthEast}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, WestFull, SouthWest}},
		},
	}

	coord2 := Coord{0, 1}
	err := board.CanPlaceTileAt(coord2, matchingTile)
	assert.NoError(t, err, "matching segments should allow placement")

	// Try to place mismatched tile - should fail
	mismatchedTile := Tile{
		ID: "MISMATCH",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthWest, SouthWest}}, // Wrong segments!
			{Type: FeatureField, Edges: []EdgeSegment{NorthEast, EastFull, SouthEast}},
		},
	}

	err = board.CanPlaceTileAt(coord2, mismatchedTile)
	assert.Error(t, err, "mismatched segments should prevent placement")
}

func TestRotationWithSegments(t *testing.T) {
	t.Parallel()

	// Test that segment rotation works correctly
	tile := Tile{
		ID: "TEST",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthWest, SouthEast}},
		},
	}

	// Rotate 90 degrees
	rotated90 := tile.Rotated(90)
	assert.Equal(t, []EdgeSegment{EastNorth, WestSouth}, rotated90.Zones[0].Edges)

	// Rotate 180 degrees
	rotated180 := tile.Rotated(180)
	assert.Equal(t, []EdgeSegment{SouthEast, NorthWest}, rotated180.Zones[0].Edges)

	// Rotate 270 degrees
	rotated270 := tile.Rotated(270)
	assert.Equal(t, []EdgeSegment{WestSouth, EastNorth}, rotated270.Zones[0].Edges)
}

func TestSegmentMismatchRejection(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.State = GameStatePlaying
	board.Turn = Turn{PlayerID: "p1", Phase: PhasePlace}

	// Place a tile with NorthWest field and NorthEast road
	firstTile := Tile{
		ID: "FIRST",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest}},
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthEast}},
		},
	}

	coord1 := Coord{0, 0}
	board.Tiles = []PlacedTile{{Coord: coord1, Tile: firstTile}}
	board.RebuildTileMap()

	// Try to place a tile that has road on SouthWest (matches field) - should fail
	badTile := Tile{
		ID: "BAD",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{SouthWest}},
			{Type: FeatureField, Edges: []EdgeSegment{SouthEast}},
		},
	}

	coord2 := Coord{0, 1}
	err := board.CanPlaceTileAt(coord2, badTile)
	assert.Error(t, err, "should reject tile with mismatched segment types")

	// Try to place correct tile - should succeed
	goodTile := Tile{
		ID: "GOOD",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{SouthWest}},
			{Type: FeatureRoad, Edges: []EdgeSegment{SouthEast}},
		},
	}

	err = board.CanPlaceTileAt(coord2, goodTile)
	assert.NoError(t, err, "should accept tile with matching segment types")
}

// TestMidSegmentRotation tests that Mid segments rotate correctly
func TestMidSegmentRotation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		segment  EdgeSegment
		rotation int
		expected EdgeSegment
	}{
		{"NorthMid 90°", NorthMid, 90, EastMid},
		{"NorthMid 180°", NorthMid, 180, SouthMid},
		{"NorthMid 270°", NorthMid, 270, WestMid},
		{"EastMid 90°", EastMid, 90, SouthMid},
		{"EastMid 180°", EastMid, 180, WestMid},
		{"EastMid 270°", EastMid, 270, NorthMid},
		{"SouthMid 90°", SouthMid, 90, WestMid},
		{"SouthMid 180°", SouthMid, 180, NorthMid},
		{"SouthMid 270°", SouthMid, 270, EastMid},
		{"WestMid 90°", WestMid, 90, NorthMid},
		{"WestMid 180°", WestMid, 180, EastMid},
		{"WestMid 270°", WestMid, 270, SouthMid},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := RotateSegment(tt.segment, tt.rotation)
			assert.Equal(t, tt.expected, result, "segment rotation mismatch")
		})
	}
}

// TestMidSegmentOpposites tests that Mid segments have correct opposites
func TestMidSegmentOpposites(t *testing.T) {
	t.Parallel()

	tests := []struct {
		segment  EdgeSegment
		opposite EdgeSegment
	}{
		{NorthMid, SouthMid},
		{SouthMid, NorthMid},
		{EastMid, WestMid},
		{WestMid, EastMid},
	}

	for _, tt := range tests {
		t.Run(string(tt.segment), func(t *testing.T) {
			result := OppositeSegments[tt.segment]
			assert.Equal(t, tt.opposite, result, "opposite segment mismatch")
		})
	}
}

// TestTileWithMidSegmentRoad tests a tile with a road using Mid segment
func TestTileWithMidSegmentRoad(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.State = GameStatePlaying
	board.Turn = Turn{PlayerID: "p1", Phase: PhasePlace}

	// Create tile similar to tile-6: city on north, road on EastMid, field wraps around
	tile1 := Tile{
		ID: "CITY_ROAD_MID",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}},
			{Type: FeatureRoad, Edges: []EdgeSegment{EastMid}},
			{Type: FeatureField, Edges: []EdgeSegment{WestFull, SouthFull, EastNorth, EastSouth}},
		},
	}

	// Create a matching tile to connect to the road
	tile2 := Tile{
		ID: "ROAD_MID_CONNECT",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestNorth, WestSouth}},
		},
	}

	// Place first tile
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile1},
	}
	board.RebuildTileMap()

	// Verify second tile can connect on the east
	err := board.CanPlaceTileAt(Coord{1, 0}, tile2)
	assert.NoError(t, err, "tile with WestMid road should connect to tile with EastMid road")

	// Place second tile and verify road connection
	board.Tiles = append(board.Tiles, PlacedTile{Coord: Coord{1, 0}, Tile: tile2})
	board.RebuildTileMap()
	featureMap := board.RebuildFeatureMap()

	// Find the road group
	var roadGroup *FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureRoad {
			roadGroup = group
			break
		}
	}

	require.NotNil(t, roadGroup, "road group should exist")
	assert.Len(t, roadGroup.Zones, 2, "road should connect both tiles")
}

// TestMidSegmentFieldWrapping tests that fields can properly wrap around Mid segment roads
func TestMidSegmentFieldWrapping(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)

	// Tile with road on NorthMid, field wraps around taking NorthWest, NorthEast, and other edges
	tile := Tile{
		ID: "FIELD_WRAP",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, NorthEast, EastFull, SouthFull, WestFull}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: tile},
	}
	board.RebuildTileMap()

	// Get segments on north direction
	segmentMap := tile.SegmentsOnDirection(North)

	// Should have NorthMid as road, NorthWest and NorthEast as field
	assert.Equal(t, Feature(FeatureRoad), segmentMap[NorthMid], "NorthMid should be road")
	assert.Equal(t, Feature(FeatureField), segmentMap[NorthWest], "NorthWest should be field")
	assert.Equal(t, Feature(FeatureField), segmentMap[NorthEast], "NorthEast should be field")
}

// TestMidSegmentPlacement tests tile placement validation with Mid segments
func TestMidSegmentPlacement(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.State = GameStatePlaying
	board.Turn = Turn{PlayerID: "p1", Phase: PhasePlace}

	// Base tile with road on SouthMid
	baseTile := Tile{
		ID: "BASE",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{SouthMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, WestFull, SouthWest, SouthEast}},
		},
	}

	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: baseTile},
	}
	board.RebuildTileMap()

	// Try to place tile with city on NorthMid where road is expected - should fail
	wrongTile := Tile{
		ID: "WRONG",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, NorthEast, EastFull, SouthFull, WestFull}},
		},
	}

	err := board.CanPlaceTileAt(Coord{0, -1}, wrongTile)
	assert.Error(t, err, "should reject tile with city on NorthMid when road expected")

	// Try to place tile with road on NorthMid - should succeed
	correctTile := Tile{
		ID: "CORRECT",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, NorthEast, EastFull, SouthFull, WestFull}},
		},
	}

	err = board.CanPlaceTileAt(Coord{0, -1}, correctTile)
	assert.NoError(t, err, "should accept tile with road on NorthMid")
}

// TestMidSegmentRoadCompletion tests road completion with Mid segments
func TestMidSegmentRoadCompletion(t *testing.T) {
	t.Parallel()
	board := newBoardWithPlayers(t)
	board.State = GameStatePlaying

	// Create two tiles with roads that connect via Mid segments
	tile1 := Tile{
		ID: "ROAD1",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestMid, EastMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, SouthFull, WestNorth, WestSouth, EastNorth, EastSouth}},
		},
	}

	tile2 := Tile{
		ID: "ROAD2",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestMid, EastMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, SouthFull, WestNorth, WestSouth, EastNorth, EastSouth}},
		},
	}

	// Create end caps for the road
	endCapWest := Tile{
		ID: "END_WEST",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{EastMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, SouthFull, WestFull, EastNorth, EastSouth}},
		},
	}

	endCapEast := Tile{
		ID: "END_EAST",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{WestMid}},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, SouthFull, EastFull, WestNorth, WestSouth}},
		},
	}

	// Place tiles to create a complete road: endCapWest - tile1 - tile2 - endCapEast
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: endCapWest},
		{Coord: Coord{1, 0}, Tile: tile1},
		{Coord: Coord{2, 0}, Tile: tile2},
		{Coord: Coord{3, 0}, Tile: endCapEast},
	}

	board.RebuildTileMap()
	featureMap := board.RebuildFeatureMap()

	// Find the road group
	var roadGroup *FeatureGroup
	for _, group := range featureMap {
		if group.Type == FeatureRoad {
			roadGroup = group
			break
		}
	}

	require.NotNil(t, roadGroup, "road group should exist")
	assert.Len(t, roadGroup.Zones, 4, "road should connect all 4 tiles")

	// Check if road is complete
	isComplete := board.IsRoadComplete(roadGroup)
	assert.True(t, isComplete, "road with Mid segments should be complete")
}

func TestNewGameBoardWithConfigUsesTileCounts(t *testing.T) {
	testCatalog := map[string]Tile{
		"A": {
			ID:    "A",
			Count: 2,
			Zones: []FeatureZone{
				{
					Type:   FeatureField,
					Edges:  []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull},
					Center: false,
					X:      50.0,
					Y:      50.0,
				},
			},
		},
		"B": {
			ID:    "B",
			Count: 3,
			Zones: []FeatureZone{
				{
					Type:   FeatureField,
					Edges:  []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull},
					Center: false,
					X:      50.0,
					Y:      50.0,
				},
			},
		},
		"C": {
			ID: "C",
			Zones: []FeatureZone{
				{
					Type:   FeatureField,
					Edges:  []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull},
					Center: false,
					X:      50.0,
					Y:      50.0,
				},
			},
		},
	}

	// Register the test catalog
	RegisterTileCatalog(&TileCatalogInfo{
		ID:    "test-counts",
		Tiles: testCatalog,
	})

	config := DefaultGameConfig()
	config.TileCatalogID = "test-counts"
	board := NewGameBoardWithConfig("creator", config)
	require.NotNil(t, board)
	assert.Len(t, board.DrawPile, 6)

	counts := map[string]int{}
	for _, id := range board.DrawPile {
		counts[id]++
	}

	assert.Equal(t, 2, counts["A"])
	assert.Equal(t, 3, counts["B"])
	assert.Equal(t, 1, counts["C"])
}
