package skin_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/assets/rigs/skin"
	"github.com/slayer-engine/assets/rigs/wave"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/manufactory/manufacture/animals/vertebrates/mammals"
	"github.com/slayer-engine/scrith/maths"
)

// tolerance is how near two weights or places must be to count as the
// same. Chosen: far below any weight that moves a point visibly.
const tolerance = 1e-12

// thickness is every test bone's half thickness, in metres. Chosen.
const thickness = .1

// column is three vertebrae along -x from the origin, the last longer:
// C1 from 0 to -1, C2 from -1 to -2, C3 from -2 to -3.5.
func column(t *testing.T) *skeleton.Skeleton {
	t.Helper()
	bones := skeleton.New()
	ends := []float64{0, -1, -2, -3.5}
	parent := ""
	for i, name := range []string{"C1", "C2", "C3"} {
		err := bones.Add(name, parent, maths.V(ends[i], 0, 0),
			maths.V(ends[i+1], 0, 0), thickness, thickness)
		if err != nil {
			t.Fatal(err)
		}
		parent = name
	}
	return bones
}

// spine is the test column held by every vertebra at reach and falloff.
func spine(t *testing.T, reach float64, falloff skin.Falloff) skin.Rule {
	t.Helper()
	rule, err := skin.Spine(column(t), []string{"C1", "C2", "C3"}, reach,
		falloff, skin.OntoTheLine())
	if err != nil {
		t.Fatal(err)
	}
	return rule
}

// same fails unless two holds name the same bones, in order, with the
// same weights.
func same(t *testing.T, got, want []skeleton.Influence) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d influences, want %d: %v, %v", len(got),
			len(want), got, want)
	}
	for i := range got {
		if got[i].Bone() != want[i].Bone() ||
			math.Abs(got[i].Weight()-want[i].Weight()) > tolerance {
			t.Fatalf("influence %d: got %v, want %v", i, got[i],
				want[i])
		}
	}
}

// total is the sum of a hold's weights.
func total(hold []skeleton.Influence) float64 {
	sum := 0.
	for _, each := range hold {
		sum += each.Weight()
	}
	return sum
}

// TestSpineMatchesAxialHold checks that a straight column along -x at
// a linear falloff holds every point as slayer's AxialHold does.
func TestSpineMatchesAxialHold(t *testing.T) {
	const reach = 1.5 // the orca's reach, in bone lengths. Chosen.
	bones := column(t)
	spans := []mammals.Span{}
	for i := 0; i < bones.Len(); i++ {
		bone := bones.Bone(i)
		spans = append(spans, mammals.Span{Bone: i,
			Middle: (bone.Head().X + bone.Tail().X) / 2,
			Run:    math.Abs(bone.Head().X - bone.Tail().X)})
	}
	rule := spine(t, reach, skin.Linear)
	for _, x := range []float64{.5, -.5, -.9, -1.5, -2.1, -2.75, -4} {
		rest := maths.V(x, .3, -.2)
		empty := []skeleton.Influence{}
		same(t, rule(rest), mammals.AxialHold(spans, x, reach, empty))
	}
}

// TestSpineEasedSumsToOne checks that equal bones at a reach of one,
// eased, share every point between their middles wholly.
func TestSpineEasedSumsToOne(t *testing.T) {
	bones := column(t)
	rule, err := skin.Spine(bones, []string{"C1", "C2"}, 1, skin.Eased,
		skin.OntoTheLine())
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range []float64{-.6, -1, -1.3} {
		sum := total(rule(maths.V(x, 0, 0)))
		if math.Abs(sum-1) > tolerance {
			t.Fatalf("at x %v the weights sum to %v", x, sum)
		}
	}
}

// TestSpineHoldsInterior checks that a point deep in the body is held
// as the skin over it is.
func TestSpineHoldsInterior(t *testing.T) {
	rule := spine(t, 1.5, skin.Eased)
	same(t, rule(maths.V(-1.3, 0, 0)), rule(maths.V(-1.3, .4, .25)))
}

// TestSpineEnds checks that points before the first middle and past the
// last are held wholly by the end vertebrae.
func TestSpineEnds(t *testing.T) {
	rule := spine(t, 1.5, skin.Eased)
	same(t, rule(maths.V(2, 0, 0)),
		[]skeleton.Influence{skeleton.NewInfluence(0, 1)})
	same(t, rule(maths.V(-9, 1, 0)),
		[]skeleton.Influence{skeleton.NewInfluence(2, 1)})
}

// TestSpineOfOneBone checks that a column of one bone holds every point
// by it.
func TestSpineOfOneBone(t *testing.T) {
	rule, err := skin.Spine(column(t), []string{"C2"}, 1, skin.Linear,
		skin.OntoTheLine())
	if err != nil {
		t.Fatal(err)
	}
	same(t, rule(maths.V(-7, 2, 1)),
		[]skeleton.Influence{skeleton.NewInfluence(1, 1)})
}

// TestSpineBinds checks the seam: a spine binds a skin through
// skeleton.SkinInput.Weigh, whatever place the point has in the input.
func TestSpineBinds(t *testing.T) {
	bones := column(t)
	rule := spine(t, 1.5, skin.Linear)
	weigh := skeleton.WeighByRest(rule)
	points := []maths.Vec{maths.V(0, .2, 0), maths.V(-1.4, 0, .3),
		maths.V(-3, -.1, 0)}
	bound, err := bones.BindSkin(skeleton.SkinInput{Points: points,
		Weigh: weigh})
	if err != nil {
		t.Fatal(err)
	}
	same(t, bound.Influences(1), rule(points[1]))
	same(t, weigh(7, points[1]), rule(points[1]))
}

// TestSpineRefuses is the anti-test: a column with no bones, no
// falloff, an unknown bone, or a reach that does not join its bones.
func TestSpineRefuses(t *testing.T) {
	bones := column(t)
	all := []string{"C1", "C2", "C3"}
	cases := []struct {
		name    string
		names   []string
		reach   float64
		falloff skin.Falloff
		want    error
	}{
		{"no bones", nil, 1, skin.Linear, skin.ErrColumn},
		{"no falloff", all, 1, nil, skin.ErrFalloff},
		{"no reach", all, 0, skin.Linear, skin.ErrReach},
		{"reach backward", all, -1, skin.Linear, skin.ErrReach},
		{"reach no number", all, math.NaN(), skin.Linear,
			skin.ErrReach},
		{"reach endless", all, math.Inf(1), skin.Linear, skin.ErrReach},
		{"unknown bone", []string{"C1", "L9"}, 1, skin.Linear,
			skeleton.ErrNoBone},
		{"reach at the gap", []string{"C1", "C2"}, .5, skin.Linear,
			skin.ErrReach},
		{"reach short of a skipped bone", []string{"C1", "C3"}, .3,
			skin.Linear, skin.ErrReach},
	}
	for _, each := range cases {
		_, err := skin.Spine(bones, each.names, each.reach,
			each.falloff, skin.OntoTheLine())
		if !errors.Is(err, each.want) {
			t.Errorf("%s: got %v, want %v", each.name, err,
				each.want)
		}
	}
}

// TestStiff checks that a stiff rule holds every point wholly by its
// bone, and refuses a bone the skeleton does not have.
func TestStiff(t *testing.T) {
	bones := column(t)
	rule, err := skin.Stiff(bones, "C3")
	if err != nil {
		t.Fatal(err)
	}
	same(t, rule(maths.V(5, 5, 5)),
		[]skeleton.Influence{skeleton.NewInfluence(2, 1)})
	if _, err := skin.Stiff(bones, "humerus"); !errors.Is(err,
		skeleton.ErrNoBone) {
		t.Fatalf("got %v, want %v", err, skeleton.ErrNoBone)
	}
}

// flat is an envelope that bends every joint alike.
func flat(float64) float64 { return 1 }

// TestNoBoneIsOneErrorAcrossRigs checks that skin and wave refuse a bone
// the skeleton does not have as the skeleton does, and each keeps its
// own prefix to say who refused.
func TestNoBoneIsOneErrorAcrossRigs(t *testing.T) {
	bones := column(t)
	_, fromStiff := skin.Stiff(bones, "L9")
	_, fromSpine := skin.Spine(bones, []string{"L9"}, 1, skin.Linear,
		skin.OntoTheLine())
	_, fromWave := wave.New(bones, []string{"L9"}, wave.Wave{
		Form: wave.Turning, Axis: maths.ZAxis, Envelope: flat})
	cases := []struct {
		name   string
		err    error
		prefix string
	}{
		{"stiff", fromStiff, "skin: "},
		{"spine", fromSpine, "skin: "},
		{"wave", fromWave, "wave: "},
	}
	for _, each := range cases {
		if !errors.Is(each.err, skeleton.ErrNoBone) {
			t.Errorf("%s: %v is not skeleton.ErrNoBone", each.name,
				each.err)
		}
		if !strings.HasPrefix(each.err.Error(), each.prefix) {
			t.Errorf("%s: %q lacks the prefix %q", each.name, each.err,
				each.prefix)
		}
		if errors.Is(each.err, skeleton.ErrUnjointed) ||
			errors.Is(each.err, skeleton.ErrPastJoint) {
			t.Errorf("%s: %v is taken for another error", each.name,
				each.err)
		}
	}
}

// TestNearness checks that the rule is slayer's Nearness.
func TestNearness(t *testing.T) {
	bones := column(t)
	holders, err := bones.Holders([]string{"C1", "C2"}, nil, 1)
	if err != nil {
		t.Fatal(err)
	}
	rest := maths.V(-.7, .2, 0)
	same(t, skin.Nearness(holders)(rest), skeleton.Nearness(rest, holders))
}

// constant is a share that is amount everywhere.
func constant(amount float64) skin.Share {
	return func(maths.Vec) float64 { return amount }
}

// TestBlend checks that a blend splits a point between body and part
// by the share, and that shares beyond zero and one are held to them.
func TestBlend(t *testing.T) {
	bones := column(t)
	body, err := skin.Stiff(bones, "C1")
	if err != nil {
		t.Fatal(err)
	}
	part, err := skin.Stiff(bones, "C2")
	if err != nil {
		t.Fatal(err)
	}
	rest := maths.V(0, 0, 0)
	same(t, skin.Blend(body, part, constant(.25))(rest),
		[]skeleton.Influence{skeleton.NewInfluence(0, .75),
			skeleton.NewInfluence(1, .25)})
	for _, amount := range []float64{0, -1} {
		blend := skin.Blend(body, part, constant(amount))
		same(t, blend(rest), body(rest))
	}
	for _, amount := range []float64{1, 2} {
		blend := skin.Blend(body, part, constant(amount))
		same(t, blend(rest), part(rest))
	}
}

// TestBlendCarries checks that a blended point lands where blending the
// two rules' posed points would put it, as the mosasaur's limbs do.
func TestBlendCarries(t *testing.T) {
	const amount = .4 // the part's share. Chosen.
	const bend = .3   // the turn of C2 about +y, in radians. Chosen.
	bones := column(t)
	body := spine(t, 1.5, skin.Linear)
	part, err := skin.Stiff(bones, "C3")
	if err != nil {
		t.Fatal(err)
	}
	pose := (skeleton.Pose{}).With("C2", skeleton.NewTurn(maths.Up, bend))
	frames := bones.Frames(pose)
	rest := maths.V(-1.8, .2, .3)
	got := skeleton.Carry(rest, frames,
		skin.Blend(body, part, constant(amount))(rest))
	want := skeleton.Carry(rest, frames, body(rest)).Scale(1 - amount).
		Add(skeleton.Carry(rest, frames, part(rest)).Scale(amount))
	if !got.Near(want, tolerance) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// TestBlendHoldsABoneOnce checks that a bone both rules hold comes out
// once with its weights summed, in the skeleton's order.
func TestBlendHoldsABoneOnce(t *testing.T) {
	const amount = .4 // the part's share. Chosen.
	body := func(maths.Vec) []skeleton.Influence {
		return []skeleton.Influence{skeleton.NewInfluence(1, .5),
			skeleton.NewInfluence(0, .5)}
	}
	part := func(maths.Vec) []skeleton.Influence {
		return []skeleton.Influence{skeleton.NewInfluence(1, 1)}
	}
	same(t, skin.Blend(body, part, constant(amount))(maths.Vec{}),
		[]skeleton.Influence{skeleton.NewInfluence(0, .3),
			skeleton.NewInfluence(1, .3+amount)})
}

// TestBlendLeavesItsRulesHoldsAlone is the anti-test: the holds the
// rules give are not changed by merging them.
func TestBlendLeavesItsRulesHoldsAlone(t *testing.T) {
	held := []skeleton.Influence{skeleton.NewInfluence(1, 1)}
	rule := func(maths.Vec) []skeleton.Influence { return held }
	skin.Blend(rule, rule, constant(.5))(maths.Vec{})
	same(t, held, []skeleton.Influence{skeleton.NewInfluence(1, 1)})
}

// TestSpineRefusesNoSkeleton is the anti-test: no skeleton is refused
// as no such bone, and no rule comes back beside the error.
func TestSpineRefusesNoSkeleton(t *testing.T) {
	rule, err := skin.Spine(nil, []string{"C1"}, 1.5, skin.Linear,
		skin.OntoTheLine())
	if !errors.Is(err, skeleton.ErrNoBone) || rule != nil {
		t.Fatalf("got a rule and %v, want %v", err, skeleton.ErrNoBone)
	}
}

// TestStiffRefusesNoSkeleton is the anti-test: no skeleton is refused
// as no such bone, and no rule comes back beside the error.
func TestStiffRefusesNoSkeleton(t *testing.T) {
	rule, err := skin.Stiff(nil, "C1")
	if !errors.Is(err, skeleton.ErrNoBone) || rule != nil {
		t.Fatalf("got a rule and %v, want %v", err, skeleton.ErrNoBone)
	}
}

// TestBlendKeepsNoWeight is the anti-test: a body that holds nothing
// stays holding nothing, for BindSkin to refuse, and is not divided by
// its own zero.
func TestBlendKeepsNoWeight(t *testing.T) {
	part, err := skin.Stiff(column(t), "C2")
	if err != nil {
		t.Fatal(err)
	}
	none := func(maths.Vec) []skeleton.Influence {
		return []skeleton.Influence{skeleton.NewInfluence(0, 0)}
	}
	same(t, skin.Blend(none, part, constant(.5))(maths.Vec{}),
		[]skeleton.Influence{skeleton.NewInfluence(0, 0),
			skeleton.NewInfluence(1, .5)})
}

// TestNear checks a share by distance from a line: whole within inner,
// none past outer, between in between, and lines of one or no points.
func TestNear(t *testing.T) {
	const inner, outer = .1, .3 // the share's edges, in metres. Chosen.
	line := []maths.Vec{maths.V(0, 0, 0), maths.V(1, 0, 0)}
	near := skin.Near(line, inner, outer)
	if got := near(maths.V(.5, .05, 0)); got != 1 {
		t.Errorf("within inner: got %v, want 1", got)
	}
	if got := near(maths.V(2, 0, 0)); got != 0 {
		t.Errorf("past the line's end: got %v, want 0", got)
	}
	if got := near(maths.V(.5, .2, 0)); !(got > 0 && got < 1) {
		t.Errorf("between: got %v, want between zero and one", got)
	}
	point := skin.Near([]maths.Vec{maths.V(0, 1, 0)}, inner, outer)
	if got := point(maths.V(0, 1.05, 0)); got != 1 {
		t.Errorf("a line of one point: got %v, want 1", got)
	}
	folded := skin.Near([]maths.Vec{maths.V(0, 1, 0), maths.V(0, 1, 0)},
		inner, outer)
	if got := folded(maths.V(0, 2, 0)); got != 0 {
		t.Errorf("a line of no length: got %v, want 0", got)
	}
	if got := skin.Near(nil, inner, outer)(maths.Vec{}); got != 0 {
		t.Errorf("a line of no points: got %v, want 0", got)
	}
}

// TestFalloffs checks the two falloffs at their ends and middle.
func TestFalloffs(t *testing.T) {
	for _, nearness := range []float64{0, .5, 1} {
		if skin.Linear(nearness) != nearness ||
			skin.Eased(nearness) != nearness {
			t.Errorf("at %v: linear %v, eased %v", nearness,
				skin.Linear(nearness), skin.Eased(nearness))
		}
	}
	if eased := skin.Eased(.25); !(eased < .25) {
		t.Errorf("eased at a quarter: got %v, want below a quarter",
			eased)
	}
}
