package skin

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/manufactory/bioforms/skeleton"
	"github.com/slayer-engine/scrith/maths"
)

// ErrPlacing is a column that does not say how it places a point, an
// axis that is no direction, or bones that do not run along its axis:
// one with no run along it, or one that doubles back. A caller tests
// for it with errors.Is.
var ErrPlacing = errors.New("skin: a column needs a placing")

// Placing is how a column places a point along itself, which decides
// which bones hold it. The zero Placing is refused, so a column always
// says which it is.
//
// ByAxis places a point by its component along a direction, as slayer's
// mammals.AxialHold places it by its x: the column is measured along
// that axis, each bone by its run along it. It is the right choice for
// a body held to one axis, the orca's.
//
// OntoTheLine places a point where it comes nearest the line through the
// bones' middles, and measures along the line. It is the right choice
// for a column bent a good deal, a tail that curls, where the axis would
// lie about how far along a point is.
type Placing struct {
	axis maths.Vec
	line bool
}

// ByAxis is placing a point by its component along axis, in the body's
// rest space. The column's bones must run along it, front to back or
// the other way about; the axis need not be a unit.
func ByAxis(axis maths.Vec) Placing { return Placing{axis: axis} }

// OntoTheLine is placing a point where the line through the middles of
// a column's bones comes nearest it.
func OntoTheLine() Placing { return Placing{line: true} }

// said is the placing with its axis made a unit, or ErrPlacing for one
// not said: no axis, or an axis that is not a finite direction.
func (placing Placing) said() (Placing, error) {
	if placing.line {
		return placing, nil
	}
	length := placing.axis.Len()
	if !(length > none) || math.IsInf(length, 1) {
		return placing, fmt.Errorf("%w: axis %v", ErrPlacing,
			placing.axis)
	}
	placing.axis = placing.axis.Unit()
	return placing, nil
}

// span is how long a bone is for the placing: its length on the line,
// its run along the axis by the axis.
func (placing Placing) span(bone skeleton.Bone) float64 {
	if placing.line {
		return bone.Length()
	}
	return math.Abs(bone.Tail().Sub(bone.Head()).Dot(placing.axis))
}

// gap is how far on from one middle the next lies for the placing,
// forward being the axis turned to run front to back. It is negative
// where the next doubles back along the axis.
func (placing Placing) gap(from, to, forward maths.Vec) float64 {
	if placing.line {
		return to.Sub(from).Len()
	}
	return to.Sub(from).Dot(forward)
}

// locate is how far along the column from its first middle a point
// lies for the placing, in the units of gap.
func (held column) locate(rest maths.Vec) float64 {
	if held.placing.line {
		along, _ := nearestOnLine(rest, held.line)
		return along
	}
	return rest.Sub(held.line[0]).Dot(held.forward)
}
