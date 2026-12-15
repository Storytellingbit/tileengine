package tileengine

import (
	"math/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func startedBoard(t *testing.T, seed int64) *GameBoard {
	t.Helper()
	b := NewGameBoard("p1")
	require.NoError(t, b.AddPlayer("p1", "Alice"))
	require.NoError(t, b.AddPlayer("p2", "Bob"))
	b.SetRNG(rand.New(rand.NewSource(seed)))
	require.NoError(t, b.StartGame())
	return b
}

func heldTile(b *GameBoard) Tile { return b.Players[b.Turn.PlayerID].TileRack[0] }

func otherPlayer(b *GameBoard) string {
	for _, id := range b.Order {
		if id != b.Turn.PlayerID {
			return id
		}
	}
	return ""
}

func TestPlaceTileRejectsChangedShape(t *testing.T) {
	b := startedBoard(t, 1)
	held := heldTile(b)
	forged := Tile{ID: held.ID, Zones: []FeatureZone{{Type: FeatureMonastery, Center: true, X: 50, Y: 50}}}
	err := b.PlaceTile(Coord{0, 0}, forged)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "does not match the catalog")

	// A real catalog tile, rotated, is still accepted by the old call.
	real, _ := GetTileByID(b.TileCatalog, held.ID)
	assert.NoError(t, b.PlaceTile(Coord{0, 0}, real.Rotated(90)))
}

func TestPlaceTileRejectsEdgesThatDisagreeWithRotation(t *testing.T) {
	b := startedBoard(t, 1)
	real, _ := GetTileByID(b.TileCatalog, heldTile(b).ID)
	turned := real.Rotated(90)
	turned.Rotation = 0 // claims to be unrotated but its edges are turned
	if len(real.Zones[0].Edges) > 0 && real.Zones[0].Edges[0] != turned.Zones[0].Edges[0] {
		assert.Error(t, b.PlaceTile(Coord{0, 0}, turned))
	}
}

func TestPlaceTileByID(t *testing.T) {
	b := startedBoard(t, 2)
	me, them := b.Turn.PlayerID, otherPlayer(b)
	held := heldTile(b).ID

	assert.ErrorContains(t, b.PlaceTileByID(them, Coord{0, 0}, b.Players[them].TileRack[0].ID, 0), "not your turn")
	assert.ErrorContains(t, b.PlaceTileByID(me, Coord{0, 0}, held, 45), "rotation must be")
	assert.ErrorContains(t, b.PlaceTileByID(me, Coord{0, 0}, "tile-nope", 0), "not in your rack")

	require.NoError(t, b.PlaceTileByID(me, Coord{0, 0}, held, 270))
	placed, ok := b.TileAt(Coord{0, 0})
	require.True(t, ok)
	want, _ := GetTileByID(b.TileCatalog, held)
	assert.Equal(t, want.Rotated(270).Zones, placed.Tile.Zones)
	assert.Equal(t, 270, placed.Tile.Rotation)
	assert.Equal(t, me, placed.PlacedBy)
}

func TestRotatedAddsUp(t *testing.T) {
	tile, _ := GetTileByID(StarterCatalog(), "tile-D")
	twice := tile.Rotated(90).Rotated(90)
	assert.Equal(t, 180, twice.Rotation)
	assert.Equal(t, tile.Rotated(180).Zones, twice.Zones)
	assert.Equal(t, 0, tile.Rotated(270).Rotated(90).Rotation)
}

// playSeeded plays a whole game of random legal moves using only the
// recommended API and returns the final scores in turn order.
func playSeeded(t *testing.T, seed int64) (order []string, scores []int, tiles []PlacedTile) {
	t.Helper()
	b := NewGameBoard("p0")
	for i, n := range []string{"Ada", "Grace", "Alan"} {
		require.NoError(t, b.AddPlayer(string(rune('a'+i)), n))
	}
	b.SetRNG(rand.New(rand.NewSource(seed)))
	require.NoError(t, b.StartGame())
	moves := rand.New(rand.NewSource(seed + 1))
	for b.State == GameStatePlaying {
		pid := b.Turn.PlayerID
		held := b.Players[pid].TileRack[0].ID
		opts := b.GetValidPlacementsForPlayer()[held]
		if len(opts) == 0 {
			_, err := b.DiscardUnplayableTile(pid, held)
			require.NoError(t, err)
			continue
		}
		o := opts[moves.Intn(len(opts))]
		require.NoError(t, b.PlaceTileByID(pid, o.Coord, held, o.Rotations[moves.Intn(len(o.Rotations))]))
		if z := b.GetValidMeeplePlacementsForPlayer(); len(z) > 0 && moves.Intn(3) == 0 {
			require.NoError(t, b.PlaceMeeple(o.Coord, z[moves.Intn(len(z))], pid))
		}
		_, _, err := b.EndTurn()
		require.NoError(t, err)
	}
	for _, id := range b.Order {
		scores = append(scores, b.Players[id].TotalScore)
	}
	return b.Order, scores, b.Tiles
}

func TestSameSeedSameGame(t *testing.T) {
	o1, s1, t1 := playSeeded(t, 7)
	o2, s2, t2 := playSeeded(t, 7)
	assert.Equal(t, o1, o2)
	assert.Equal(t, s1, s2)
	assert.Equal(t, t1, t2)

	// And the pile itself is fixed by the seed.
	a, b := NewGameBoard("x"), NewGameBoard("x")
	a.SetRNG(rand.New(rand.NewSource(3)))
	b.SetRNG(rand.New(rand.NewSource(3)))
	assert.Equal(t, a.DrawPile, b.DrawPile)
	b.SetRNG(rand.New(rand.NewSource(4)))
	assert.NotEqual(t, a.DrawPile, b.DrawPile)
}

func TestSetRNGLeavesHandBuiltPileAlone(t *testing.T) {
	b := NewGameBoard("x")
	b.DrawPile = []string{"tile-A", "tile-B"}
	b.SetRNG(rand.New(rand.NewSource(1)))
	assert.Equal(t, []string{"tile-A", "tile-B"}, b.DrawPile)
}

// lastTileUnplayable sets up a board where the current player's only tile
// (a city on all four sides) fits nowhere and the draw pile is empty.
func lastTileUnplayable(t *testing.T, otherHasTile bool) *GameBoard {
	t.Helper()
	b := startedBoard(t, 5)
	cat := b.TileCatalog
	first := b.Turn.PlayerID
	b.Players[first].TileRack = []Tile{cat["tile-B"]} // monastery, field on every side
	require.NoError(t, b.PlaceTileByID(first, Coord{0, 0}, "tile-B", 0))
	_, _, err := b.EndTurn()
	require.NoError(t, err)

	b.DrawPile = nil
	b.Players[b.Turn.PlayerID].TileRack = []Tile{cat["tile-C"]} // city on every side
	b.Players[first].TileRack = nil
	if otherHasTile {
		b.Players[first].TileRack = []Tile{cat["tile-B"]}
	}
	require.Empty(t, b.GetValidPlacementsForPlayer())
	return b
}

func TestLastDiscardEndsGame(t *testing.T) {
	b := lastTileUnplayable(t, false)
	_, err := b.DiscardUnplayableTile(b.Turn.PlayerID, "tile-C")
	require.NoError(t, err)
	assert.Equal(t, GameStateFinished, b.State)
	assert.NotEmpty(t, b.Winners)
}

func TestLastDiscardPassesTurn(t *testing.T) {
	b := lastTileUnplayable(t, true)
	me := b.Turn.PlayerID
	require.NoError(t, b.DiscardTile(me, "tile-C")) // old call behaves the same
	assert.Equal(t, GameStatePlaying, b.State)
	assert.NotEqual(t, me, b.Turn.PlayerID)
	assert.Equal(t, PhasePlace, b.Turn.Phase)
	assert.NotEmpty(t, b.GetValidPlacementsForPlayer())
}

func TestWinnersFollowTurnOrder(t *testing.T) {
	b := startedBoard(t, 9)
	for _, p := range b.Players {
		p.TotalScore = 10
	}
	b.State = GameStateFinished
	for i := 0; i < 20; i++ {
		assert.Equal(t, b.Order, b.GetWinners())
	}
}

func TestNewGameReturnsError(t *testing.T) {
	_, err := NewGame("x", GameConfig{TileCatalogID: "no-such-catalog", MaxPlayers: 5, MeeplesPerPlayer: 7, TileLookahead: 1})
	assert.Error(t, err)
	_, err = NewGame("x", GameConfig{})
	assert.Error(t, err)
	b, err := NewGame("x", DefaultGameConfig())
	require.NoError(t, err)
	assert.Len(t, b.DrawPile, 72)
}
