// Package members tells the members of a group what to do: the voxels of
// a voxel cloud, the fish of a school. A group is carried as a whole
// first, by a skeleton or a school's path; then its members are given a
// motion of their own on top of that, all at once each moment.
//
// A member's place at a moment is a voxel.Pose, an offset from its place
// at rest and a turn about its own middle, so a voxel, a fish and a whole
// body are driven by the same means.
package members

import (
	"errors"
	"fmt"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/noise"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// ErrUntold is a motion made without what it needs to tell its members
// anything.
var ErrUntold = errors.New("members: a motion needs its amounts")

// driftLattice is where a member's drift is read off the noise between
// members: half a lattice step from each whole number, where gradient
// noise is not held at nought. Defined by the noise's lattice.
const driftLattice = .5

// Member is one addressable member of a group: its place among the
// members, where it stands at rest in the group's own space, and where
// the carrying has put it at this moment.
type Member struct {
	index int
	rest  maths.Vec
	posed maths.Vec
}

// New is the member at place index among its group, standing at rest
// from the group's middle, so its rest is also its way out from the
// whole. Until it is carried anywhere, it is posed where it rests.
func New(index int, rest maths.Vec) Member {
	return Member{index: index, rest: rest, posed: rest}
}

// NewPosed is the member at place index, at rest from the group's middle
// and posed where the carrying has put it, in the same space as its rest.
func NewPosed(index int, rest, posed maths.Vec) Member {
	return Member{index: index, rest: rest, posed: posed}
}

// Posed is where the carrying has put the member at this moment, from
// the group's middle as its rest is: where the skeleton put it, before
// any motion of its own.
func (member Member) Posed() maths.Vec { return member.posed }

// Index is the member's place among its group.
func (member Member) Index() int { return member.index }

// Rest is where the member stands at rest, from the group's middle.
func (member Member) Rest() maths.Vec { return member.rest }

// Hold is how much a member still follows the carrying at a moment: a
// share from one, wholly on the skeleton, to nought, on its own motion
// only. A cloud that comes loose and still moves with the body holds
// somewhere between.
//
// It is a function of the member and the moment, so a voxel, a fish and
// a whole body are held by the same means.
type Hold func(member Member, at time.Duration) float64

// Motion is what a group's members do of their own at a moment, on top
// of where the group carries them: given every member, each with its
// rest and where the carrying posed it, and the poses the carrying left
// them, it changes those poses in place.
//
// It is asked once a moment for the whole group, so it may look at
// neighbours; one that keeps state between moments holds it itself.
type Motion func(group []Member, poses []voxel.Pose, at time.Duration)

// exploding is an explode's amount at each moment.
type exploding struct {
	amount func(at time.Duration) float64
}

// drifting is a drift's seed, its reach at each moment, and its pace.
type drifting struct {
	seed  uint64
	reach func(at time.Duration) float64
	pace  time.Duration
}

// together is motions told in turn.
type together []Motion

// Explode sends each member out from the posed group's middle, the mean
// of where the carrying put its members, along the way each stands from
// it now, by amount at each moment times its own distance from the
// middle: at nought it stays, at one it stands twice as far out.
//
// A body turned upright opens upward and outward from where it stands,
// not along its rest.
//
// An amount that rises and falls opens the group into a voxel cloud and
// brings it home. It refuses no amount.
func Explode(amount func(at time.Duration) float64) (Motion, error) {
	if amount == nil {
		return nil, fmt.Errorf("%w: an explode has no amount",
			ErrUntold)
	}
	return exploding{amount: amount}.tell, nil
}

// Drift moves each member about where it is, smoothly and each its own
// way, as the voxels of a cloud wander: along each axis by gradient
// noise of the time in paces, at most about reach at that moment.
//
// Reach is in the group's lengths; a reach of nought is still. It
// refuses no reach, and a pace that is not after the start.
func Drift(seed uint64, reach func(at time.Duration) float64,
	pace time.Duration,
) (Motion, error) {
	if reach == nil || !after(pace) {
		return nil, fmt.Errorf("%w: a drift needs a reach and a pace",
			ErrUntold)
	}
	return drifting{seed: seed, reach: reach, pace: pace}.tell, nil
}

// Together is each motion in turn, the first nearest the carrying: an
// explode then a drift is a cloud that opens and wanders.
func Together(motions ...Motion) Motion {
	return together(motions).tell
}

// after is whether a span of time ends after it starts.
func after(span time.Duration) bool { return span > time.Duration(nought) }

// nought is the start of time, and no span at all; defined.
const nought = 0

// tell sends each member out from the posed middle, along the way it is
// posed from it, by the moment's amount.
func (explode exploding) tell(group []Member, poses []voxel.Pose,
	at time.Duration,
) {
	share, middle := explode.amount(at), posedMiddle(group)
	for i, member := range group {
		out := member.posed.Sub(middle).Scale(share)
		poses[i].Offset = poses[i].Offset.Add(out)
	}
}

// posedMiddle is the mean of where the carrying put the members; of no
// members it is nowhere in particular, the origin.
func posedMiddle(group []Member) maths.Vec {
	sum := maths.Vec{}
	for _, member := range group {
		sum = sum.Add(member.posed)
	}
	if len(group) == 0 {
		return sum
	}
	return sum.Scale(1 / float64(len(group)))
}

// tell moves each member by its own wandering at the moment's reach.
func (drift drifting) tell(group []Member, poses []voxel.Pose,
	at time.Duration,
) {
	far, when := drift.reach(at), at.Seconds()/drift.pace.Seconds()
	for i, member := range group {
		wander := wandering(drift.seed, when, member.index).Scale(far)
		poses[i].Offset = poses[i].Offset.Add(wander)
	}
}

// tell tells each motion in turn.
func (motions together) tell(group []Member, poses []voxel.Pose,
	at time.Duration,
) {
	for _, each := range motions {
		each(group, poses, at)
	}
}

// wandering is one member's drift at a moment in paces: the noise read
// at the moment, the member and the lattice's half step, taken in three
// orders, one for each axis, so the axes and members wander apart.
func wandering(seed uint64, when float64, index int) maths.Vec {
	along := float64(index) + driftLattice
	return maths.V(noise.Gradient(seed, when, along, driftLattice),
		noise.Gradient(seed, along, when, driftLattice),
		noise.Gradient(seed, driftLattice, along, when))
}
