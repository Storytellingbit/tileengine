// Command random plays a whole game of random legal moves on the starter
// tiles and prints the finished board and the scores.
//
//	go run ./examples/random -players 3 -seed 7
//	go run ./examples/random -players 3 -seed 7 -expansions river
package main

import (
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strings"

	"github.com/lukio3/tileengine"
)

func main() {
	players := flag.Int("players", 2, "number of players (2-5)")
	seed := flag.Int64("seed", 1, "random seed")
	expansions := flag.String("expansions", "", "comma-separated expansions to switch on, from: "+strings.Join(tileengine.GetAllExpansionIDs(), ", "))
	flag.Parse()

	names := []string{"Ada", "Grace", "Alan", "Hedy", "Katherine"}
	if *players < 2 || *players > len(names) {
		fmt.Fprintln(os.Stderr, "players must be 2-5")
		os.Exit(2)
	}

	rng := rand.New(rand.NewSource(*seed))
	cfg := tileengine.DefaultGameConfig()
	if *expansions != "" {
		for _, id := range strings.Split(*expansions, ",") {
			e, err := tileengine.GetExpansion(strings.TrimSpace(id))
			must(err)
			cfg.Expansions = append(cfg.Expansions, e.Ref())
		}
	}
	b, err := tileengine.NewGame("p0", cfg)
	must(err)
	b.SetRNG(rand.New(rand.NewSource(*seed)))
	for i := 0; i < *players; i++ {
		must(b.AddPlayer(fmt.Sprintf("p%d", i), names[i]))
	}
	must(b.StartGame())

	for b.State == tileengine.GameStatePlaying {
		pid := b.Turn.PlayerID
		held := b.Players[pid].TileRack[0].ID
		options := b.GetValidPlacementsForPlayer()[held]
		if len(options) == 0 {
			_, err := b.DiscardUnplayableTile(pid, held) // fits nowhere: swap it, or pass if the bag is empty
			must(err)
			continue
		}
		spot := options[rng.Intn(len(options))]
		must(b.PlaceTileByID(pid, spot.Coord, held, spot.Rotations[rng.Intn(len(spot.Rotations))]))

		if zones := b.GetValidMeeplePlacementsForPlayer(); len(zones) > 0 && rng.Float64() < 0.35 {
			must(b.PlaceMeeple(spot.Coord, zones[rng.Intn(len(zones))], pid))
		}
		_, _, err := b.EndTurn()
		must(err)
	}

	printBoard(b)
	printScores(b)
}

// printBoard draws one character per tile: M monastery, C city, ~ river,
// + road, . field.
func printBoard(b *tileengine.GameBoard) {
	minX, maxX, minY, maxY := 0, 0, 0, 0
	at := map[tileengine.Coord]tileengine.Tile{}
	for _, p := range b.Tiles {
		at[p.Coord] = p.Tile
		minX, maxX = min(minX, p.Coord.X), max(maxX, p.Coord.X)
		minY, maxY = min(minY, p.Coord.Y), max(maxY, p.Coord.Y)
	}
	for y := maxY; y >= minY; y-- { // north at the top
		var row strings.Builder
		for x := minX; x <= maxX; x++ {
			t, ok := at[tileengine.Coord{X: x, Y: y}]
			row.WriteString(symbol(t, ok))
		}
		fmt.Println(row.String())
	}
	fmt.Println()
}

func symbol(t tileengine.Tile, ok bool) string {
	if !ok {
		return " "
	}
	has := map[tileengine.Feature]bool{}
	for _, z := range t.Zones {
		has[z.Type] = true
	}
	switch {
	case has[tileengine.FeatureMonastery]:
		return "M"
	case has[tileengine.FeatureCity]:
		return "C"
	case has[tileengine.FeatureRiver]:
		return "~"
	case has[tileengine.FeatureRoad]:
		return "+"
	}
	return "."
}

func printScores(b *tileengine.GameBoard) {
	ids := append([]string(nil), b.Order...)
	sort.Slice(ids, func(i, j int) bool { return b.Players[ids[i]].TotalScore > b.Players[ids[j]].TotalScore })
	for _, id := range ids {
		p := b.Players[id]
		fmt.Printf("%-10s %3d  (%d during play)\n", p.Name, p.TotalScore, p.InGameScore)
	}
	var winners []string
	for _, id := range b.Winners {
		winners = append(winners, b.Players[id].Name)
	}
	fmt.Println("\nWinner:", strings.Join(winners, " & "))
}

func must(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
