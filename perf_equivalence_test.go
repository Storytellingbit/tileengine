package tileengine

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/assert"
)

// The fast edge check (sideProfile) must agree with the original map-based
// check (SegmentsOnDirection + segmentMapsMatch) for every pair of starter
// tiles, in every rotation, on every side.
func TestSideProfileMatchesSegmentMaps(t *testing.T) {
	cat := StarterCatalog()
	ids := make([]string, 0, len(cat))
	for id := range cat {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var tiles []Tile
	for _, id := range ids {
		for _, r := range []int{0, 90, 180, 270} {
			tiles = append(tiles, cat[id].Rotated(r))
		}
	}
	checked := 0
	for _, a := range tiles {
		for _, b := range tiles {
			for _, dir := range sides {
				want := segmentMapsMatch(a.SegmentsOnDirection(dir), b.SegmentsOnDirection(Opposite[dir]))
				got := a.sideProfile(dir) == b.sideProfile(Opposite[dir])
				if !assert.Equal(t, want, got, "%s r%d vs %s r%d on %s", a.ID, a.Rotation, b.ID, b.Rotation, dir) {
					return
				}
				assert.Equal(t, a.sideProfile(dir), a.sideProfiles()[sideIndex(dir)])
				checked++
			}
		}
	}
	assert.Equal(t, 96*96*4, checked)
}

func TestFastLookupsMatchMaps(t *testing.T) {
	for seg, opp := range OppositeSegments {
		assert.Equal(t, opp, opposite(seg))
		assert.Equal(t, edgeSegmentToDirection[seg], seg.BaseDirection())
	}
	c := Coord{X: 3, Y: -2}
	for d, n := range c.Neighbors() {
		assert.Equal(t, n, c.neighbor(d))
		assert.Equal(t, Opposite[d], oppositeSide(d))
	}
	assert.Equal(t, "3,-2", CoordKey(c))
	assert.Equal(t, "1@3,-2", zoneKey(c, 1))
}
