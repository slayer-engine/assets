package wave_test

import (
	"errors"
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/assets/rigs/wave"
	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// The test body: a skull reaching forward from the origin and four
// vertebrae running back along -x. Every number picked for the test.
const (
	skullReach    = .3   // picked: metres the skull reaches forward
	vertebraSpan  = .25  // picked: metres each vertebra runs back
	boneThickness = .05  // picked: metres; any thickness will do
	nearEnough    = 1e-6 // picked: metres two posed points may differ by
)

// The moment the tests look at, and the wave's own beat.
const (
	moment = 700 * time.Millisecond // picked
	beats  = .5                     // picked: beats a second
	phase  = .3                     // picked: radians at moment zero
)

// fullTurn is the phase of one beat: defined, a whole turn in radians.
const fullTurn = 2 * math.Pi

// The orca's beat as orca_pose.go draws it, its numbers picked here.
const (
	orcaTurn = .012 // picked: largest turn, radians
	orcaLag  = 1.2  // picked: radians a joint trails per metre behind
	orcaFull = .6   // picked: metres behind which every joint bends
)

// The mosasaur's angle as bioforms/mosasaurus/swim.go draws it.
const (
	mosasaurAmplitude = .2  // picked: radians
	mosasaurLag       = 2.6 // picked: radians over the bending span
	mosasaurSpan      = 1.  // picked: metres over which the body bends
)

// The fish's sway as fish_pose.go draws it, its numbers picked here.
const (
	fishAmplitude  = .08 // picked: of the length, to either side
	fishLength     = 1.3 // picked: metres, nose to tail
	fishWavelength = .8  // picked: in lengths
	fishRecoil     = .02 // picked: the head's swing, of the tail's
	fishBendFrom   = .2  // picked: share of the length where it bends
)

// The pliosaur's flippers as pliosaurs/baseline.go beats them.
const (
	foreBeat   = .42           // picked: radians each fore flipper turns
	hindBeat   = .38           // picked: radians each hind flipper turns
	hindLead   = .55           // picked: radians the hind flippers lead
	foreX      = 1.            // picked: x of the fore flippers' roots
	hindX      = -1.           // picked: x of the hind flippers' roots
	flipperOut = .3            // picked: z of a root, each side
	flipperTip = 1.            // picked: z of a tip, each side
	apart      = foreX - hindX // defined: metres from fore to hind
)

// The spy-hop a swim is turned onto.
const (
	spyHopTilt = 1.4 // picked: radians the body turns head up
	spyHopCurl = .01 // picked: radians a vertebra curls
)

// notAForm is a form past the last: picked.
const notAForm = 9

// vertebraNames is the column, head to tail.
var vertebraNames = []string{"vertebra-1", "vertebra-2", "vertebra-3",
	"vertebra-4"}

// origin is the skull's joint.
var origin = maths.Vec{}

// body is the test body's skeleton.
func body(test *testing.T) *skeleton.Skeleton {
	test.Helper()
	bones := skeleton.New()
	front := maths.V(skullReach, 0, 0)
	must(test, bones.Add("skull", "", origin, front, boneThickness,
		boneThickness))
	parent := "skull"
	for i, name := range vertebraNames {
		head := maths.V(-behind(i), 0, 0)
		tail := head.Sub(maths.V(vertebraSpan, 0, 0))
		must(test, bones.Add(name, parent, head, tail, boneThickness,
			boneThickness))
		parent = name
	}
	return bones
}

// behind is how far back of the origin vertebra i's head lies.
func behind(i int) float64 { return vertebraSpan * float64(i) }

// must fails the test on an error.
func must(test *testing.T, err error) {
	test.Helper()
	if err != nil {
		test.Fatal(err)
	}
}

// same fails the test unless every bone's head and tail lie in the same
// place in both poses.
func same(test *testing.T, bones *skeleton.Skeleton, got,
	want skeleton.Pose,
) {
	test.Helper()
	gotFrames, wantFrames := bones.Frames(got), bones.Frames(want)
	for i := range bones.Len() {
		bone := bones.Bone(i)
		for _, rest := range []maths.Vec{bone.Head(), bone.Tail()} {
			moved := gotFrames[i].Apply(rest)
			expected := wantFrames[i].Apply(rest)
			if moved.Sub(expected).Len() > nearEnough {
				test.Fatalf("%s: %v, want %v", bone.Name(), moved, expected)
			}
		}
	}
}

// orcaEnvelope eases from no bending at the origin to full at orcaFull,
// as orcaStep does.
func orcaEnvelope(behind float64) float64 {
	share := math.Max(0, math.Min(1, behind/orcaFull))
	return share * share * (3 - 2*share)
}

// TestTurningIsTheOrcaBeat checks a turning wave is orcaStroke: each
// joint turned about +z by the beat times its share times a sine.
func TestTurningIsTheOrcaBeat(test *testing.T) {
	bones := body(test)
	swim, err := wave.New(bones, vertebraNames, wave.Wave{Form: wave.Turning,
		Axis: maths.ZAxis, Amplitude: orcaTurn, Lag: orcaLag, Beats: beats,
		Phase: phase, Envelope: orcaEnvelope})
	must(test, err)
	now := phase + fullTurn*beats*moment.Seconds()
	want := skeleton.Pose{}
	for i, name := range vertebraNames {
		angle := orcaTurn * orcaEnvelope(behind(i)) *
			math.Sin(now-orcaLag*behind(i))
		want = want.With(name, skeleton.NewTurn(maths.ZAxis, angle))
	}
	same(test, bones, swim.At(moment), want)
}

// mosasaurEnvelope is the square of the share of the bending span.
func mosasaurEnvelope(behind float64) float64 {
	share := behind / mosasaurSpan
	return share * share
}

// mosasaurPose is start with each vertebra turned about +y by the change
// in the mosasaur's angle from the one ahead, as its rig turns them.
func mosasaurPose(start skeleton.Pose, now float64) skeleton.Pose {
	previous := 0.
	for i, name := range vertebraNames {
		share := behind(i) / mosasaurSpan
		angle := mosasaurAmplitude * mosasaurEnvelope(behind(i)) *
			math.Sin(now-mosasaurLag*share)
		turn := skeleton.NewTurn(maths.YAxis, angle-previous)
		start = start.Compose(name, turn)
		previous = angle
	}
	return start
}

// mosasaur is the mosasaur's angle as a heading wave on the test body.
func mosasaur(test *testing.T, bones *skeleton.Skeleton) *wave.Swim {
	test.Helper()
	swim, err := wave.New(bones, vertebraNames, wave.Wave{Form: wave.Heading,
		Axis: maths.YAxis, Amplitude: mosasaurAmplitude,
		Lag: mosasaurLag / mosasaurSpan, Beats: beats, Phase: phase,
		Envelope: mosasaurEnvelope})
	must(test, err)
	return swim
}

// TestHeadingIsTheMosasaurAngle checks a heading wave is SwimAngle: each
// joint turned by the change of heading from the joint ahead.
func TestHeadingIsTheMosasaurAngle(test *testing.T) {
	bones := body(test)
	swim := mosasaur(test, bones)
	now := swim.PhaseAt(moment)
	same(test, bones, swim.At(moment), mosasaurPose(skeleton.Pose{}, now))
}

// fishBend is how far along its bending part a point behind metres back
// of the fish's nose lies, from zero where bending begins.
func fishBend(behind float64) float64 {
	return math.Max(0, (behind/fishLength-fishBendFrom)/(1-fishBendFrom))
}

// fishGrow is the fish's envelope behind metres back of its nose.
func fishGrow(behind float64) float64 {
	bend := fishBend(behind)
	return fishRecoil + (1-fishRecoil)*bend*bend
}

// fishSlope is the fish's heading behind metres back, worked out by
// hand: the arctangent of the sway's derivative.
func fishSlope(behind, now float64) float64 {
	lag := fullTurn / (fishWavelength * fishLength)
	growth := (1 - fishRecoil) * 2 * fishBend(behind) /
		(fishLength * (1 - fishBendFrom))
	swing := lag*behind - now
	return math.Atan(fishAmplitude * fishLength * (growth*math.Sin(swing) +
		fishGrow(behind)*lag*math.Cos(swing)))
}

// TestSwayIsTheFishSlope checks a sway wave whose first joint is the
// skull is strokeAt: the whole fish carried by the head's recoil, each
// vertebra turned by the change of slope.
func TestSwayIsTheFishSlope(test *testing.T) {
	bones := body(test)
	names := append([]string{"skull"}, vertebraNames...)
	swim, err := wave.New(bones, names, wave.Wave{Form: wave.Sway,
		Axis: maths.YAxis, Amplitude: -fishAmplitude * fishLength,
		Lag: fullTurn / (fishWavelength * fishLength), Beats: beats,
		Phase: phase, Envelope: fishGrow})
	must(test, err)
	now := swim.PhaseAt(moment)
	previous := fishSlope(0, now)
	recoil := skeleton.TurnAbout(origin, maths.YAxis, previous)
	want := skeleton.Pose{}.Carried(recoil)
	for i, name := range vertebraNames {
		turn := fishSlope(behind(i), now)
		want = want.With(name, skeleton.NewTurn(maths.YAxis, turn-previous))
		previous = turn
	}
	same(test, bones, swim.At(moment), want)
}

// pliosaur is a trunk with a fore and a hind flipper each side.
func pliosaur(test *testing.T) *skeleton.Skeleton {
	test.Helper()
	bones := skeleton.New()
	must(test, bones.Add("trunk", "", maths.V(foreX, 0, 0),
		maths.V(hindX, 0, 0), boneThickness, boneThickness))
	for side, sign := range map[string]float64{"right": 1, "left": -1} {
		for place, x := range map[string]float64{"fore": foreX,
			"hind": hindX} {
			root := maths.V(x, 0, sign*flipperOut)
			tip := maths.V(x, 0, sign*flipperTip)
			must(test, bones.Add(side+"-"+place, "trunk", root, tip,
				boneThickness, boneThickness))
		}
	}
	return bones
}

// flipperEnvelope is the fore flippers' whole beat, and the hind's share
// of it behind them.
func flipperEnvelope(behind float64) float64 {
	if behind < apart {
		return 1
	}
	return hindBeat / foreBeat
}

// flippers is one side's flippers as a turning wave about axis.
func flippers(test *testing.T, bones *skeleton.Skeleton, side string,
	axis maths.Vec,
) *wave.Swim {
	test.Helper()
	swim, err := wave.New(bones, []string{side + "-fore", side + "-hind"},
		wave.Wave{Form: wave.Turning, Axis: axis, Origin: foreX,
			Amplitude: foreBeat, Lag: -hindLead / apart, Beats: beats,
			Phase: phase, Envelope: flipperEnvelope})
	must(test, err)
	return swim
}

// TestPliosaurFlippersAreTwoWaves checks the pliosaur's rigid body and
// beating flippers as two turning waves, one each side, the hind leading.
func TestPliosaurFlippersAreTwoWaves(test *testing.T) {
	bones := pliosaur(test)
	right := flippers(test, bones, "right", maths.XAxis.Scale(-1))
	left := flippers(test, bones, "left", maths.XAxis)
	got := left.Onto(right.At(moment), moment)
	now := right.PhaseAt(moment)
	fore, hind := foreBeat*math.Sin(now), hindBeat*math.Sin(now+hindLead)
	want := skeleton.Pose{}.
		With("right-fore", skeleton.NewTurn(maths.XAxis, -fore)).
		With("right-hind", skeleton.NewTurn(maths.XAxis, -hind)).
		With("left-fore", skeleton.NewTurn(maths.XAxis, fore)).
		With("left-hind", skeleton.NewTurn(maths.XAxis, hind))
	same(test, bones, got, want)
	at, _ := bones.Find("right-fore")
	tip := bones.Frames(got)[at].Apply(bones.Bone(at).Tail())
	rise := (flipperTip - flipperOut) * math.Sin(fore)
	if math.Abs(tip.Y-rise) > nearEnough {
		test.Fatalf("right fore tip at %v, want height %v", tip, rise)
	}
}

// TestOntoKeepsTheCarriedRoot checks a swim turned onto another pose
// composes with each joint's turn and keeps the pose's root, as a
// spy-hop's carried body would be kept.
func TestOntoKeepsTheCarriedRoot(test *testing.T) {
	bones := body(test)
	swim := mosasaur(test, bones)
	pivot := maths.V(skullReach, 0, 0)
	tilt := skeleton.TurnAbout(pivot, maths.ZAxis, spyHopTilt)
	curl := skeleton.NewTurn(maths.ZAxis, spyHopCurl)
	start := skeleton.Pose{}.Carried(tilt).With("vertebra-2", curl)
	want := mosasaurPose(start, swim.PhaseAt(moment))
	same(test, bones, swim.Onto(start, moment), want)
}

// flat bends every joint fully.
func flat(float64) float64 { return 1 }

// TestBendFollowsPhaseAndAmplitude checks Bend at the moment's phase and
// a doubled amplitude is the wave made with that amplitude.
func TestBendFollowsPhaseAndAmplitude(test *testing.T) {
	bones := body(test)
	made := wave.Wave{Form: wave.Heading, Axis: maths.YAxis,
		Amplitude: mosasaurAmplitude, Lag: mosasaurLag, Beats: beats,
		Phase: phase, Envelope: flat}
	swim, err := wave.New(bones, vertebraNames, made)
	must(test, err)
	made.Amplitude *= 2
	harder, err := wave.New(bones, vertebraNames, made)
	must(test, err)
	now := swim.PhaseAt(moment)
	got := swim.Bend(skeleton.Pose{}, now, made.Amplitude)
	same(test, bones, got, harder.At(moment))
	if want := phase + fullTurn*beats*moment.Seconds(); now != want {
		test.Fatalf("phase %v, want %v", now, want)
	}
}

// still bends no joint at all.
func still(float64) float64 { return 0 }

// TestNoEnvelopeLeavesRest checks a wave whose envelope is nowhere more
// than zero leaves the body at rest at any moment.
func TestNoEnvelopeLeavesRest(test *testing.T) {
	bones := body(test)
	swim, err := wave.New(bones, vertebraNames, wave.Wave{Form: wave.Sway,
		Axis: maths.YAxis, Amplitude: fishAmplitude, Lag: orcaLag,
		Beats: beats, Phase: phase, Envelope: still})
	must(test, err)
	same(test, bones, swim.At(moment), skeleton.Pose{})
}

// TestNewRefusesAnUnknownBone checks a name not on the skeleton is
// refused as no such bone, and nothing comes back beside the error.
func TestNewRefusesAnUnknownBone(test *testing.T) {
	swim, err := wave.New(body(test), []string{"vertebra-9"},
		wave.Wave{Form: wave.Turning, Axis: maths.ZAxis, Envelope: flat})
	if !errors.Is(err, skeleton.ErrNoBone) || swim != nil {
		test.Fatalf("got %v and %v, want %v", swim, err,
			skeleton.ErrNoBone)
	}
}

// TestNewRefusesNoSkeleton is the anti-test: no skeleton is refused as
// no such bone, and nothing comes back beside the error.
func TestNewRefusesNoSkeleton(test *testing.T) {
	swim, err := wave.New(nil, vertebraNames,
		wave.Wave{Form: wave.Turning, Axis: maths.ZAxis, Envelope: flat})
	if !errors.Is(err, skeleton.ErrNoBone) || swim != nil {
		test.Fatalf("got %v and %v, want %v", swim, err,
			skeleton.ErrNoBone)
	}
}

// unsaid is a wave refused for the reason its name gives.
type unsaid struct {
	name  string
	names []string
	made  wave.Wave
}

// unsaidWaves are waves each missing one thing a wave must say.
func unsaidWaves() []unsaid {
	said := wave.Wave{Form: wave.Turning, Axis: maths.ZAxis, Envelope: flat}
	noForm, pastForms, noAxis := said, said, said
	notANumber, endless, noEnvelope := said, said, said
	noForm.Form = 0
	pastForms.Form = notAForm
	noAxis.Axis = maths.Vec{}
	notANumber.Axis.X = math.NaN()
	endless.Lag = math.Inf(1)
	noEnvelope.Envelope = nil
	return []unsaid{{"no joints", nil, said},
		{"no form", vertebraNames, noForm},
		{"past the forms", vertebraNames, pastForms},
		{"no axis", vertebraNames, noAxis},
		{"axis not a number", vertebraNames, notANumber},
		{"endless lag", vertebraNames, endless},
		{"no envelope", vertebraNames, noEnvelope}}
}

// TestNewRefusesAnUnsaidWave checks a wave missing its form, its axis,
// its envelope or its joints, or with a number not finite, is refused.
func TestNewRefusesAnUnsaidWave(test *testing.T) {
	for _, each := range unsaidWaves() {
		_, err := wave.New(body(test), each.names, each.made)
		if !errors.Is(err, wave.ErrWave) {
			test.Errorf("%s: got %v, want %v", each.name, err, wave.ErrWave)
		}
	}
}

// TestNewRefusesJointsOutOfOrder checks a heading wave whose joints do
// not run head to tail down the skeleton is refused.
func TestNewRefusesJointsOutOfOrder(test *testing.T) {
	_, err := wave.New(body(test), []string{"vertebra-2", "vertebra-1"},
		wave.Wave{Form: wave.Heading, Axis: maths.YAxis, Envelope: flat})
	if !errors.Is(err, wave.ErrWave) {
		test.Fatalf("got %v, want %v", err, wave.ErrWave)
	}
}
