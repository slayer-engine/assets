# Author portable scenes

Keep the set, its jobs, and its local dependencies together. A collection
can have a README with the entry points, named views, units, sources,
and a record of the hardware or external data it needs.

## File types

| Input | Role |
| --- | --- |
| Ecosystem YAML | Scene geometry, placement, film, cameras, and lighting |
| Job YAML | A render request with a scene, camera, timing, and outputs |
| Profile or asset | Local model data or geometry referenced by a scene |
| `sources.yaml` | Published source references and pinned digests |
| `.yaz` | Current ZIP Vaults container for an authored document and its assets |
| Film plan | A screenplay with shot timing, score, and sidecars |

Use the matching schema and normal command for each file type. A profile,
flow sidecar, or legacy study spec may be YAML without being a standalone
Slayer set.

## Dependencies

- Keep paths relative to the declaration that reads them. When moving a
  directory, check its job-to-set paths, set-to-asset paths, and any
  libraries referenced by the assets.
- Keep a voxel or glTF import beside its set or under it. Slayer
  refuses one that is above its set, so those files stay in the folders
  of their sets and not in `models/`.
- Name a plant, animal or alga by its species and leave `file` out; the
  registry builds it. Name a gadget assembly or engine with
  `name: ge-lm2500` in place of a file. A creature kept here is a
  book, `file: assets:models/...`.
- Preserve source keys, byte digests, licences, coordinate frames, and
  units for measured inputs. Document which measurements are used and
  which parts of the scene are authored.
- Keep render outputs, caches, and externally supplied media out of the
  authored scene directory. Document the expected location and pin for
  media the project requires.
- Keep a Vaults archive alongside its authoring inputs and packager
  when feasible. Rebuild the archive with the paired Slayer version and
  open or assess the rebuilt copy before replacing the tracked file.
