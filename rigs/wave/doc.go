// Package wave is the swim wave: the travelling wave of bending that
// swims a body, for any species. It gives a skeleton.Pose for a skeleton
// and a moment, and knows no animal; a species says every number.
//
// A wave is said in the body's rest space: metres, +y up, the nose along
// +x and the right side along +z. A joint's place is how far its head
// lies behind the wave's origin along -x.
//
// The axis is always said: about +z for a cetacean's up-and-down beat,
// about +y for a fish's or a reptile's side to side.
//
// At each joint the wave is a sine: amplitude, times the envelope's share
// there, times sin(phase - lag times behind). With a positive lag the
// bending runs toward the tail as the phase grows.
//
// The form says what that sine is: each joint's own turn, the body
// line's heading, or the body line's sideways sway in metres.
//
// A swim composes with any other pose, turn after turn, and keeps the
// pose's carried root, so a body can swim while it spy-hops or breaches.
// Bend takes the phase and amplitude worked out elsewhere, so the beat
// rate and the beat's size can follow speed.
package wave
