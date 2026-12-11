# slayer-rigs: the brief

Written 2026-12-08 from the words of that day. Read it whole before
writing anything here.

## The direction

Slayer has worked from first principles: the maths and physics of light,
with ray tracing almost incidental.

Beside that it is growing a second interface, less rigorous and made for
animation and art: bodies that move, pictures that are painted, voxels
that can be told what to do. It adds to slayer; it changes nothing there.

This repository holds the animating half of that work. Slayer keeps its
primitives: the skeleton (`bioforms/skeleton`), the voxel grid and voxset
(`scene/voxel`), the meshes and the tracer.

Rigs import slayer; slayer never imports rigs. Rigged animals live here
too, so slayer carries none of their weight.

## What the rest of the work is

The same direction has already brought these, in slayer's
`doc/painting-review/brief.md`, which is read here too:

- Painting: paint replaces light.
  - A gamut of hue families, stratified by family.
  - Hands and their strokes; splabs, the shaped, sized, pigmented mark.
  - An impressionist manner, kept as a recipe.
- Extants: one picture cut into ray3d, voxel and sextant regions;
  sextants are a stylizing interface drawn after the frame.
- Voxels:
  - A cast's voxels are a share of the thing.
  - Cut kinds (wedge, pyramid, notch), and Gaussians to come.
  - A cast by faces keeps parts thinner than a voxel.
  - Voxsets: their grid at rest, apart by a motion, each voxel keeping
    its size, kind, paint and turn.

## Voxels are a primary concern

Slayer began with parametric shapes, and parametrics have reached their
limit. Any rigged body must turn into voxels at will, and a picture must
cut between the two without the body moving.

The orca does this now: cast once at rest, each voxel bound to the
skeleton as the skin is, so it stands where the skin stands.

The voxels of a voxset are addressable, as the fish of a school are. The
exploding orca opened into a cloud of voxels and came home; a voxel
cloud and a school are the same kind of thing, members each told what to
do.

Design every interface here so a voxel, a fish and a whole body can be
driven by the same means.

## This round: three interfaces

Three packages, one author each, each on its own branch. Lift what is
general out of the code named under each, and leave species out of the
packages.

### `wave`: the swim wave

The travelling wave of bending that swims a body, for any species.
Today there are five, written apart:

- the orca's `orcaStroke`, slayer
  `manufacture/animals/vertebrates/mammals/whales/orca_pose.go`;
- the fish's, `manufacture/animals/vertebrates/fishes/fish_pose.go`,
  and the time-driven `strokeAt` on a salt-mollusc review branch of
  slayer's road;
- the mosasaur's `SwimAngle`, `bioforms/mosasaurus/swim.go` on that
  branch;
- purussaurus's, `.../reptiles/crocodylians/purussaurus.go`;
- the pliosaur's, `.../reptiles/pliosaurs/baseline.go`.

### `skin`: binding to bones

How points of a skin, or any point at rest, are bound to a skeleton's
bones, for any species. Today:

- slayer's `mammals.AxialHold`, `.../mammals/binding.go`;
- the orca's `orcaBind` and its flipper share, `whales/orca_pose.go`;
- the mosasaur's `carryAxial`, `bindPaddle` and `socketReach`,
  `manufacture/mosasaur_skin_rig.go` and `manufacture/mosasaur_swim.go`
  on that branch;
- the skeleton's own `Nearness`.

### `voxels`: voxels bound to bones

Any rigged body cast at rest into a voxset whose voxels ride its
skeleton, posed by any pose, and addressable as members. Today:

- the orca's `Profile.Voxels` and `Performing`, `whales/orca_voxels.go`;
- the fish's `fish_voxel.go` on that branch;
- slayer's `scene/voxel`: `Casting`, `Set`, `Pose` with its `Turn`,
  `Apart`.

### After this round

The orca, mosasaur, purussaurus, pliosaur and fish come into rigs as
species built on these three, with moves (the orca's `Perform`, a move a
function of time) and schools.

## Where the three meet

They meet only in slayer's own types, so each can be written without the
others.

- A pose is a `skeleton.Pose`. `wave` gives one for a body and a moment;
  a move or a clip gives the same, and they compose by `Pose.Compose`
  and `Pose.Carried`.
- A binding rule is a weighing of a rest point,
  `func(rest maths.Vec) []skeleton.Influence`, the form
  `skeleton.SkinInput.Weigh` takes. `skin` gives rules of that form;
  `voxels` binds voxel middles with one.
- A voxset is a `voxel.Set`, its motion a `voxel.Motion`. `voxels` gives
  sets whose motion is the rig's, and a way to add a member's own
  motion on top: blowing apart, a cloud, a flock.
- Time is a `time.Duration` from the start. Motion is a function of the
  moment wherever it can be, worked out once a moment, not per point.

Settle names and shapes with each other over SendMessage as you go, so
the three read as one interface: the same words for the same things, the
same order of arguments, errors made the same way.

## The body's space

A body's rest space is slayer's: metres, +y up (`maths.Up`), and for an
animal the nose along +x and its right side along +z.

A cetacean beats its tail up and down, turning joints about +z; a fish
or a reptile sweeps side to side, about +y. Neither is the default: the
axis is always said.

## How to work

- The order of work:
  - a doc of what you will do; struct definitions; function definitions;
  - unit tests; anti-tests; methods; the functions that use them;
  - lints; tests toward full coverage; then check it does what you said.
- Slayer's style: plain words in comments, whole words in names, every
  chosen number commented as chosen, no unreachable branch, generated
  mocks for a new seam, go 1.27.
- Lint with the signed game, with `GAME_HOME` set and `GOWORK=off` on
  every call. Add no lint and no sweep.
- Run the project's hit finder over your package before handing back,
  and leave it next to no hits.
- Tests are written beside the code. Build and vet as you go; run your
  own new tests once, by name, at the end. Never run a suite: the
  tests are run when the work merges.
- Commit in plain words, no trailers, to your branch, and push it to the
  road. Never write in another person's tree; read slayer's road
  branches from a clone of your own.
