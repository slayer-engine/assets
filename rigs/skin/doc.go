// Package skin binds points at rest to a skeleton's bones, for any
// species: a skin's vertices, a voxel's middle, a fish in a school. A
// Rule is a binding rule, how one point at rest is held by bones, a
// weight each; skeleton.WeighByRest takes it as a SkinInput's Weigh.
//
// There are three holds and one join. Spine holds a column of bones,
// each holding the points near it along the column with a weight that
// falls off a reach away; a Placing says how a point is placed along
// the column, by an axis or onto its line.
//
// Stiff holds every point by one bone, as a flipper or a paddle is
// held. Nearness is the skeleton's own.
//
// Blend joins two rules by a Share, how far a point belongs to the
// second: a limb is Blend(trunk, Stiff(humerus), share), eased into the
// body where the share falls from one to zero. Near is a share by
// distance from a limb's line, so points deep in the body bind too.
//
// Everything is asked at rest, in the body's rest space: metres, +y up,
// the nose along +x and the right side along +z. A rule is worked out
// once a point, when binding; nothing here runs per moment.
package skin
