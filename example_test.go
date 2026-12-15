package tileengine_test

import (
	"fmt"

	"github.com/lukio3/tileengine"
)

// A two-player game on the starter tiles: the first player puts their tile
// down wherever it first fits, skips placing a meeple, and ends their turn.
func Example() {
	b := tileengine.NewGameBoard("ada")
	_ = b.AddPlayer("ada", "Ada")
	_ = b.AddPlayer("grace", "Grace")
	if err := b.StartGame(); err != nil {
		panic(err)
	}

	first := b.Turn.PlayerID
	held := b.Players[first].TileRack[0].ID
	spot := b.GetValidPlacementsForPlayer()[held][0]

	if err := b.PlaceTileByID(first, spot.Coord, held, spot.Rotations[0]); err != nil {
		panic(err)
	}
	_, _, _ = b.EndTurn()

	fmt.Println("tiles on the board:", len(b.Tiles))
	fmt.Println("turn passed on:", b.Turn.PlayerID != first)
	fmt.Println("phase:", b.Turn.Phase)
	// Output:
	// tiles on the board: 1
	// turn passed on: true
	// phase: place
}

// Your own tiles: a catalog is a map of definitions, each with its zones
// (which edges a feature touches) and how many copies go in the bag.
func ExampleRegisterTileCatalog() {
	straight := tileengine.Tile{
		ID: "straight",
		Zones: []tileengine.FeatureZone{
			{Type: tileengine.FeatureRoad, Edges: []tileengine.EdgeSegment{tileengine.WestMid, tileengine.EastMid}, X: 50, Y: 50},
			{Type: tileengine.FeatureField, Edges: []tileengine.EdgeSegment{tileengine.NorthFull, tileengine.WestNorth, tileengine.EastNorth}, X: 50, Y: 80},
			{Type: tileengine.FeatureField, Edges: []tileengine.EdgeSegment{tileengine.SouthFull, tileengine.WestSouth, tileengine.EastSouth}, X: 50, Y: 20},
		},
		Count: 30,
	}
	tileengine.RegisterTileCatalog(&tileengine.TileCatalogInfo{ID: "roads-only", Tiles: map[string]tileengine.Tile{"straight": straight}})

	cfg := tileengine.DefaultGameConfig()
	cfg.TileCatalogID = "roads-only"
	rules := tileengine.DefaultScoringRules()
	rules.RoadTile = 2 // roads are worth double in this variant
	cfg.Scoring = &rules

	b, err := tileengine.NewGame("ada", cfg)
	if err != nil {
		panic(err)
	}
	fmt.Println(len(b.DrawPile), "tiles in the bag")
	// Output: 30 tiles in the bag
}
