package tileengine

import (
	"fmt"
)

// The river expansion: a river of 12 tiles that is laid before any other
// tile. It follows the classic single-river rules.
//
//   - Setup: the spring goes down at (0,0) before the first turn, flowing
//     east. The other river tiles go on top of the draw pile, in the order
//     the shuffle left them, with the lake last.
//   - Placement: a river tile must continue the river, at its open end. A
//     bend may not turn the same way (left or right) as the previous bend
//     on the river, even with straight tiles between them; this stops the
//     river turning back on itself. No other tile may be placed while a
//     river tile is still in the pile or in a rack.
//   - A river tile that fits nowhere is discarded and replaced by the next
//     tile, as for any tile (DiscardUnplayableTile).
//   - Meeples may go on a river tile's roads, cities, monastery and fields,
//     never on the river itself, and the river scores nothing. Placing the
//     lake is a normal turn.
//
// The expansion works with a TileLookahead of 1 only: with more tiles in
// hand, a player could hold the lake while the river is unfinished, so
// NewGame refuses it.
const (
	RiverExpansionID = "river"
	RiverVersion     = 1

	riverSpringID = "river-spring"
	riverLakeID   = "river-lake"
)

// RiverExpansion returns the river expansion, as registered under
// RiverExpansionID. Switch it on with
//
//	cfg.Expansions = append(cfg.Expansions, tileengine.RiverExpansion().Ref())
func RiverExpansion() *Expansion {
	return riverExpansion
}

var riverExpansion = &Expansion{
	ID:               RiverExpansionID,
	Version:          RiverVersion,
	Tiles:            riverTiles,
	MaxTileLookahead: 1,
	Rules: ExpansionRules{
		Deal:     riverDeal,
		CanPlace: riverCanPlace,
	},
}

func init() {
	RegisterExpansion(riverExpansion)
}

// riverZone returns the index of the tile's river zone, or -1 if it has none.
func riverZone(t Tile) int {
	for i, z := range t.Zones {
		if z.Type == FeatureRiver {
			return i
		}
	}
	return -1
}

// riverDeal puts the spring down and the other river tiles on top of the
// pile, keeping the order the shuffle gave them, with the lake last.
func riverDeal(gb *GameBoard) error {
	var middle, lake, rest []string
	for _, id := range gb.DrawPile {
		switch {
		case id == riverSpringID:
			// placed below
		case id == riverLakeID:
			lake = append(lake, id)
		case riverTileKey(id):
			middle = append(middle, id)
		default:
			rest = append(rest, id)
		}
	}
	if err := gb.PlaceStartTile(Coord{0, 0}, riverSpringID, 0); err != nil {
		return fmt.Errorf("river: can't place the spring: %v", err)
	}
	pile := make([]string, 0, len(middle)+len(lake)+len(rest))
	pile = append(pile, middle...)
	pile = append(pile, lake...)
	gb.DrawPile = append(pile, rest...)
	return nil
}

func riverTileKey(id string) bool {
	_, ok := riverTiles[id]
	return ok
}

// riverWaiting reports whether a river tile is still in a rack or the pile.
func riverWaiting(gb *GameBoard) bool {
	for _, p := range gb.Players {
		for _, t := range p.TileRack {
			if riverZone(t) >= 0 {
				return true
			}
		}
	}
	for _, id := range gb.DrawPile {
		if riverTileKey(id) {
			return true
		}
	}
	return false
}

// riverEnd is a place where the river leaves a tile with no tile beyond it.
type riverEnd struct {
	at      Coord     // the empty square the river flows into
	heading Direction // the way the river flows into it
}

// openRiverEnds lists the river's open ends, in tile placement order. The
// single river has one until the lake closes it; a list leaves room for a
// river that forks.
func openRiverEnds(gb *GameBoard) []riverEnd {
	var ends []riverEnd
	for _, placed := range gb.Tiles {
		zi := riverZone(placed.Tile)
		if zi < 0 {
			continue
		}
		for _, seg := range placed.Tile.Zones[zi].Edges {
			d := seg.BaseDirection()
			next := placed.Coord.neighbor(d)
			if _, taken := gb.tileMap[next]; !taken {
				ends = append(ends, riverEnd{at: next, heading: d})
			}
		}
	}
	return ends
}

type turn int

const (
	straight turn = iota
	turnLeft
	turnRight
)

func (t turn) String() string {
	switch t {
	case turnLeft:
		return "left"
	case turnRight:
		return "right"
	}
	return "straight"
}

// clockwise is the side 90 degrees clockwise from d.
func clockwise(d Direction) Direction {
	switch d {
	case North:
		return East
	case East:
		return South
	case South:
		return West
	}
	return North
}

// turnOf is the turn a river makes when it flows in heading `in` and leaves
// the tile through side `out`.
func turnOf(in, out Direction) turn {
	switch out {
	case clockwise(in):
		return turnRight
	case oppositeSide(clockwise(in)):
		return turnLeft
	}
	return straight
}

// riverExit is the side a river zone leaves by when it is entered from
// side `from`, and whether it has one (a lake has none).
func riverExit(zone FeatureZone, from Direction) (Direction, bool) {
	for _, seg := range zone.Edges {
		if d := seg.BaseDirection(); d != from {
			return d, true
		}
	}
	return "", false
}

// lastRiverBend follows the river from its source, the first river tile
// placed, and returns the way its most recent bend turned (straight if it
// has none yet).
func lastRiverBend(gb *GameBoard) turn {
	last := straight
	var at Coord
	var heading Direction
	found := false
	for _, placed := range gb.Tiles {
		if zi := riverZone(placed.Tile); zi >= 0 && len(placed.Tile.Zones[zi].Edges) == 1 {
			at, heading, found = placed.Coord, placed.Tile.Zones[zi].Edges[0].BaseDirection(), true
			break
		}
	}
	for steps := 0; found && steps <= len(gb.Tiles); steps++ {
		at = at.neighbor(heading)
		placed, ok := gb.tileMap[at]
		if !ok {
			break
		}
		zi := riverZone(placed.Tile)
		if zi < 0 {
			break
		}
		out, ok := riverExit(placed.Tile.Zones[zi], oppositeSide(heading))
		if !ok {
			break // the lake
		}
		if t := turnOf(heading, out); t != straight {
			last = t
		}
		heading = out
	}
	return last
}

// riverCanPlace is the river's placement rule. It reads the board only.
func riverCanPlace(gb *GameBoard, coord Coord, tile Tile) error {
	zi := riverZone(tile)
	if zi < 0 {
		if riverWaiting(gb) {
			return fmt.Errorf("the river must be finished before other tiles are placed")
		}
		return nil
	}
	for _, end := range openRiverEnds(gb) {
		if end.at != coord {
			continue
		}
		from := oppositeSide(end.heading)
		zone := tile.Zones[zi]
		enters := false
		for _, seg := range zone.Edges {
			if seg.BaseDirection() == from {
				enters = true
			}
		}
		if !enters {
			continue
		}
		out, ok := riverExit(zone, from)
		if !ok {
			return nil // the lake closes the river
		}
		t := turnOf(end.heading, out)
		if t != straight && t == lastRiverBend(gb) {
			return fmt.Errorf("the river can't bend %s twice in a row", t)
		}
		return nil
	}
	return fmt.Errorf("a river tile must continue the river from its open end")
}
