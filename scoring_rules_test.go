package tileengine

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An unfinished monastery with 5 of its 8 neighbours filled: 6 tiles in its square.
func unfinishedMonasteryBoard(t *testing.T) *GameBoard {
	t.Helper()
	board := newBoardWithPlayers(t)
	board.Tiles = []PlacedTile{{Coord: Coord{0, 0}, Tile: Tile{ID: "M", Zones: []FeatureZone{{Type: FeatureMonastery}}}}}
	for _, c := range []Coord{{0, 1}, {1, 0}, {0, -1}, {-1, 0}, {1, 1}} {
		board.Tiles = append(board.Tiles, PlacedTile{Coord: c, Tile: Tile{ID: "F"}})
	}
	board.RebuildTileMap()
	board.Meeples = []*Meeple{{PlayerID: "p1", Coord: Coord{0, 0}, Type: "default", Active: true}}
	return board
}

func TestScoringRules_DefaultsWhenUnset(t *testing.T) {
	board := unfinishedMonasteryBoard(t)
	require.Nil(t, board.Config.Scoring)
	board.ScoreIncompleteFeatures()
	assert.Equal(t, 6, board.Players["p1"].TotalScore)
}

func TestScoringRules_CustomValues(t *testing.T) {
	board := unfinishedMonasteryBoard(t)
	rules := DefaultScoringRules()
	rules.OpenMonasteryTile = 3
	board.Config.Scoring = &rules
	board.ScoreIncompleteFeatures()
	assert.Equal(t, 18, board.Players["p1"].TotalScore, "3 points for each of the 6 tiles")
}

func TestScoringRules_CompletedRoad(t *testing.T) {
	board := newBoardWithPlayers(t)
	rules := DefaultScoringRules()
	rules.RoadTile = 5
	board.Config.Scoring = &rules
	// A road that ends in a dead end at both sides: road on east edge of one
	// tile, west edge of the next, each stopping at the tile centre.
	board.Tiles = []PlacedTile{
		{Coord: Coord{0, 0}, Tile: Tile{ID: "A", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{EastMid}}}}},
		{Coord: Coord{1, 0}, Tile: Tile{ID: "B", Zones: []FeatureZone{{Type: FeatureRoad, Edges: []EdgeSegment{WestMid}}}}},
	}
	board.RebuildTileMap()
	board.Meeples = []*Meeple{{PlayerID: "p1", Coord: Coord{0, 0}, Type: "default", Active: true}}
	board.ScoreCompletedFeatures()
	assert.Equal(t, 10, board.Players["p1"].InGameScore, "2 tiles at 5 points each")
}

func TestScoringRules_SurviveJSON(t *testing.T) {
	cfg := DefaultGameConfig()
	rules := DefaultScoringRules()
	rules.FieldCity = 4
	cfg.Scoring = &rules
	data, err := json.Marshal(cfg)
	require.NoError(t, err)
	var back GameConfig
	require.NoError(t, json.Unmarshal(data, &back))
	require.NotNil(t, back.Scoring)
	assert.Equal(t, 4, back.Scoring.FieldCity)

	// A saved game from before Scoring existed still loads, with the defaults.
	var old GameConfig
	require.NoError(t, json.Unmarshal([]byte(`{"maxPlayers":2,"tileCatalogId":"starter"}`), &old))
	assert.Nil(t, old.Scoring)
}
