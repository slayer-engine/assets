package skin_test

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/assets/rigs/skin"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals"
	"github.com/slayer-engine/scrith/maths"
)

// bentRises is how much each bone of the bent column rises along its
// run of one metre in x, so the column curls up and then down: picked,
// a good deal more bent than any whale.
var bentRises = []float64{.2, .1, 0, -.3, -.6}

// bentNames are the bones of the bent column, front to back.
var bentNames = []string{"B1", "B2", "B3", "B4", "B5"}

// bent is five bones, each a metre along -x from the one before and
// rising by bentRises, so the line through their middles curves.
func bent(t *testing.T) *skeleton.Skeleton {
	t.Helper()
	bones := skeleton.New()
	head, parent := maths.Vec{}, ""
	for i, name := range bentNames {
		tail := head.Add(maths.V(-1, bentRises[i], 0))
		if err := bones.Add(name, parent, head, tail, thickness,
			thickness); err != nil {
			t.Fatal(err)
		}
		head, parent = tail, name
	}
	return bones
}

// axial is slayer's AxialHold's spans for the bones of a skeleton: each
// bone's index, the x of its middle and its run in x.
func axial(bones *skeleton.Skeleton) []mammals.Span {
	spans := []mammals.Span{}
	for i := range bones.Len() {
		bone := bones.Bone(i)
		spans = append(spans, mammals.Span{Bone: i,
			Middle: (bone.Head().X + bone.Tail().X) / 2,
			Run:    math.Abs(bone.Head().X - bone.Tail().X)})
	}
	return spans
}

// reaching is the orca's reach in bone lengths, which the bent column
// is held at. Chosen.
const reaching = 1.5

// bentPoints are points over, within, and under the bent column, in x
// from before the first middle to past the last.
func bentPoints() []maths.Vec {
	points := []maths.Vec{}
	for x := 1.; x > -5.5; x -= .13 {
		for _, y := range []float64{-1.5, -.6, 0, .4, 1.2} {
			points = append(points, maths.V(x, y, .2-y/9))
		}
	}
	return points
}

// TestSpineByAxisIsAxialHoldOnABentColumn holds that a column held by
// the x axis places every point by its x, and so weighs it as slayer's
// AxialHold does, bend or no bend.
func TestSpineByAxisIsAxialHoldOnABentColumn(t *testing.T) {
	bones := bent(t)
	rule, err := skin.Spine(bones, bentNames, reaching, skin.Linear,
		skin.ByAxis(maths.XAxis))
	if err != nil {
		t.Fatal(err)
	}
	spans := axial(bones)
	for _, rest := range bentPoints() {
		empty := []skeleton.Influence{}
		same(t, rule(rest),
			mammals.AxialHold(spans, rest.X, reaching, empty))
	}
}

// TestSpineOntoTheLineIsNotAxialHoldOnABentColumn is the anti-test: on
// the same bent column, placing onto the line weighs some point by more
// than a hundredth differently from AxialHold, so the choice matters.
func TestSpineOntoTheLineIsNotAxialHoldOnABentColumn(t *testing.T) {
	const worth = .01 // the gap that counts as a difference; chosen.
	bones := bent(t)
	rule, err := skin.Spine(bones, bentNames, reaching, skin.Linear,
		skin.OntoTheLine())
	if err != nil {
		t.Fatal(err)
	}
	spans := axial(bones)
	most := 0.
	for _, rest := range bentPoints() {
		want := mammals.AxialHold(spans, rest.X, reaching, nil)
		most = max(most, gap(rule(rest), want, bones.Len()))
	}
	if most <= worth {
		t.Errorf("the line and the axis differ by %v at most", most)
	}
}

// gap is the largest difference in one bone's weight between two holds,
// over bones of a skeleton.
func gap(one, other []skeleton.Influence, bones int) float64 {
	weights := func(hold []skeleton.Influence) []float64 {
		out := make([]float64, bones)
		for _, each := range hold {
			out[each.Bone()] += each.Weight()
		}
		return out
	}
	most, first, second := 0., weights(one), weights(other)
	for at := range bones {
		most = max(most, math.Abs(first[at]-second[at]))
	}
	return most
}

// TestSpineOntoTheLinePlacesByTheFoot holds that onto the line a point
// is placed where the line comes nearest it: on a column that turns a
// right angle, the point at the corner's inside is held evenly by the
// two bones, whatever its x.
func TestSpineOntoTheLinePlacesByTheFoot(t *testing.T) {
	bones := skeleton.New()
	for _, each := range []struct {
		name, parent string
		head, tail   maths.Vec
	}{
		{"A", "", maths.V(0, 0, 0), maths.V(-1, 0, 0)},
		{"B", "A", maths.V(-1, 0, 0), maths.V(-1, -1, 0)},
	} {
		err := bones.Add(each.name, each.parent, each.head, each.tail,
			thickness, thickness)
		if err != nil {
			t.Fatal(err)
		}
	}
	rule, err := skin.Spine(bones, []string{"A", "B"}, reaching,
		skin.Linear, skin.OntoTheLine())
	if err != nil {
		t.Fatal(err)
	}
	hold := rule(maths.V(-.75, -.25, 0)) // on the line, halfway.
	if len(hold) != 2 || math.Abs(hold[0].Weight()-hold[1].Weight()) >
		tolerance {
		t.Fatalf("got %v, want two bones evenly", hold)
	}
	want := 1 - math.Sqrt(.5)/2/reaching // half the gap between middles.
	if math.Abs(hold[0].Weight()-want) > tolerance {
		t.Errorf("weight %v, want %v", hold[0].Weight(), want)
	}
	_, err = skin.Spine(bones, []string{"A", "B"}, reaching, skin.Linear,
		skin.ByAxis(maths.XAxis))
	if !errors.Is(err, skin.ErrPlacing) {
		t.Errorf("a bone across the axis: got %v, want %v", err,
			skin.ErrPlacing)
	}
}

// TestSpineByAxisIgnoresTheAxisSignAndSize holds that an axis is a
// direction: its length does not matter, and a column held by the
// axis pointing the other way weighs a point just as it does.
func TestSpineByAxisIgnoresTheAxisSignAndSize(t *testing.T) {
	bones := bent(t)
	by := func(axis maths.Vec) skin.Rule {
		rule, err := skin.Spine(bones, bentNames, reaching, skin.Eased,
			skin.ByAxis(axis))
		if err != nil {
			t.Fatal(err)
		}
		return rule
	}
	plain := by(maths.XAxis)
	for _, axis := range []maths.Vec{maths.V(5, 0, 0), maths.V(-1, 0, 0)} {
		other := by(axis)
		for _, rest := range bentPoints() {
			same(t, other(rest), plain(rest))
		}
	}
}

// TestSpineRefusesAPlacingNotSaid is the anti-test: no placing, an axis
// of no length or no number, bones that double back along the axis, are
// refused as ErrPlacing.
func TestSpineRefusesAPlacingNotSaid(t *testing.T) {
	bones := column(t)
	all := []string{"C1", "C2", "C3"}
	cases := []struct {
		name    string
		names   []string
		placing skin.Placing
	}{
		{"unsaid", all, skin.Placing{}},
		{"no axis", all, skin.ByAxis(maths.Vec{})},
		{"axis no number", all, skin.ByAxis(maths.V(math.NaN(), 0, 0))},
		{"axis endless", all, skin.ByAxis(maths.V(math.Inf(1), 0, 0))},
		{"across the bones", all, skin.ByAxis(maths.YAxis)},
		{"doubling back", []string{"C1", "C3", "C2"},
			skin.ByAxis(maths.XAxis)},
	}
	for _, each := range cases {
		rule, err := skin.Spine(bones, each.names, 1.5, skin.Linear,
			each.placing)
		if !errors.Is(err, skin.ErrPlacing) || rule != nil {
			t.Errorf("%s: got a rule and %v, want %v", each.name, err,
				skin.ErrPlacing)
		}
	}
}
