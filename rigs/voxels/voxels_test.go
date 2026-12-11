package voxels_test

import (
	"cmp"
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/slayer-engine/assets/rigs/members"
	"github.com/slayer-engine/assets/rigs/skin"
	"github.com/slayer-engine/assets/rigs/voxels"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// near is how close two lengths must be to count as one in these tests;
// picked, far above rounding.
const near = 1e-9

// across is how many voxels the test body is cast with along its
// length, and thick each bone's half thickness in metres; picked.
const (
	across = 8
	thick  = .1
)

// half is a ball's radius and how far its middle stands from the body's,
// in metres: two balls side by side fill two metres along +x; picked.
const half = .5

// quarter is a quarter turn, in radians; defined.
const quarter = math.Pi / 2

// moment is when a test asks for a pose; picked.
const moment = time.Second

// peanut is a two-bone body along +x, a trunk behind the middle and a
// tail before it, and two balls standing on them.
func peanut(t testing.TB) (*skeleton.Skeleton, []voxel.Part) {
	t.Helper()
	bones, front := skeleton.New(), maths.XAxis
	err := bones.Add("trunk", "", front.Neg(), maths.Vec{}, thick, thick)
	if err != nil {
		t.Fatal(err)
	}
	err = bones.Add("tail", "trunk", maths.Vec{}, front, thick, thick)
	if err != nil {
		t.Fatal(err)
	}
	return bones, []voxel.Part{ball(front.Scale(-half)), ball(front.Scale(half))}
}

// ball is a white ball of radius half standing at middle.
func ball(middle maths.Vec) voxel.Part {
	at := maths.NewSubspace(middle, maths.Orientation{}, 1)
	return voxel.Part{Shape: shape.Sphere{Radius: half}, At: at,
		Colour: maths.Grey(1)}
}

// behind is whether a rest point stands behind the body's middle.
func behind(rest maths.Vec) bool { return rest.X < 0 }

// byHalf holds a point behind the middle wholly to the trunk and one
// before it wholly to the tail.
func byHalf(rest maths.Vec) []skeleton.Influence {
	trunk, tail := 0, 1
	if behind(rest) {
		return []skeleton.Influence{skeleton.NewInfluence(trunk, 1)}
	}
	return []skeleton.Influence{skeleton.NewInfluence(tail, 1)}
}

// nothing holds a point by no bone.
func nothing(maths.Vec) []skeleton.Influence { return nil }

// bound is the peanut bound by halves.
func bound(t *testing.T) *voxels.Bound {
	t.Helper()
	bones, parts := peanut(t)
	body, err := voxels.Bind(bones, parts, voxel.Casting{Across: across},
		byHalf)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// homes is every filled voxel's home, in the voxset's order.
func homes(grid *voxel.Grid) []voxel.Home {
	var all []voxel.Home
	dims, size, low := grid.Dims(), grid.Size(), grid.Bounds().Min
	for z := range int(dims.Z) {
		for y := range int(dims.Y) {
			for x := range int(dims.X) {
				if grid.At(x, y, z) == voxel.Empty {
					continue
				}
				cell := maths.V(float64(x), float64(y), float64(z))
				middle := low.Add(cell.Add(maths.V(half, half, half)).Scale(size))
				all = append(all, voxel.Home{X: x, Y: y, Z: z, Middle: middle})
			}
		}
	}
	return all
}

// swept is the tail turned a quarter about +y, side to side.
func swept(time.Duration) skeleton.Pose {
	return skeleton.Pose{}.With("tail", skeleton.NewTurn(maths.Up, quarter))
}

// resting is the rest pose at every moment.
func resting(time.Duration) skeleton.Pose { return skeleton.Pose{} }

// finned turns a bone the skeleton does not have.
func finned(time.Duration) skeleton.Pose {
	return skeleton.Pose{}.With("fin", skeleton.NewTurn(maths.Up, quarter))
}

// isGrid is whether a voxset at a moment is traced as its grid.
func isGrid(body *voxels.Bound, set voxel.Set) bool {
	shaped, ok := set.Tick(moment).(*voxel.Grid)
	return ok && shaped == body.Grid()
}

// TestABodyAtRestIsTracedAsItsGrid holds that a bound voxset with no
// pose, or the rest pose, is its grid.
func TestABodyAtRestIsTracedAsItsGrid(t *testing.T) {
	body := bound(t)
	if !isGrid(body, body.Set(nil, nil, nil)) {
		t.Error("the voxset with no pose is not its grid")
	}
	if !isGrid(body, body.Set(resting, nil, nil)) {
		t.Error("the voxset at rest is not its grid")
	}
}

// TestAVoxelRidesTheBoneThatHoldsIt holds that each voxel stands where
// its bone carries its middle and turns as that bone turns.
func TestAVoxelRidesTheBoneThatHoldsIt(t *testing.T) {
	body := bound(t)
	motion := body.Set(swept, nil, nil).Motion
	turn := maths.Rotation(maths.Up, quarter)
	for _, home := range homes(body.Grid()) {
		rest := body.Middle().Add(home.Middle)
		pose := motion(home, moment)
		want, wantTurn := turn.Out(rest), turn
		if behind(rest) {
			want, wantTurn = rest, maths.Orientation{}
		}
		if got := rest.Add(pose.Offset); !got.Near(want, near) {
			t.Errorf("voxel at %v went to %v, want %v", rest, got, want)
		}
		if !turned(pose.Turn, wantTurn) {
			t.Errorf("voxel at %v turned %v, want %v", rest, pose.Turn, wantTurn)
		}
	}
}

// turned is whether two turns are one.
func turned(got, want maths.Orientation) bool {
	return got.X.Near(want.X, near) && got.Y.Near(want.Y, near) &&
		got.Z.Near(want.Z, near)
}

// TestAMomentIsWorkedOutOnce holds that the skeleton is posed once a
// moment, however many voxels ask.
func TestAMomentIsWorkedOutOnce(t *testing.T) {
	body := bound(t)
	asked := 0
	counted := func(at time.Duration) skeleton.Pose {
		asked++
		return swept(at)
	}
	set := body.Set(counted, nil, nil)
	set.Tick(moment)
	set.Tick(moment)
	if asked != 1 {
		t.Errorf("one moment posed the skeleton %d times", asked)
	}
	set.Tick(moment + moment)
	if asked != 2 {
		t.Errorf("two moments posed the skeleton %d times", asked)
	}
}

// TestMomentsAskedInTurnAreWorkedOutOnce holds that two moments asked
// alternately, as a motion blur or two cameras do, pose the skeleton
// once each and no more.
func TestMomentsAskedInTurnAreWorkedOutOnce(t *testing.T) {
	body := bound(t)
	asked := 0
	counted := func(at time.Duration) skeleton.Pose {
		asked++
		return swept(at)
	}
	set := body.Set(counted, nil, nil)
	for range 3 {
		set.Tick(moment)
		set.Tick(moment + moment)
	}
	if asked != 2 {
		t.Errorf("two moments asked in turn posed the skeleton %d times",
			asked)
	}
}

// TestAMomentIsOneShape holds that a voxset asked for the same moment
// twice, as the picture asks for its shape and its paint, gives the one
// shape and not two built alike. Rigs cannot count the motion's asks, for
// the posing keeps the moment's poses; the shape's identity shows it.
func TestAMomentIsOneShape(t *testing.T) {
	set := bound(t).Set(swept, nil, nil)
	first, again := set.Tick(moment), set.Tick(moment)
	if _, apart := first.(*voxel.Apart); !apart {
		t.Fatal("a swept body is not apart")
	}
	if first != again {
		t.Error("one moment was built into two shapes")
	}
}

// TestAnotherMomentIsAnotherShape is the anti-test: a moment that is not
// the same is built afresh, so a voxset does not hold one shape forever.
func TestAnotherMomentIsAnotherShape(t *testing.T) {
	set := bound(t).Set(swept, nil, nil)
	if set.Tick(moment) == set.Tick(moment+moment) {
		t.Error("two moments gave the one shape")
	}
}

// TestOnlyTheLatestMomentsAreKept is the anti-test: a moment asked
// after more than a few others has been let go, and is worked out
// again, so the cache does not grow with the film.
func TestOnlyTheLatestMomentsAreKept(t *testing.T) {
	body := bound(t)
	asked := 0
	counted := func(at time.Duration) skeleton.Pose {
		asked++
		return swept(at)
	}
	set := body.Set(counted, nil, nil)
	const far = 100 // moments asked, more than any cache keeps; picked.
	for i := range far {
		set.Tick(time.Duration(i+1) * moment)
	}
	set.Tick(moment)
	if asked != far+1 {
		t.Errorf("%d moments asked posed the skeleton %d times, want %d",
			far+1, asked, far+1)
	}
}

// TestMembersMoveOnTopOfTheSkeleton holds that the members' own motion
// starts from where the skeleton carried them.
func TestMembersMoveOnTopOfTheSkeleton(t *testing.T) {
	body := bound(t)
	explode, err := members.Explode(func(time.Duration) float64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	carried := body.Set(swept, nil, nil).Motion
	exploded := body.Set(swept, nil, explode).Motion
	middle := posedMiddle(body, carried)
	for _, home := range homes(body.Grid()) {
		posed := home.Middle.Add(carried(home, moment).Offset)
		want := carried(home, moment).Offset.Add(posed.Sub(middle))
		if got := exploded(home, moment).Offset; !got.Near(want, near) {
			t.Errorf("voxel %v exploded by %v, want %v", home.Middle, got, want)
		}
	}
}

// posedMiddle is the mean of where the carrying put every voxel.
func posedMiddle(body *voxels.Bound, carried voxel.Motion) maths.Vec {
	sum, all := maths.Vec{}, homes(body.Grid())
	for _, home := range all {
		sum = sum.Add(home.Middle.Add(carried(home, moment).Offset))
	}
	return sum.Scale(1 / float64(len(all)))
}

// stood is the body turned upright, a quarter turn about +z, so its
// nose, along +x at rest, points up.
func stood(time.Duration) skeleton.Pose {
	turn := maths.Rotation(maths.ZAxis, quarter)
	return skeleton.Pose{}.Carried(skeleton.NewFrame(turn, maths.Vec{}))
}

// TestAnUprightBodyExplodesUpward holds that a body turned upright opens
// upward and outward from its upright self: its nose goes up, as it is
// posed, and not along +x as it rests.
func TestAnUprightBodyExplodesUpward(t *testing.T) {
	body := bound(t)
	explode, err := members.Explode(func(time.Duration) float64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	carried := body.Set(stood, nil, nil).Motion
	exploded := body.Set(stood, nil, explode).Motion
	nose := slices.MaxFunc(homes(body.Grid()), func(a, b voxel.Home) int {
		return cmp.Compare(a.Middle.X, b.Middle.X)
	})
	out := exploded(nose, moment).Offset.Sub(carried(nose, moment).Offset)
	if out.Y <= 0 || abs(out.X) >= out.Y/2 {
		t.Errorf("the upright nose went %v, want up", out)
	}
}

// TestAnUprightBodyDoesNotExplodeAlongItsRest is the anti-test: the
// push is not the voxel's rest direction, which a body at rest would
// have used.
func TestAnUprightBodyDoesNotExplodeAlongItsRest(t *testing.T) {
	body := bound(t)
	explode, err := members.Explode(func(time.Duration) float64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	carried := body.Set(stood, nil, nil).Motion
	exploded := body.Set(stood, nil, explode).Motion
	nose := slices.MaxFunc(homes(body.Grid()), func(a, b voxel.Home) int {
		return cmp.Compare(a.Middle.X, b.Middle.X)
	})
	out := exploded(nose, moment).Offset.Sub(carried(nose, moment).Offset)
	if out.Near(nose.Middle, 1e-3) {
		t.Errorf("the upright nose went along its rest, %v", out)
	}
}

// lift is how far above the body's zero the lifted body is cast, in
// metres; picked, so the voxset's middle is not the body's zero.
const lift = 2

// lifted is the peanut cast two metres up, so its middle is not at the
// origin, bound by halves.
func lifted(t *testing.T) *voxels.Bound {
	t.Helper()
	bones, _ := peanut(t)
	up := maths.Up.Scale(lift)
	raised := []voxel.Part{ball(maths.XAxis.Scale(-half).Add(up)),
		ball(maths.XAxis.Scale(half).Add(up))}
	body, err := voxels.Bind(bones, raised, voxel.Casting{Across: across},
		byHalf)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

// placed is the body carried a few metres and turned a quarter about +y,
// by the pose's own root, with the tail swept as well.
func placed(time.Duration) skeleton.Pose {
	return swept(0).Carried(theRoot())
}

// TestAPoseCarriedPlacesTheVoxsetWhereTheSkinIs holds that a pose carried
// a few metres and turned puts each voxel where the skeleton's own
// carrying puts its middle, which is where the skin stands: one pose
// places both, with the voxset's middle away from the origin.
func TestAPoseCarriedPlacesTheVoxsetWhereTheSkinIs(t *testing.T) {
	body := lifted(t)
	bones, _ := peanut(t)
	frames := bones.Frames(placed(moment))
	motion := body.Set(placed, nil, nil).Motion
	for _, home := range homes(body.Grid()) {
		rest := body.Middle().Add(home.Middle)
		carrier := 1
		if behind(rest) {
			carrier = 0
		}
		want := frames[carrier].Apply(rest)
		if got := rest.Add(motion(home, moment).Offset); !got.Near(want, near) {
			t.Errorf("voxel at %v went to %v, want %v", rest, got, want)
		}
	}
}

// TestAPoseCarriedMovesTheVoxsetOffTheOrigin is the anti-test: a voxset
// whose pose carries the body away is not left at the origin, where it
// would stand were the root ignored.
func TestAPoseCarriedMovesTheVoxsetOffTheOrigin(t *testing.T) {
	body := lifted(t)
	if body.Middle().Near(maths.Vec{}, near) {
		t.Fatal("the lifted body's middle is at the origin")
	}
	motion := body.Set(placed, nil, nil).Motion
	for _, home := range homes(body.Grid()) {
		rest := body.Middle().Add(home.Middle)
		got := rest.Add(motion(home, moment).Offset)
		if got.Near(rest, 1) {
			t.Errorf("voxel at %v stayed near the origin, at %v", rest, got)
		}
	}
}

// holding is a hold of the same share for every member at every moment.
func holding(share float64) members.Hold {
	return func(members.Member, time.Duration) float64 { return share }
}

// flipped is the tail turned a half turn about +y.
func flipped(time.Duration) skeleton.Pose {
	return skeleton.Pose{}.With("tail", skeleton.NewTurn(maths.Up, math.Pi))
}

// TestAHoldOfOneIsTheBoundVoxset holds that a hold of one is the voxset
// with no hold at all, pose for pose.
func TestAHoldOfOneIsTheBoundVoxset(t *testing.T) {
	body := bound(t)
	bare := body.Set(swept, nil, nil).Motion
	held := body.Set(swept, holding(1), nil).Motion
	for _, home := range homes(body.Grid()) {
		if got, want := held(home, moment), bare(home, moment); got != want {
			t.Errorf("voxel %v held by one is %v, want %v", home.Middle, got, want)
		}
	}
}

// TestAHoldOfNoughtLeavesEachOnItsOwn holds that a hold of nought lets
// the skeleton carry no voxel: each is where its own motion alone puts
// it, and with no motion the voxset is its grid.
func TestAHoldOfNoughtLeavesEachOnItsOwn(t *testing.T) {
	body := bound(t)
	if !isGrid(body, body.Set(swept, holding(0), nil)) {
		t.Error("a voxset held by nought, with no motion, is not its grid")
	}
	nudge := maths.Up.Scale(.1) // picked; a tenth of a metre.
	own := func(_ []members.Member, poses []voxel.Pose, _ time.Duration) {
		for i := range poses {
			poses[i].Offset = poses[i].Offset.Add(nudge)
		}
	}
	motion := body.Set(swept, holding(0), own).Motion
	for _, home := range homes(body.Grid()) {
		got := motion(home, moment)
		if !got.Offset.Near(nudge, near) || !turned(got.Turn, maths.Orientation{}) {
			t.Errorf("voxel %v held by nought is %v, want only its own motion",
				home.Middle, got)
		}
	}
}

// TestAHoldBetweenFollowsPartOfTheWay holds that a hold of a half takes
// a voxel half the way the skeleton carries it, and turns it half the
// angle about the same axis.
func TestAHoldBetweenFollowsPartOfTheWay(t *testing.T) {
	body := bound(t)
	whole := body.Set(swept, nil, nil).Motion
	held := body.Set(swept, holding(.5), nil).Motion
	eighth := maths.Rotation(maths.Up, quarter/2)
	moved := 0
	for _, home := range homes(body.Grid()) {
		all, got := whole(home, moment), held(home, moment)
		if want := all.Offset.Scale(.5); !got.Offset.Near(want, near) {
			t.Errorf("voxel %v went %v, want %v", home.Middle, got.Offset, want)
		}
		want := maths.Orientation{}
		if !behind(home.Middle) {
			want, moved = eighth, moved+1
		}
		if !turned(got.Turn, want) {
			t.Errorf("voxel %v turned %v, want %v", home.Middle, got.Turn, want)
		}
	}
	if moved == 0 {
		t.Fatal("no voxel was carried by the tail")
	}
}

// TestAHoldOfAHalfTurnBetweenIsAQuarter holds that the turn a hold
// shares is read right at a half turn, where the turn's sine is nought.
func TestAHoldOfAHalfTurnBetweenIsAQuarter(t *testing.T) {
	body := bound(t)
	held := body.Set(flipped, holding(.5), nil).Motion
	for _, home := range homes(body.Grid()) {
		if behind(home.Middle) {
			continue
		}
		if got := held(home, moment).Turn; !turned(got, maths.Rotation(maths.Up, quarter)) {
			t.Fatalf("voxel %v half held at a half turn is %v", home.Middle, got)
		}
	}
}

// TestAHoldIsPerMemberAndMoment holds that a hold is asked of each
// member and each moment: members are held apart, and at a moment later
// than a second all let go.
func TestAHoldIsPerMemberAndMoment(t *testing.T) {
	body := bound(t)
	hold := func(member members.Member, at time.Duration) float64 {
		if at > moment || member.Index()%2 == 0 {
			return 0
		}
		return 1
	}
	whole := body.Set(swept, nil, nil).Motion
	held := body.Set(swept, hold, nil).Motion
	all := homes(body.Grid())
	for i, home := range all {
		want := whole(home, moment)
		if i%2 == 0 {
			want = voxel.Pose{}
		}
		if got := held(home, moment); got != want {
			t.Errorf("voxel %d held per member is %v, want %v", i, got, want)
		}
		if got := held(home, 2*moment); got != (voxel.Pose{}) {
			t.Errorf("voxel %d let go is %v, want home", i, got)
		}
	}
}

// TestAHoldIsHeldToNoughtAndOne is the anti-test: a hold past either
// end is no more than the end, so a voxel is never thrown past where the
// skeleton puts it nor back behind home.
func TestAHoldIsHeldToNoughtAndOne(t *testing.T) {
	body := bound(t)
	whole := body.Set(swept, nil, nil).Motion
	over := body.Set(swept, holding(3), nil).Motion
	under := body.Set(swept, holding(-3), nil).Motion
	for _, home := range homes(body.Grid()) {
		if over(home, moment) != whole(home, moment) {
			t.Errorf("voxel %v held by three left the skeleton", home.Middle)
		}
		if under(home, moment) != (voxel.Pose{}) {
			t.Errorf("voxel %v held by less than nought left home", home.Middle)
		}
	}
}

// theRoot is the frame placed carries the body by: a quarter turn about
// +y and three metres along +x and two back.
func theRoot() skeleton.Frame {
	return skeleton.NewFrame(maths.Rotation(maths.Up, quarter),
		maths.V(3, 0, -2))
}

// TestAHoldOfNoughtKeepsTheBodysPlace holds that a body carried several
// metres, its cloud held by nought, still has the cloud around it: each
// voxel goes where the root alone carries it and turns as the root
// turns, and the bones' own carrying is gone.
func TestAHoldOfNoughtKeepsTheBodysPlace(t *testing.T) {
	body := bound(t)
	motion := body.Set(placed, holding(0), nil).Motion
	bare := body.Set(placed, nil, nil).Motion
	middle, apart := maths.Vec{}, 0
	all := homes(body.Grid())
	for _, home := range all {
		rest := body.Middle().Add(home.Middle)
		got := motion(home, moment)
		at := rest.Add(got.Offset)
		if want := theRoot().Apply(rest); !at.Near(want, near) {
			t.Errorf("voxel at %v went to %v, want %v", rest, at, want)
		}
		if !turned(got.Turn, maths.Rotation(maths.Up, quarter)) {
			t.Errorf("voxel at %v turned %v, want the root's", rest, got.Turn)
		}
		if got != bare(home, moment) {
			apart++
		}
		middle = middle.Add(at.Scale(1 / float64(len(all))))
	}
	if !middle.Near(theRoot().Apply(maths.Vec{}), 1) {
		t.Errorf("the cloud's middle is %v, not around the body", middle)
	}
	if apart == 0 {
		t.Error("the bones' carrying was not let go")
	}
}

// TestAHoldOfOneKeepsTheBodysPlaceToo is the anti-test: a hold of one,
// with the body carried, is the bound voxset exactly as it was.
func TestAHoldOfOneKeepsTheBodysPlaceToo(t *testing.T) {
	body := bound(t)
	bare := body.Set(placed, nil, nil).Motion
	held := body.Set(placed, holding(1), nil).Motion
	for _, home := range homes(body.Grid()) {
		if got, want := held(home, moment), bare(home, moment); got != want {
			t.Errorf("voxel %v held by one is %v, want %v", home.Middle, got, want)
		}
	}
}

// TestAHoldOfAHalfIsHalfwayBetweenTheRootAndTheBones holds that a hold
// of a half, with the body carried, is halfway between the root's
// carrying and the bones' for the offset, whatever the root is.
func TestAHoldOfAHalfIsHalfwayBetweenTheRootAndTheBones(t *testing.T) {
	body := bound(t)
	whole := body.Set(placed, nil, nil).Motion
	loose := body.Set(placed, holding(0), nil).Motion
	midway := body.Set(placed, holding(.5), nil).Motion
	for _, home := range homes(body.Grid()) {
		want := whole(home, moment).Offset.Add(loose(home, moment).Offset).
			Scale(.5)
		if got := midway(home, moment).Offset; !got.Near(want, near) {
			t.Errorf("voxel %v went %v, want %v", home.Middle, got, want)
		}
	}
}

// abs is a number's size.
func abs(value float64) float64 { return max(value, -value) }

// TestMembersAreTheFilledVoxels holds that every filled voxel is one
// member, in the voxset's order, at rest at its home, and that the
// members handed out are a copy.
func TestMembersAreTheFilledVoxels(t *testing.T) {
	body := bound(t)
	all, group := homes(body.Grid()), body.Members()
	if len(group) != len(all) || len(group) == 0 {
		t.Fatalf("%d members for %d filled voxels", len(group), len(all))
	}
	for i, member := range group {
		if member.Index() != i || member.Rest() != all[i].Middle {
			t.Errorf("member %d is %v at %v, home %v", i, member.Index(),
				member.Rest(), all[i].Middle)
		}
	}
	group[0] = members.New(len(group), maths.Up)
	if body.Members()[0] == group[0] {
		t.Error("changing the members handed out changed the body's")
	}
	if !body.Middle().Near(maths.Vec{}, near) {
		t.Errorf("the peanut's middle is %v, not its zero", body.Middle())
	}
}

// TestStillnessHidesNoVisibleMove holds that a member moved a hundredth
// of a voxel leaves the grid, and one moved a billionth's half does not.
func TestStillnessHidesNoVisibleMove(t *testing.T) {
	body := bound(t)
	size := body.Grid().Size()
	nudge := func(by float64) members.Motion {
		return func(_ []members.Member, poses []voxel.Pose, _ time.Duration) {
			poses[0].Offset = maths.XAxis.Scale(by * size)
		}
	}
	const seen, unseen = 1e-2, 5e-10
	if isGrid(body, body.Set(nil, nil, nudge(seen))) {
		t.Error("a voxel moved a hundredth of itself stayed home")
	}
	if !isGrid(body, body.Set(nil, nil, nudge(unseen))) {
		t.Error("a voxel moved too little to see left home")
	}
}

// TestARefusedPoseLeavesTheVoxelsHome is the anti-test: a pose the
// skeleton refuses carries no voxel anywhere.
func TestARefusedPoseLeavesTheVoxelsHome(t *testing.T) {
	body := bound(t)
	if !isGrid(body, body.Set(finned, nil, nil)) {
		t.Error("a refused pose moved the voxset")
	}
}

// TestASplitBoneCarriesTheVoxel is the anti-test for blending: a bone
// held by both rules of a blend, .18 and .4, beats a bone held .42, so
// the trunk carries the voxel and the swept tail's turn is not its.
func TestASplitBoneCarriesTheVoxel(t *testing.T) {
	const amount = .4 // the part's share; picked.
	bones, parts := peanut(t)
	body := func(maths.Vec) []skeleton.Influence {
		return []skeleton.Influence{skeleton.NewInfluence(0, .3),
			skeleton.NewInfluence(1, .7)}
	}
	part := func(maths.Vec) []skeleton.Influence {
		return []skeleton.Influence{skeleton.NewInfluence(0, 1)}
	}
	share := func(maths.Vec) float64 { return amount }
	blended, err := voxels.Bind(bones, parts, voxel.Casting{Across: across},
		skin.Blend(body, part, share))
	if err != nil {
		t.Fatal(err)
	}
	motion := blended.Set(swept, nil, nil).Motion
	for _, home := range homes(blended.Grid()) {
		if !turned(motion(home, moment).Turn, maths.Orientation{}) {
			t.Fatalf("voxel at %v turned as the tail turns", home.Middle)
		}
	}
}

// TestBindRefusesNoSkeletonOrRule is the anti-test: binding with no
// skeleton or no rule is refused.
func TestBindRefusesNoSkeletonOrRule(t *testing.T) {
	bones, parts := peanut(t)
	casting := voxel.Casting{Across: across}
	_, err := voxels.Bind(nil, parts, casting, byHalf)
	if !errors.Is(err, voxels.ErrUnbound) {
		t.Errorf("no skeleton gave %v", err)
	}
	_, err = voxels.Bind(bones, parts, casting, nil)
	if !errors.Is(err, voxels.ErrUnbound) {
		t.Errorf("no rule gave %v", err)
	}
}

// TestBindRefusesACastItCannotMake is the anti-test: parts the casting
// refuses are refused.
func TestBindRefusesACastItCannotMake(t *testing.T) {
	bones, _ := peanut(t)
	casting := voxel.Casting{Across: across}
	if _, err := voxels.Bind(bones, nil, casting, byHalf); err == nil {
		t.Error("a cast of no parts was bound")
	}
}

// TestBindRefusesAVoxelNoBoneHolds is the anti-test: a rule that holds a
// voxel by no bone is refused.
func TestBindRefusesAVoxelNoBoneHolds(t *testing.T) {
	bones, parts := peanut(t)
	casting := voxel.Casting{Across: across}
	if _, err := voxels.Bind(bones, parts, casting, nothing); err == nil {
		t.Error("voxels held by no bone were bound")
	}
}

// finely is how many voxels the benchmark's body is cast with along its
// length, to give it thousands of voxels; picked.
const finely = 64

// BenchmarkPosingABoundSet is a whole bound set posed at a moment it
// has not been posed at: every voxel carried, turned and settled.
func BenchmarkPosingABoundSet(b *testing.B) {
	bones, parts := peanut(b)
	body, err := voxels.Bind(bones, parts, voxel.Casting{Across: finely},
		byHalf)
	if err != nil {
		b.Fatal(err)
	}
	motion := body.Set(swept, nil, nil).Motion
	home := homes(body.Grid())[0]
	b.ResetTimer()
	for i := range b.N {
		motion(home, time.Duration(i+1)*time.Millisecond)
	}
}
