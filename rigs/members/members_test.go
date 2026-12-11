package members_test

import (
	"errors"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/slayer-engine/assets/rigs/members"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// near is how close two lengths must be to count as one in these tests;
// picked, far above rounding.
const near = 1e-12

// reach is how far a test drift wanders, and seed its noise; picked.
const (
	reach = .1
	seed  = 7
)

// most is how far gradient noise can be from nought, from slayer's
// noise.Gradient: twice a drift's reach is as far as it goes.
const most = 2

// quarter is a quarter turn, in radians; defined.
const quarter = math.Pi / 2

// trio is three members about a middle, and their poses as a carrying
// left them, each already a little moved.
func trio() ([]members.Member, []voxel.Pose) {
	group := []members.Member{members.New(0, maths.XAxis),
		members.New(1, maths.Up.Scale(most)), members.New(2, maths.ZAxis.Neg())}
	poses := []voxel.Pose{{Offset: maths.Up}, {}, {Offset: maths.XAxis}}
	return group, poses
}

// seconds is the amount at a moment: its seconds.
func seconds(at time.Duration) float64 { return at.Seconds() }

// steady is a drift's reach at every moment.
func steady(time.Duration) float64 { return reach }

// still is no reach at any moment.
func still(time.Duration) float64 { return 0 }

// upright is the trio turned upright, a quarter turn about +z, as a
// carrying left it: each member posed where its rest turns to, and the
// poses carrying it there.
func upright() ([]members.Member, []voxel.Pose) {
	turn := maths.Rotation(maths.ZAxis, quarter)
	rests, _ := trio()
	group := make([]members.Member, len(rests))
	poses := make([]voxel.Pose, len(rests))
	for i, member := range rests {
		posed := turn.Out(member.Rest())
		group[i] = members.NewPosed(i, member.Rest(), posed)
		poses[i] = voxel.Pose{Offset: posed.Sub(member.Rest()), Turn: turn}
	}
	return group, poses
}

// middleOf is the mean of where members are posed.
func middleOf(group []members.Member) maths.Vec {
	sum := maths.Vec{}
	for _, member := range group {
		sum = sum.Add(member.Posed())
	}
	return sum.Scale(1 / float64(len(group)))
}

// TestExplodeSendsMembersOutFromTheirPosedMiddle holds that an explode
// adds each member's way from the posed middle, times the amount, to
// where the carrying left it.
func TestExplodeSendsMembersOutFromTheirPosedMiddle(t *testing.T) {
	explode, err := members.Explode(seconds)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range []time.Duration{0, time.Second / 2, most * time.Second} {
		group, poses := upright()
		before, middle := slices.Clone(poses), middleOf(group)
		explode(group, poses, at)
		for i, member := range group {
			out := member.Posed().Sub(middle).Scale(at.Seconds())
			if want := before[i].Offset.Add(out); !poses[i].Offset.Near(want, near) {
				t.Errorf("at %v, member %d: offset %v, want %v", at, member.Index(),
					poses[i].Offset, want)
			}
		}
	}
}

// TestExplodeIsNotAlongTheRest is the anti-test: a group turned upright
// is not sent out along its rest. The member that rested along +x is
// posed along +y, and goes up, which its rest never does.
func TestExplodeIsNotAlongTheRest(t *testing.T) {
	explode, err := members.Explode(func(time.Duration) float64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	group, poses := upright()
	before := slices.Clone(poses)
	explode(group, poses, time.Second)
	nose := 0 // the member that rests along +x; trio's first.
	out := poses[nose].Offset.Sub(before[nose].Offset)
	if out.Near(group[nose].Rest(), near) {
		t.Errorf("an upright member went out along its rest, %v", out)
	}
	if out.Y <= near {
		t.Errorf("an upright member went %v, not upward", out)
	}
}

// TestDriftWandersWithinItsReach holds that a drift moves every member,
// no further than the noise's most times its reach along an axis, and
// the same way each time one moment is asked.
func TestDriftWandersWithinItsReach(t *testing.T) {
	drift, err := members.Drift(seed, steady, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Second + time.Second/3
	group, poses := trio()
	_, again := trio()
	_, before := trio()
	drift(group, poses, at)
	drift(group, again, at)
	for i := range group {
		wander := poses[i].Offset.Sub(before[i].Offset)
		if poses[i] != again[i] {
			t.Errorf("member %d drifts differently at one moment", i)
		}
		if max(abs(wander.X), abs(wander.Y), abs(wander.Z)) > most*reach {
			t.Errorf("member %d drifted %v, past its reach", i, wander)
		}
		if wander == (maths.Vec{}) {
			t.Errorf("member %d did not drift", i)
		}
	}
}

// TestDriftWithNoReachIsStill holds that a drift of no reach moves no
// member.
func TestDriftWithNoReachIsStill(t *testing.T) {
	drift, err := members.Drift(seed, still, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	group, poses := trio()
	_, before := trio()
	drift(group, poses, time.Second)
	for i := range group {
		if poses[i] != before[i] {
			t.Errorf("member %d drifted with no reach", i)
		}
	}
}

// TestTogetherTellsEachMotionInTurn holds that motions together are each
// told in order, the later on top of the earlier.
func TestTogetherTellsEachMotionInTurn(t *testing.T) {
	var order []string
	first := func([]members.Member, []voxel.Pose, time.Duration) {
		order = append(order, "first")
	}
	second := func([]members.Member, []voxel.Pose, time.Duration) {
		order = append(order, "second")
	}
	group, poses := trio()
	members.Together(first, second)(group, poses, time.Second)
	if !slices.Equal(order, []string{"first", "second"}) {
		t.Errorf("motions told in order %v", order)
	}
}

// TestExplodeRefusesNoAmount is the anti-test: an explode with no amount
// is refused.
func TestExplodeRefusesNoAmount(t *testing.T) {
	if _, err := members.Explode(nil); !errors.Is(err, members.ErrUntold) {
		t.Errorf("an explode with no amount gave %v", err)
	}
}

// TestDriftRefusesNoReachOrPace is the anti-test: a drift with no reach,
// or a pace not after the start, is refused.
func TestDriftRefusesNoReachOrPace(t *testing.T) {
	cases := map[string]struct {
		reach func(time.Duration) float64
		pace  time.Duration
	}{
		"no reach":  {nil, time.Second},
		"no pace":   {steady, 0},
		"past pace": {steady, -time.Second},
	}
	for name, each := range cases {
		_, err := members.Drift(seed, each.reach, each.pace)
		if !errors.Is(err, members.ErrUntold) {
			t.Errorf("%s gave %v", name, err)
		}
	}
}

// abs is a number's size.
func abs(value float64) float64 { return max(value, -value) }
