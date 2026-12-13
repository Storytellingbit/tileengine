package tileengine

// meepleBugTestCatalog contains legacy tile-1..tile-14 definitions for TestMeepleFieldBug.
// This reproduces the exact board state from the original bug report.
// Kept in-game package to avoid import cycle (testdata imports game).
var meepleBugTestCatalog = map[string]Tile{
	"tile-1": {
		ID: "tile-1",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, WestFull}, X: 40.0, Y: 65.0},
			{Type: FeatureField, Edges: []EdgeSegment{EastFull, SouthFull}, X: 80.0, Y: 30.0},
		},
	},
	"tile-2": {
		ID: "tile-2",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}, X: 50.0, Y: 50.0},
		},
	},
	"tile-3": {
		ID: "tile-3",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 50.0, Y: 80.0},
			{Type: FeatureField, Edges: []EdgeSegment{EastFull, SouthFull, WestFull}, X: 50.0, Y: 30.0},
		},
	},
	"tile-4": {
		ID: "tile-4",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 50.0, Y: 90.0},
			{Type: FeatureCity, Edges: []EdgeSegment{SouthFull}, X: 50.0, Y: 10.0},
			{Type: FeatureField, Edges: []EdgeSegment{EastFull, WestFull}, X: 50.0, Y: 50.0},
		},
	},
	"tile-5": {
		ID: "tile-5",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, EastFull, SouthFull, WestFull}, X: 50.0, Y: 50.0},
		},
	},
	"tile-6": {
		ID: "tile-6",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 50.0, Y: 85.0},
			{Type: FeatureRoad, Edges: []EdgeSegment{EastMid}, X: 50.0, Y: 28.0},
			{Type: FeatureField, Edges: []EdgeSegment{WestFull, SouthFull, EastSouth}, X: 80.0, Y: 15.0},
			{Type: FeatureField, Edges: []EdgeSegment{EastNorth}, X: 88.0, Y: 65.0},
		},
	},
	"tile-7": {
		ID: "tile-7",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthMid, WestMid}, X: 31.0, Y: 68.0},
			{Type: FeatureRoad, Edges: []EdgeSegment{EastMid, SouthMid}, X: 72.0, Y: 51.0},
			{Type: FeatureField, Edges: []EdgeSegment{NorthEast, EastNorth, SouthWest, WestSouth}, X: 66.0, Y: 71.0},
			{Type: FeatureField, Edges: []EdgeSegment{EastSouth, SouthEast}, X: 71.0, Y: 23.0},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, WestNorth}, X: 17.0, Y: 85.0},
		},
	},
	"tile-8": {
		ID: "tile-8",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 50.0, Y: 85.0},
			{Type: FeatureRoad, Edges: []EdgeSegment{SouthMid}, X: 49.0, Y: 28.0},
			{Type: FeatureField, Edges: []EdgeSegment{WestFull, SouthWest}, X: 20.0, Y: 38.0},
			{Type: FeatureField, Edges: []EdgeSegment{EastFull, SouthEast}, X: 80.0, Y: 45.0},
		},
	},
	"tile-9": {
		ID: "tile-9",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{NorthFull, EastFull, SouthEast, WestNorth}, X: 61.0, Y: 59.0},
			{Type: FeatureRoad, Edges: []EdgeSegment{WestMid, SouthMid}, X: 36.0, Y: 35.0},
			{Type: FeatureField, Edges: []EdgeSegment{SouthWest, WestSouth}, X: 19.0, Y: 21.0},
		},
	},
	"tile-10": {
		ID: "tile-10",
		Zones: []FeatureZone{
			{Type: FeatureRoad, Edges: []EdgeSegment{NorthMid, SouthMid}, X: 56.0, Y: 50.0},
			{Type: FeatureField, Edges: []EdgeSegment{EastFull, NorthEast, SouthEast}, X: 81.0, Y: 50.0},
			{Type: FeatureField, Edges: []EdgeSegment{NorthWest, SouthWest, WestFull}, X: 27.0, Y: 50.0},
		},
	},
	"tile-11": {
		ID: "tile-11",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{SouthFull}, X: 47.0, Y: 10.0},
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, NorthFull, WestFull}, X: 50.0, Y: 59.0},
		},
	},
	"tile-12": {
		ID: "tile-12",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{SouthFull}, X: 45.0, Y: 29.0},
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, EastFull}, X: 74.0, Y: 74.0},
			{Type: FeatureCity, Edges: []EdgeSegment{WestFull}, X: 7.0, Y: 53.0},
		},
	},
	"tile-13": {
		ID: "tile-13",
		Zones: []FeatureZone{
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull}, X: 48.0, Y: 84.0},
			{Type: FeatureField, Edges: []EdgeSegment{SouthFull, EastSouth, WestSouth}, X: 36.0, Y: 18.0},
			{Type: FeatureRoad, Edges: []EdgeSegment{EastMid, WestMid}, X: 51.0, Y: 38.0},
			{Type: FeatureField, Edges: []EdgeSegment{EastNorth, WestNorth}, X: 49.0, Y: 57.0},
		},
	},
	"tile-14": {
		ID: "tile-14",
		Zones: []FeatureZone{
			{Type: FeatureField, Edges: []EdgeSegment{}, Center: true, X: 50.0, Y: 50.0},
			{Type: FeatureCity, Edges: []EdgeSegment{NorthFull, WestFull}, X: 19.0, Y: 81.0},
			{Type: FeatureCity, Edges: []EdgeSegment{EastFull, SouthFull}, X: 83.0, Y: 19.0},
		},
	},
}
