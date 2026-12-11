package wave

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// Form is what a wave's sine says at each joint. The zero Form is
// refused, so a wave always says which it is.
type Form uint8

// The forms a swim wave takes.
const (
	unsaid  Form = iota // refused: a wave says its form
	Turning             // each joint's own turn, in radians
	Heading             // the body line's heading, turned by its change
	Sway                // the body line's sideways place, metres
)

// Envelope is the share of the amplitude at a joint behind metres back
// from the wave's origin: zero where the body does not bend, growing
// toward the tail where it bends most.
type Envelope func(behind float64) float64

// Wave is a swim wave's numbers, each one said by its species.
type Wave struct {
	Form      Form
	Axis      maths.Vec // what each joint turns about, in rest space
	Origin    float64   // x at rest from which behind is counted, metres
	Amplitude float64   // the sine's largest value: radians, or metres
	Lag       float64   // phase a joint trails per metre behind, radians
	Beats     float64   // beats a second, each a whole turn of phase
	Phase     float64   // phase at moment zero, radians
	Envelope  Envelope  // how much each joint bends, by its place
}

// Swim is a wave bound to the joints of one skeleton, head to tail.
type Swim struct {
	wave   Wave
	joints []joint
}

// joint is one bending joint: its bone's name and its place behind the
// wave's origin, in metres.
type joint struct {
	name   string
	behind float64
}

// ErrWave is a wave that cannot swim, for a caller to test with
// errors.Is. A bone New cannot find is skeleton.ErrNoBone, wrapped.
var ErrWave = errors.New("wave: a wave that cannot swim")

// fullTurn is the phase of one beat, in radians: defined, a whole turn.
const fullTurn = 2 * math.Pi

// slopeStep is how far either side of a joint a sway's slope is taken,
// in metres: picked, well under the shortest vertebra of a small fish.
const slopeStep = 1e-4

// slopeWidth is the whole width a sway's slope is taken across: defined,
// a step either side.
const slopeWidth = 2 * slopeStep

// New binds wave to the joints at the heads of the bones named names,
// head to tail. A name not on bones, or a wave whose numbers are not
// all said and finite, is refused. For a heading or a sway each joint
// must lie behind the one before it in the skeleton.
//
// No skeleton is refused as no such bone.
func New(bones *skeleton.Skeleton, names []string, wave Wave) (*Swim,
	error,
) {
	if bones == nil {
		return nil, fmt.Errorf("wave: %w: no skeleton",
			skeleton.ErrNoBone)
	}
	if err := wave.check(len(names)); err != nil {
		return nil, err
	}
	swim := &Swim{wave: wave}
	ahead := ""
	for _, name := range names {
		at, found := bones.Find(name)
		if !found {
			return nil, fmt.Errorf("wave: %w: %s",
				skeleton.ErrNoBone, name)
		}
		if wave.Form != Turning && !follows(bones, at, ahead) {
			return nil, fmt.Errorf("%w: %s does not follow %s",
				ErrWave, name, ahead)
		}
		head := bones.Bone(at).Head()
		swim.joints = append(swim.joints, joint{name: name,
			behind: wave.Origin - head.X})
		ahead = name
	}
	return swim, nil
}

// check refuses a wave with no joints, an unsaid form, no axis, a number
// that is not finite, or no envelope.
func (wave Wave) check(joints int) error {
	axis := wave.Axis
	switch {
	case joints == 0:
		return fmt.Errorf("%w: no joints", ErrWave)
	case wave.Form == unsaid || wave.Form > Sway:
		return fmt.Errorf("%w: form %d", ErrWave, wave.Form)
	case !finite(axis.X, axis.Y, axis.Z), axis.Len() == 0:
		return fmt.Errorf("%w: axis %v", ErrWave, axis)
	case !finite(wave.Origin, wave.Amplitude, wave.Lag, wave.Beats,
		wave.Phase):
		return fmt.Errorf("%w: a number is not finite", ErrWave)
	case wave.Envelope == nil:
		return fmt.Errorf("%w: no envelope", ErrWave)
	}
	return nil
}

// finite reports whether every value is a number and not infinite.
func finite(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}

// follows reports whether the bone at place at lies behind the bone
// named ahead: ahead is its parent, or its parent's, and so on. Every
// bone follows none, the empty name. A root's parent is below zero.
func follows(bones *skeleton.Skeleton, at int, ahead string) bool {
	if ahead == "" {
		return true
	}
	parent := bones.Bone(at).Parent()
	for ; parent >= 0; parent = bones.Bone(parent).Parent() {
		if bones.Bone(parent).Name() == ahead {
			return true
		}
	}
	return false
}

// PhaseAt is the wave's phase at moment at: its phase at zero, advanced
// a whole turn each beat.
func (swim *Swim) PhaseAt(at time.Duration) float64 {
	return swim.wave.Phase + fullTurn*swim.wave.Beats*at.Seconds()
}

// At is the swim at moment at, from rest. Its method value is a pose at
// each moment, as a move or a clip gives.
func (swim *Swim) At(at time.Duration) skeleton.Pose {
	return swim.Onto(skeleton.Pose{}, at)
}

// Onto is pose with the swim at moment at turned onto it.
func (swim *Swim) Onto(pose skeleton.Pose,
	at time.Duration,
) skeleton.Pose {
	return swim.Bend(pose, swim.PhaseAt(at), swim.wave.Amplitude)
}

// Bend is pose with each joint turned by the wave at phase and amplitude,
// after any turn the joint already had; the pose's root stays as it was.
// A caller whose beat rate or size follows speed works out its own phase
// and amplitude and bends here.
func (swim *Swim) Bend(pose skeleton.Pose, phase,
	amplitude float64,
) skeleton.Pose {
	wave := swim.wave
	previous := 0.
	for _, joint := range swim.joints {
		value := wave.heading(joint.behind, phase, amplitude)
		angle := value
		if wave.Form != Turning {
			angle, previous = value-previous, value
		}
		turn := skeleton.NewTurn(wave.Axis, angle)
		pose = pose.Compose(joint.name, turn)
	}
	return pose
}

// sine is the wave's value behind metres back from its origin.
func (wave Wave) sine(behind, phase, amplitude float64) float64 {
	return amplitude * wave.Envelope(behind) *
		math.Sin(phase-wave.Lag*behind)
}

// heading is what the wave turns a joint behind metres back to: the sine
// itself, or for a sway the slope of the sway there.
func (wave Wave) heading(behind, phase, amplitude float64) float64 {
	if wave.Form != Sway {
		return wave.sine(behind, phase, amplitude)
	}
	rise := wave.sine(behind+slopeStep, phase, amplitude) -
		wave.sine(behind-slopeStep, phase, amplitude)
	return math.Atan(rise / slopeWidth)
}
