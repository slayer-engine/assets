# Assets

This is the shared data for the Slayer engine: the sets, the models and
the rigs. The engine and its schemas live in the Slayer repository.

## What is here

- `docs/` says how to open, author and maintain what is here. Start at
  `docs/getting-started.md`.
- `sets/` is scenes and places: what Slayer draws. It was its own
  repository and was moved here with its history. Start at
  `sets/README.md`.
- `models/` is things that are drawn inside scenes and reused: a study
  of one animal, one vehicle, one tower. Animals are in the taxa of the
  manufactory, one folder to a species.
- `rigs/` is what makes things move: a Go module, with its own history,
  of skin, voxels, wave and members. Its module path is
  `github.com/slayer-engine/assets/rigs`.
- `icons/` is the application icon: a Go module with the two Miami
  artwork PNGs. Its module path is `github.com/slayer-engine/assets/icons`.
- `goldens/` holds what tests compare against, a folder to a subject;
  tests find it through the `assets` setting. Start at `goldens/README.md`.
- `tools/assess.sh` runs Slayer's assess on one file. It reads the
  `SLAYER` variable for the binary.
