# goldens

What a test compares against: reference pictures, tables, expected
numbers and the authored scenes a test reads. Each folder is named for
what it tests. They moved here from slayer's `improv` on 2026-12-10;
slayer's `git log` has where each stood.

- `walk/marker`, `walk/pinhole`: a set, its places and the masks of its
  stills, for `improv/walk` and the films that borrow its fixture.
- `orbital`: the far view's `far-cells.golden`, its numbers and refusals.
  The orbital's test has an `-update` flag that rewrites the golden here.
- `searching`: the genome storage digests.
- `pan`: one dark still and a one-bar script over it.
- `moonlake`: the test score and cue sheet shared by `show` and `cueshow`.
- `fire-support`: six fire scenes; two are read as the plant-scene
  baseline by slayer's session tests.
- `cloudsea`: the corrected cloud-sea scene, its places and its script.

A test names the assets repository by SLAYER_ASSETS (the `assets` setting
in a settings file; under go test there is none). With it unset the test
says so and stops.
