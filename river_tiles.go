package tileengine

// The river expansion's 12 tiles: a spring, a lake and 10 river tiles, one
// of each. Every river tile is drawn with the river at the middle of its
// sides. The mix and each tile's sides match a physical River set (two
// straights, two plain bends, a straight between two cities, a bend beside
// a corner city, a city whose road crosses the river, a monastery whose road
// crosses the river, a bend beside a road bend, and a road bridge).
var riverTiles = map[string]Tile{
	// The spring: the river starts in the middle and flows out east.
	riverSpringID: {
		ID:    riverSpringID,
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{EastMid}, X: 70, Y: 50},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, WestFull, SouthFull, EastNorth, EastSouth}, X: 30, Y: 50},
		},
	},
	// The lake: the river flows in from the west and ends.
	riverLakeID: {
		ID:    riverLakeID,
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid}, X: 30, Y: 50},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestNorth, WestSouth}, X: 75, Y: 50},
		},
	},
	// Two straight river tiles.
	"river-01": riverStraight("river-01"),
	"river-02": riverStraight("river-02"),
	// Two plain bends.
	"river-03": riverBend("river-03"),
	"river-04": riverBend("river-04"),
	// A straight river between two cities.
	"river-05": {
		ID:    "river-05",
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 50, Y: 90},
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}, X: 50, Y: 10},
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, EastMid}, X: 50, Y: 50},
			{Type: FeatureField, Edges: []EdgeSegment{WestNorth, EastNorth}, X: 50, Y: 68},
			{Type: FeatureField, Edges: []EdgeSegment{WestSouth, EastSouth}, X: 50, Y: 32},
		},
	},
	// A bend with a city in the opposite corner.
	"river-06": {
		ID:    "river-06",
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, EastFull}, X: 75, Y: 75},
			{Type: FeatureRiver, Edges: []EdgeSegment{SouthMid, WestMid}, X: 35, Y: 35},
			{Type: FeatureField, Edges: []EdgeSegment{WestSouth, SouthWest}, X: 12, Y: 12},
			{Type: FeatureField, Edges: []EdgeSegment{WestNorth, SouthEast}, X: 50, Y: 50},
		},
	},
	// A city on one bank, its road crossing the river on a bridge.
	"river-07": {
		ID:    "river-07",
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 50, Y: 90},
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, EastMid}, X: 80, Y: 50},
			{Type: FeatureRoad, Edges: []EdgeSegment{SouthMid}, X: 45, Y: 30},
			{Type: FeatureField, Edges: []EdgeSegment{WestNorth}, X: 15, Y: 65},
			{Type: FeatureField, Edges: []EdgeSegment{EastNorth}, X: 85, Y: 70},
			{Type: FeatureField, Edges: []EdgeSegment{WestSouth, SouthWest}, X: 15, Y: 20},
			{Type: FeatureField, Edges: []EdgeSegment{SouthEast, EastSouth}, X: 80, Y: 15},
		},
	},
	// A monastery on one bank, its road crossing the river on a bridge.
	"river-08": {
		ID:    "river-08",
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureMonastery, Edges: []EdgeSegment{}, Center: true, X: 50, Y: 70},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, WestNorth, EastNorth}, X: 15, Y: 85},
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, EastMid}, X: 80, Y: 45},
			{Type: FeatureRoad, Edges: []EdgeSegment{SouthMid}, X: 45, Y: 20},
			{Type: FeatureField, Edges: []EdgeSegment{WestSouth, SouthWest}, X: 15, Y: 20},
			{Type: FeatureField, Edges: []EdgeSegment{SouthEast, EastSouth}, X: 85, Y: 20},
		},
	},
	// A river bend with a road bend in the other corner.
	"river-09": {
		ID:    "river-09",
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, SouthMid}, X: 35, Y: 35},
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthMid, EastMid}, X: 65, Y: 65},
			{Type: FeatureField, Edges: []EdgeSegment{NorthEast, EastNorth}, X: 85, Y: 85},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, WestNorth, EastSouth, SouthEast}, X: 50, Y: 50},
			{Type: FeatureField, Edges: []EdgeSegment{WestSouth, SouthWest}, X: 12, Y: 12},
		},
	},
	// A road crossing the river on a bridge.
	"river-10": {
		ID:    "river-10",
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, EastMid}, X: 25, Y: 50},
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthMid, SouthMid}, X: 50, Y: 70},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, WestNorth}, X: 20, Y: 80},
			{Type: FeatureField, Edges: []EdgeSegment{NorthEast, EastNorth}, X: 80, Y: 80},
			{Type: FeatureField, Edges: []EdgeSegment{EastSouth, SouthEast}, X: 80, Y: 20},
			{Type: FeatureField, Edges: []EdgeSegment{SouthWest, WestSouth}, X: 20, Y: 20},
		},
	},
}

// riverStraight is a river flowing west to east between two fields.
func riverStraight(id string) Tile {
	return Tile{
		ID:    id,
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, EastMid}, X: 50, Y: 50},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, WestNorth, EastNorth}, X: 50, Y: 85},
			{Type: FeatureField, Edges: []EdgeSegment{SouthFull, WestSouth, EastSouth}, X: 50, Y: 15},
		},
	}
}

// riverBend is a river turning from the west side to the south side.
func riverBend(id string) Tile {
	return Tile{
		ID:    id,
		Count: 1,
		Zones: []FeatureZone{
			{Type: FeatureRiver, Edges: []EdgeSegment{WestMid, SouthMid}, X: 35, Y: 35},
			{Type: FeatureField, Edges: []EdgeSegment{WestSouth, SouthWest}, X: 12, Y: 12},
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, WestNorth, SouthEast}, X: 70, Y: 70},
		},
	}
}
