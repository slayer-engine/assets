package skin

import (
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// How a column holds. Its line runs through the middles of its bones,
// front to back. A point is placed along the column by its Placing:
// by its component along an axis, or where the line comes nearest it.
// So a point deep in the body and the skin over it are held alike.
//
// Before the first middle the first bone holds a point wholly, past the
// last the last bone does, and a column of one bone holds every point.
// Between, each bone holds it by the falloff of how near its middle is,
// out to reach times the bone's length.

// half is the share of the way from a bone's head to its middle.
// Defined.
const half = .5

// station is one bone of a column: its place in the skeleton, how far
// along the column its middle lies, and its length.
type station struct {
	bone   int
	along  float64
	length float64
}

// column is a spine's stations, the line through their middles, the
// reach in bone lengths, the falloff, the placing, and the placing's
// axis turned to run front to back.
type column struct {
	stations []station
	line     []maths.Vec
	reach    float64
	falloff  Falloff
	placing  Placing
	forward  maths.Vec
}

// Spine holds points by the column of bones named names, front to back,
// each out to reach of its own lengths along the column, shaped by
// falloff, a point placed as placing says. Each pair of neighbours
// must reach far enough between them that no point is held by neither.
//
// By an axis, a bone's length is its run along the axis, and a column
// held so with a linear falloff holds a point as mammals.AxialHold does.
//
// No skeleton is refused as no such bone, and a placing not said, or
// bones that do not run along its axis, as ErrPlacing.
func Spine(bones *skeleton.Skeleton, names []string, reach float64,
	falloff Falloff, placing Placing,
) (Rule, error) {
	if bones == nil {
		return nil, fmt.Errorf("skin: %w: no skeleton",
			skeleton.ErrNoBone)
	}
	if len(names) == 0 {
		return nil, ErrColumn
	}
	if falloff == nil {
		return nil, ErrFalloff
	}
	if !(reach > none) || math.IsInf(reach, 1) {
		return nil, fmt.Errorf("%w: %v", ErrReach, reach)
	}
	placing, err := placing.said()
	if err != nil {
		return nil, err
	}
	held := column{reach: reach, falloff: falloff, placing: placing,
		forward: placing.axis}
	for _, name := range names {
		if err := held.add(bones, name); err != nil {
			return nil, err
		}
	}
	return held.weigh, nil
}

// add lays the bone named name next along the column, if it and the
// bone before reach across the gap between their middles.
func (held *column) add(bones *skeleton.Skeleton, name string) error {
	at, found := bones.Find(name)
	if !found {
		return fmt.Errorf("skin: %w: %s", skeleton.ErrNoBone, name)
	}
	bone := bones.Bone(at)
	middle := bone.Head().Add(bone.Tail()).Scale(half)
	length, along := held.placing.span(bone), none
	if length == none {
		return fmt.Errorf("%w: %s runs not at all along %v", ErrPlacing,
			name, held.placing.axis)
	}
	if count := len(held.line); count > 0 {
		before := held.stations[count-1]
		gap := held.step(middle)
		if gap < none {
			return fmt.Errorf("%w: %s doubles back along %v",
				ErrPlacing, name, held.placing.axis)
		}
		if gap >= held.reach*(before.length+length) {
			previous := bones.Bone(before.bone).Name()
			return fmt.Errorf("%w: %v joins no point"+
				" between %s and %s", ErrReach, held.reach,
				previous, name)
		}
		along = before.along + gap
	}
	held.line = append(held.line, middle)
	held.stations = append(held.stations,
		station{bone: at, along: along, length: length})
	return nil
}

// step is how far on from the column's last middle the middle of the
// next bone lies. With the second bone, a column held by an axis turns
// the axis to run the way the column goes.
func (held *column) step(middle maths.Vec) float64 {
	last := held.line[len(held.line)-1]
	if len(held.line) == 1 && held.placing.gap(last, middle,
		held.forward) < none {
		held.forward = held.forward.Scale(-whole)
	}
	return held.placing.gap(last, middle, held.forward)
}

// weigh is the column's binding rule.
func (held column) weigh(rest maths.Vec) []skeleton.Influence {
	first := held.stations[0]
	last := held.stations[len(held.stations)-1]
	along := held.locate(rest)
	switch {
	case along <= first.along:
		return wholly(first.bone)
	case along >= last.along:
		return wholly(last.bone)
	}
	hold := []skeleton.Influence{}
	for _, each := range held.stations {
		far := math.Abs(along-each.along) / (held.reach * each.length)
		if far < whole {
			weight := held.falloff(whole - far)
			influence := skeleton.NewInfluence(each.bone, weight)
			hold = append(hold, influence)
		}
	}
	return hold
}
