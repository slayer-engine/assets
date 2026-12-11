// Package voxels binds a voxset to a skeleton: any rigged body cast once
// at rest into a bound voxset, the middle of each voxel bound to the
// bones by a binding rule as the skin's points are.
//
// Posed, each voxel stands where the skeleton carries its middle and
// turns as its heaviest bone turns, so a picture can cut between the
// skin and the voxset without the body moving.
//
// The voxels are members (package members), addressable as the fish of
// a school are: on top of the skeleton's carrying, a motion of their own
// can open them into a voxel cloud and bring them home. All of it is
// worked out once a moment for the whole body, not once a voxel.
package voxels

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"sync"
	"time"

	"github.com/slayer-engine/assets/rigs/members"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// ErrUnbound is a binding asked for without a skeleton or a rule.
var ErrUnbound = errors.New("voxels: a binding needs a skeleton and a rule")

// stillness is how near home, in voxels, a voxel may be posed and still
// count as home: a billionth, far below anything a picture shows and far
// above the rounding left when bones that do not move carry a point.
// Chosen, so that a body at rest is traced as its grid.
const stillness = 1e-9

// half is how far a voxel's middle is from its low corner, in voxels;
// defined by the voxel being one across.
const half = .5

// Bound is a bound voxset: a body cast at rest into a grid, each filled
// voxel a member whose middle is bound to the skeleton.
type Bound struct {
	grid    *voxel.Grid
	middle  maths.Vec
	skin    *skeleton.Skin
	rooted  *skeleton.Skeleton
	group   []members.Member
	rest    []maths.Vec
	carrier []int
	bones   []string
	place   []int
	wide    int
	deep    int
}

// posing is one bound voxset being posed: where its pose comes from, the
// members' own motion, and the latest moments worked out.
type posing struct {
	bound *Bound
	pose  func(at time.Duration) skeleton.Pose
	hold  members.Hold
	own   members.Motion
	mutex sync.Mutex
	kept  []worked
}

// worked is every voxel's pose at one moment.
type worked struct {
	at    time.Duration
	poses []voxel.Pose
}

// momentsKept is how many moments a posing remembers: a motion blur's
// few samples, or two cameras and the frame either side. Chosen; a
// moment is a pose for every voxel, so the number is kept small.
const momentsKept = 4

// Bind casts parts, standing in the body's rest space, as casting says,
// and binds the middle of each filled voxel to bones by rule, a binding
// rule asked at rest; skin's rules fit it. A voxel turns as the bone
// that holds it most.
//
// It refuses no skeleton or no rule, a cast the casting refuses, and a
// voxel the rule holds by no bone.
func Bind(bones *skeleton.Skeleton, parts []voxel.Part,
	casting voxel.Casting, rule func(rest maths.Vec) []skeleton.Influence,
) (*Bound, error) {
	if bones == nil || rule == nil {
		return nil, ErrUnbound
	}
	grid, middle, err := casting.Cast(parts)
	if err != nil {
		return nil, fmt.Errorf("voxels: %w", err)
	}
	bound := gather(grid, middle)
	bound.skin, err = bones.BindSkin(skeleton.SkinInput{Points: bound.rest,
		Weigh: skeleton.WeighByRest(rule)})
	if err != nil {
		return nil, fmt.Errorf("voxels: %w", err)
	}
	bound.rooted, err = rootOnly()
	if err != nil {
		return nil, fmt.Errorf("voxels: %w", err)
	}
	for i := range bound.rest {
		bound.carrier[i] = heaviest(bound.skin.Influences(i))
	}
	for at := range bones.Len() {
		bound.bones = append(bound.bones, bones.Bone(at).Name())
	}
	return bound, nil
}

// rootName is the one bone of rootOnly: a name no body gives a bone, so
// no turn of a pose is ever its own.
const rootName = "(the pose's root)"

// rootOnly is a skeleton of one bone that a pose turns nowhere. The
// skeleton does not hand out a pose's root, but it puts this bone's
// frame at the root, and that is the body's place in the world.
func rootOnly() (*skeleton.Skeleton, error) {
	bones := skeleton.New()
	err := bones.Add(rootName, "", maths.Vec{}, maths.XAxis, thin, thin)
	return bones, err
}

// thin is the half thickness of the root's bone, in metres; chosen, for
// the bone is never seen.
const thin = .01

// gather is a grid's filled voxels as members, in the order a voxset asks
// for them, each with its middle in the body's rest space.
func gather(grid *voxel.Grid, middle maths.Vec) *Bound {
	dims, low := grid.Dims(), grid.Bounds().Min
	bound := &Bound{grid: grid, middle: middle,
		wide: int(dims.X), deep: int(dims.Y),
		place: make([]int, int(dims.X*dims.Y*dims.Z))}
	for z := range int(dims.Z) {
		for y := range int(dims.Y) {
			for x := range int(dims.X) {
				if grid.At(x, y, z) != voxel.Empty {
					bound.add(x, y, z, low)
				}
			}
		}
	}
	bound.carrier = make([]int, len(bound.rest))
	return bound
}

// add makes voxel x, y, z the next member, the grid's low corner at low
// in the voxset's space.
func (bound *Bound) add(x, y, z int, low maths.Vec) {
	size := bound.grid.Size()
	cell := maths.V(float64(x)+half, float64(y)+half, float64(z)+half)
	home := low.Add(cell.Scale(size))
	bound.place[bound.cell(x, y, z)] = len(bound.group)
	member := members.New(len(bound.group), home)
	bound.group = append(bound.group, member)
	bound.rest = append(bound.rest, bound.middle.Add(home))
}

// heaviest is the bone that holds a point most, the first of equals; a
// bound point always has a hold.
func heaviest(hold []skeleton.Influence) int {
	return slices.MaxFunc(hold, byWeight).Bone()
}

// byWeight orders two influences by their weights.
func byWeight(one, other skeleton.Influence) int {
	return cmp.Compare(one.Weight(), other.Weight())
}

// cell is where voxel x, y, z is in the bound voxset's place.
func (bound *Bound) cell(x, y, z int) int {
	return x + bound.wide*(y+bound.deep*z)
}

// Grid is the voxset's grid at rest.
func (bound *Bound) Grid() *voxel.Grid { return bound.grid }

// Middle is where the grid's zero stands in the body's rest space: the
// voxset is placed there, in the body's place.
func (bound *Bound) Middle() maths.Vec { return bound.middle }

// Members is every voxel as a member, in the voxset's order, each at
// rest from the voxset's middle.
func (bound *Bound) Members() []members.Member {
	return append([]members.Member(nil), bound.group...)
}

// Set is the voxset posed: each voxel is where the skeleton, posed by
// pose (a move, a swim wave's At, a clip), carries its middle, turned
// as its bone turns; then hold, which may be nil, lets each keep only
// its share of that; then own, which may be nil, moves the members.
//
// A hold of one keeps a voxel wholly on the skeleton. A hold of nought
// lets it come loose but stay with the body: the pose's root, the
// body's place, still carries and turns it, the bones' carrying gone.
//
// Between, it follows the bones by that share of the way, its turn a
// share of the turn about the same axis.
//
// A nil hold is one for every voxel. A hold is held to nought and one.
//
// The body's place is the pose's own: a pose carried by a root
// (skeleton.Pose.Carried) carries the voxels with it, from the voxset's
// Middle in rest space, so one pose places the skin and the voxset both.
//
// A nil pose is the rest pose. Should the skeleton refuse a moment's
// pose, it carries no voxel anywhere then, and own moves them from home.
func (bound *Bound) Set(pose func(at time.Duration) skeleton.Pose,
	hold members.Hold, own members.Motion,
) voxel.Set {
	posed := &posing{bound: bound, pose: pose, hold: hold, own: own}
	return voxel.NewSet(bound.grid, posed.motion)
}

// motion is one voxel's pose at a moment, from the whole moment's poses.
func (posed *posing) motion(home voxel.Home, at time.Duration) voxel.Pose {
	member := posed.bound.place[posed.bound.cell(home.X, home.Y, home.Z)]
	return posed.posesAt(at)[member]
}

// posesAt is every voxel's pose at a moment, worked out once for that
// moment: the voxset asks for each voxel's in turn. The latest few
// moments are kept, the oldest let go first, so moments asked in turn
// are not worked out again.
func (posed *posing) posesAt(at time.Duration) []voxel.Pose {
	posed.mutex.Lock()
	defer posed.mutex.Unlock()
	for _, each := range posed.kept {
		if each.at == at {
			return each.poses
		}
	}
	poses, root := posed.bound.carried(posed.pose, at)
	group := posed.bound.standing(poses)
	if posed.hold != nil {
		posed.bound.loosen(poses, group, root, posed.hold, at)
	}
	if posed.own != nil {
		posed.own(group, poses, at)
	}
	for i := range poses {
		poses[i] = settle(poses[i], posed.bound.grid.Size())
	}
	posed.kept = append(posed.kept, worked{at: at, poses: poses})
	if len(posed.kept) > momentsKept {
		posed.kept = posed.kept[len(posed.kept)-momentsKept:]
	}
	return poses
}

// carried is each voxel's pose as the skeleton carries it at a moment,
// and the pose's root, the body's place in the world: every voxel home
// and no root for no pose or a pose the skeleton refuses.
func (bound *Bound) carried(pose func(at time.Duration) skeleton.Pose,
	at time.Duration,
) ([]voxel.Pose, skeleton.Frame) {
	poses := make([]voxel.Pose, len(bound.rest))
	if pose == nil {
		return poses, skeleton.Frame{}
	}
	placed := pose(at)
	skinned, err := bound.skin.Pose(placed)
	if err != nil {
		return poses, skeleton.Frame{}
	}
	turns := bound.turns(skinned)
	for i, point := range skinned.Points() {
		poses[i] = voxel.Pose{Offset: point.Sub(bound.rest[i]),
			Turn: turns[bound.carrier[i]]}
	}
	return poses, bound.rooted.Frames(placed)[0]
}

// standing is every voxel as a member at a moment: at rest from the
// voxset's middle, and posed where the skeleton's carrying put it.
func (bound *Bound) standing(poses []voxel.Pose) []members.Member {
	group := make([]members.Member, len(bound.group))
	for i, member := range bound.group {
		rest := member.Rest()
		posed := rest.Add(poses[i].Offset)
		group[i] = members.NewPosed(member.Index(), rest, posed)
	}
	return group
}

// swing is a turn as an axis and an angle, so a share of it can be taken.
type swing struct {
	axis  maths.Vec
	angle float64
}

// loosen lets each voxel keep only its hold's share of the skeleton's
// carrying beyond the root's, in place: the root's place and turn stay
// whole, so a loosened cloud travels with the body, and the offset and
// turn past the root's are the share. Each bone's turn is read once.
func (bound *Bound) loosen(poses []voxel.Pose, group []members.Member,
	root skeleton.Frame, hold members.Hold, at time.Duration,
) {
	around := turnOf(root)
	undone := maths.Orientation{X: around.In(maths.XAxis),
		Y: around.In(maths.YAxis), Z: around.In(maths.ZAxis)}
	swings := make(map[int]swing)
	for i, member := range group {
		share := min(max(hold(member, at), 0), 1)
		if share == 1 {
			continue
		}
		each, known := swings[bound.carrier[i]]
		if !known {
			each = swingOf(poses[i].Turn.Then(undone))
			swings[bound.carrier[i]] = each
		}
		carry := root.Apply(bound.rest[i]).Sub(bound.rest[i])
		beyond := poses[i].Offset.Sub(carry).Scale(share)
		poses[i].Offset = carry.Add(beyond)
		poses[i].Turn = each.share(share).Then(around)
	}
}

// smallSine is how small the sine of a turn's angle may be before its
// axis is read from where the turn leaves the axes, not from the sine.
// Chosen; a millionth, far below what a picture shows.
const smallSine = 1e-6

// swingOf is a turn as an axis and an angle, the zero turn as none.
func swingOf(turn maths.Orientation) swing {
	if turn == (maths.Orientation{}) {
		return swing{}
	}
	x, y, z := turn.X, turn.Y, turn.Z
	cosine := min(max((x.X+y.Y+z.Z-1)/2, -1), 1)
	across := maths.V(y.Z-z.Y, z.X-x.Z, x.Y-y.X)
	if across.Len() > 2*smallSine {
		return swing{axis: across.Unit(), angle: math.Acos(cosine)}
	}
	if cosine > 0 {
		return swing{}
	}
	return swing{axis: halfTurnAxis(turn), angle: math.Pi}
}

// halfTurnAxis is the axis of a half turn. A half turn leaves each axis
// reflected about its own, so the axis it leaves, added to the axis it
// began as, lies along the turn's axis; the longest sum is read.
func halfTurnAxis(turn maths.Orientation) maths.Vec {
	left := []maths.Vec{turn.X, turn.Y, turn.Z}
	axes := []maths.Vec{maths.XAxis, maths.YAxis, maths.ZAxis}
	best := maths.Vec{}
	for i := range left {
		if line := left[i].Add(axes[i]); line.Len() > best.Len() {
			best = line
		}
	}
	return best.Unit()
}

// share is the turn by that share of the swing's angle about its axis;
// of no angle, no turn.
func (each swing) share(share float64) maths.Orientation {
	if each.angle == 0 {
		return maths.Orientation{}
	}
	return maths.Rotation(each.axis, each.angle*share)
}

// turns is the turn each bone gives what it carries, by the bone's place
// in the skeleton, worked out once for a moment: there are tens of bones
// and many thousands of voxels.
func (bound *Bound) turns(skinned *skeleton.SkinPose) []maths.Orientation {
	turns := make([]maths.Orientation, len(bound.bones))
	for at, name := range bound.bones {
		frame, _ := skinned.Frame(name)
		turns[at] = turnOf(frame)
	}
	return turns
}

// turnOf is the turn a bone's motion gives what it carries.
func turnOf(frame skeleton.Frame) maths.Orientation {
	return maths.Orientation{X: frame.Direction(maths.XAxis),
		Y: frame.Direction(maths.YAxis),
		Z: frame.Direction(maths.ZAxis)}
}

// settle is a pose with an offset or a turn too small to see taken as
// none, so a voxset whose voxels are all near home is traced as its grid.
func settle(pose voxel.Pose, size float64) voxel.Pose {
	if pose.Offset.Len() <= stillness*size {
		pose.Offset = maths.Vec{}
	}
	turn := pose.Turn
	if turn.X.Near(maths.XAxis, stillness) &&
		turn.Y.Near(maths.YAxis, stillness) &&
		turn.Z.Near(maths.ZAxis, stillness) {
		pose.Turn = maths.Orientation{}
	}
	return pose
}
