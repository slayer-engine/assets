package skin

import (
	"errors"
	"fmt"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// The ways a rule is refused when it is made. Each is wrapped with what
// was refused, so a caller tests for it with errors.Is. A bone named
// that the skeleton does not have is skeleton.ErrNoBone, wrapped.
var (
	// ErrReach is a reach that is not positive, or too short to join
	// two bones of a column.
	ErrReach = errors.New("skin: reach too short")
	// ErrColumn is a column with no bones in it.
	ErrColumn = errors.New("skin: a column needs bones")
	// ErrFalloff is a column given no falloff.
	ErrFalloff = errors.New("skin: a column needs a falloff")
)

// The ends of a share and of a weight.
const (
	none  = 0. // defined: no share, or no weight
	whole = 1. // defined: all of a share, or a point's whole weight
)

// Rule is a binding rule: how a point at rest is held by bones, a
// weight each, the bones in the skeleton's own order. Weights need not
// sum to one. Every rule this package makes gives every finite point
// at least one positive weight, as BindSkin asks.
type Rule func(rest maths.Vec) []skeleton.Influence

// Share is how far a point at rest belongs to a part rather than to
// the body around it: one on the part, zero off it.
type Share func(rest maths.Vec) float64

// Falloff shapes a hold: given how near a point is to a bone's middle,
// one at the middle and zero a reach away, it is the bone's weight. It
// is positive wherever nearness is.
type Falloff func(nearness float64) float64

// Linear is the weight falling evenly from the middle to the reach, as
// slayer's mammals.AxialHold falls.
func Linear(nearness float64) float64 { return nearness }

// Eased is the weight falling with no corner at the middle or the
// reach, the smooth step. At a reach of one bone, two neighbours'
// weights sum to one, as the mosasaur's carryAxial shares a point.
func Eased(nearness float64) float64 {
	return maths.Smooth(none, whole, nearness)
}

// stiff is a bone that holds every point wholly, by its place in the
// skeleton.
type stiff int

// Stiff is every point held wholly by the bone named name. No skeleton
// is refused as no such bone.
func Stiff(bones *skeleton.Skeleton, name string) (Rule, error) {
	if bones == nil {
		return nil, fmt.Errorf("skin: %w: no skeleton",
			skeleton.ErrNoBone)
	}
	bone, found := bones.Find(name)
	if !found {
		return nil, fmt.Errorf("skin: %w: %s", skeleton.ErrNoBone, name)
	}
	return stiff(bone).weigh, nil
}

// weigh is the stiff bone's binding rule.
func (bone stiff) weigh(maths.Vec) []skeleton.Influence {
	return wholly(int(bone))
}

// wholly is a point held wholly by one bone.
func wholly(bone int) []skeleton.Influence {
	return []skeleton.Influence{skeleton.NewInfluence(bone, whole)}
}

// nearness is holders that hold every point, each more firmly the
// nearer its line.
type nearness []skeleton.Holder

// Nearness is slayer's own weighing as a rule: every holder holds every
// point, more firmly the nearer the holder's line.
func Nearness(holders []skeleton.Holder) Rule {
	return nearness(holders).weigh
}

// weigh is the holders' binding rule.
func (holders nearness) weigh(rest maths.Vec) []skeleton.Influence {
	return skeleton.Nearness(rest, holders)
}
