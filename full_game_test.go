package tileengine

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// playRandomGame plays legal random moves until the game ends, placing a
// meeple about a third of the time.
func playRandomGame(t *testing.T, seed int64, players ...string) *GameBoard {
	t.Helper()
	rng := rand.New(rand.NewSource(seed))
	b := NewGameBoard(players[0])
	b.SetRNG(rand.New(rand.NewSource(seed)))
	for _, p := range players {
		require.NoError(t, b.AddPlayer(p, p))
	}
	require.NoError(t, b.StartGame())

	for turns := 0; b.State == GameStatePlaying; turns++ {
		require.Less(t, turns, 500, "game should end")
		pid := b.Turn.PlayerID
		held := b.Players[pid].TileRack[0]
		options := b.GetValidPlacementsForPlayer()[held.ID]
		if len(options) == 0 {
			require.NoError(t, b.DiscardTile(pid, held.ID))
			continue
		}
		choice := options[rng.Intn(len(options))]
		rotation := choice.Rotations[rng.Intn(len(choice.Rotations))]
		tile, ok := GetTileByID(b.TileCatalog, held.ID)
		require.True(t, ok)
		require.NoError(t, b.PlaceTile(choice.Coord, tile.Rotated(rotation)))
		if zones := b.GetValidMeeplePlacementsForPlayer(); len(zones) > 0 && rng.Float64() < 0.35 {
			require.NoError(t, b.PlaceMeeple(choice.Coord, zones[rng.Intn(len(zones))], pid))
		}
		_, _, err := b.EndTurn()
		require.NoError(t, err)
	}
	return b
}

func TestFullGame_PlaysToTheEnd(t *testing.T) {
	for seed := int64(1); seed <= 5; seed++ {
		b := playRandomGame(t, seed, "ada", "grace", "alan")
		assert.Equal(t, GameStateFinished, b.State)
		assert.Empty(t, b.DrawPile)
		assert.NotEmpty(t, b.Winners)
		assert.Greater(t, len(b.Tiles), 50, "most of the 72 tiles get placed")
		for _, p := range b.Players {
			assert.GreaterOrEqual(t, p.TotalScore, p.InGameScore, "end scoring only adds")
		}
	}
}

func TestEndTurn_NeedsATileFirst(t *testing.T) {
	b := NewGameBoard("a")
	require.NoError(t, b.AddPlayer("a", "a"))
	require.NoError(t, b.AddPlayer("b", "b"))
	_, _, err := b.EndTurn()
	assert.Error(t, err, "not started")
	require.NoError(t, b.StartGame())
	_, _, err = b.EndTurn()
	assert.Error(t, err, "still in the place phase")
}
