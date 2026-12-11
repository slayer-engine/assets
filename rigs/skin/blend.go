package skin

import (
	"cmp"
	"math"
	"slices"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// blend is two binding rules joined by a share.
type blend struct {
	body, part Rule
	share      Share
}

// Blend joins two binding rules: a point is held by part as far as
// share says and by body for the rest. Each rule's weights are made to
// sum to one first, so the point lands where blending the two posed
// points would put it.
//
// A bone both rules hold is held once, its weights summed. A share
// outside zero to one is held to it.
func Blend(body, part Rule, share Share) Rule {
	return blend{body: body, part: part, share: share}.weigh
}

// weigh is the blend's binding rule.
func (joined blend) weigh(rest maths.Vec) []skeleton.Influence {
	amount := within(joined.share(rest))
	switch amount {
	case none:
		return joined.body(rest)
	case whole:
		return joined.part(rest)
	}
	hold := scaled(joined.body(rest), whole-amount)
	part := scaled(joined.part(rest), amount)
	return merged(hold, part)
}

// merged is two holds as one: each bone once, its weights summed, the
// bones in the skeleton's own order. Neither hold is changed.
func merged(hold, part []skeleton.Influence) []skeleton.Influence {
	out := make([]skeleton.Influence, 0, len(hold)+len(part))
	for _, each := range slices.Concat(hold, part) {
		at := slices.IndexFunc(out, func(held skeleton.Influence) bool {
			return held.Bone() == each.Bone()
		})
		if at < 0 {
			out = append(out, each)
			continue
		}
		weight := out[at].Weight() + each.Weight()
		out[at] = skeleton.NewInfluence(each.Bone(), weight)
	}
	slices.SortStableFunc(out, func(one, other skeleton.Influence) int {
		return cmp.Compare(one.Bone(), other.Bone())
	})
	return out
}

// within is share held to zero to one.
func within(share float64) float64 {
	return math.Max(none, math.Min(whole, share))
}

// scaled is hold with its weights summing to amount. A hold of no
// weight is left with none, for BindSkin to refuse.
func scaled(hold []skeleton.Influence, amount float64) []skeleton.Influence {
	total := none
	for _, each := range hold {
		total += each.Weight()
	}
	if total == none {
		return hold
	}
	out := make([]skeleton.Influence, len(hold))
	for i, each := range hold {
		weight := each.Weight() * amount / total
		out[i] = skeleton.NewInfluence(each.Bone(), weight)
	}
	return out
}

// near is a share by distance from a line, whole within inner metres of
// it and none from outer.
type near struct {
	line         []maths.Vec
	inner, outer float64
}

// Near is a share by distance from a line of points, as a limb bone's
// middle: one within inner metres of it, zero from outer, eased between.
// A line of one point is that point; a line of none holds nothing.
func Near(line []maths.Vec, inner, outer float64) Share {
	return near{line: line, inner: inner, outer: outer}.share
}

// share is how far rest belongs to the limb along the line.
func (limb near) share(rest maths.Vec) float64 {
	_, distance := nearestOnLine(rest, limb.line)
	return whole - maths.Smooth(limb.inner, limb.outer, distance)
}

// nearestOnLine is where a line of points comes nearest point: how far
// along the line from its first point, and how far from point. A line
// of no points is endlessly far.
func nearestOnLine(point maths.Vec, line []maths.Vec) (along,
	distance float64,
) {
	distance, walked, start := math.Inf(1), none, point
	for at, end := range line {
		if at == 0 {
			start = end
		}
		axis := end.Sub(start)
		share := footShare(point.Sub(start), axis)
		foot := start.Add(axis.Scale(share))
		if far := point.Sub(foot).Len(); far < distance {
			distance, along = far, walked+share*axis.Len()
		}
		walked, start = walked+axis.Len(), end
	}
	return along, distance
}

// footShare is how far along axis the foot of offset lies, held to the
// axis; an axis of no length has its foot at its start.
func footShare(offset, axis maths.Vec) float64 {
	length := axis.Dot(axis)
	if length == none {
		return none
	}
	return within(offset.Dot(axis) / length)
}
