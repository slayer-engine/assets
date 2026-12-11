# heard.

A wordless film set to Glass Hour. Two observatories search the sky.
Their signal is answered, and the view pulls back from the instruments to
the beings and structures behind the answer.

The v6 take contains 2,005 rendered frames at 480 × 270 and 6 fps, with
the full score at its original speed. A separate review contains 76
2K stills.

- [Screenplay](SHOOT.md) and [score](MUSIC.md)
- [Measured catalogue positions used in the pullback](CATALOGUE.md)

## Inspect a plan

After building Slayer's commands through Game, use
`bin/searching plan PLAN.yaml` to print the checked cue times without
drawing. [The original edit](shoot.yaml) is an earlier proof plan.
Use the music and score files named by the plan. Its beat grid governs
story cues and camera motion, and its separate scenery clock governs
the passage of days. An excerpt keeps the original frame and audio clock.

`bin/searching --help` lists the producer commands. For queued stills
and sequences, see `doc/azazel.md` in the Slayer checkout. Keep the producer
binary and declared inputs unchanged while queued, and use a fresh output
destination. The `render` action can write PNGs and a movie with the
matching audio interval. `--defer-movie` releases scene resources before
encoding. `--serial` disables draw/output overlap for a comparison.

The [flow study](studies/heard-flow-720.yaml) uses authored paths, luminous
landmarks, and a fictional return destination. It illustrates the answering
pulse. The measured sky catalogue is a separate input.

## Media, catalogues, and the reveal

Use the media and score named by the selected screenplay. The original
`shoot.yaml` expects `b-m-a-s.opus` and `score-b4f2f95a.yaml` alongside it.
The historical `heard-*` studies need their music and score supplied by
the caller in a working copy of the plan. The summit and orbital jobs
that name `../b-m-a-s.opus` expect it in the project's root.

The full and Glass Hour studies refer to the pinned Gaia catalogue under
`$SLAYER_DATA/catalogues/2026-11-14-gaia-previs/`. The summit sets name
their pinned terrain through the source shelf and the local
[`sources.yaml`](sources.yaml).

[`reveal-reference.yaml`](.archive/reveal-reference.yaml) is the archived
84-frame reveal geometry. The renderer and Slayer's tests have no
dependency on it. A `continuous-field` shot normally uses its pinned
star catalogue and procedural field. A screenplay that needs an authored
layer can add `reveal-geometry: {file: path.yaml, sha256: ...}` to that
stage. Use the compact flow sidecar format with `paths`, `landmarks` and
`clouds`. The sidecar path is relative to the screenplay, and the first
path sets the return destination.

## Authored anatomy mesh sharing

Heard's `individual` stages with an `anatomy` plan and its
`authored-multitude` stages share identical component meshes by default.
Materials, placement and animation remain per component. To compare
separate mesh storage, set `share-anatomy-prototypes: false` beside
`kind` in a named Heard stage or film shot. This field is limited to those
two stage forms, and an explicit value changes the job's picture identity.
