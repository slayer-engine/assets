# Open and draw scenes

You need a Slayer checkout or compatible build and a local checkout of
the assets repository. Scenes are in its `sets/` directory and studies
of single things are in `models/`.

The Slayer version needs to support the schema, recipes, and renderer
named by the project. Record both Git revisions for a render you want
to reproduce.

From the Slayer checkout, for an example with no separate job file:

```sh
export SLAYER_SETS=/absolute/path/to/assets/sets
game build slayer
game run slayer -- assess "$SLAYER_SETS/fizz.yaml"
game run slayer -- draw "$SLAYER_SETS/fizz.yaml" --out /tmp/slayer-fizz.png
```

Use the project README where one exists. It describes the useful
cameras, required sources, and limits of its studies. Give multi-camera
sets the camera name explicitly. Job files can select a set and override
its film, camera, and output settings.

Ferruccio's Examples menu can browse a configured local checkout.
Set `SLAYER_SETS` or put `sets /absolute/path/to/assets/sets` in
Slayer's settings file. Companion examples open as drafts and can be
saved to a new file.

The catalogue of procedural kinds comes from the Slayer build paired
with Ferruccio.

## Settings and inputs

| Setting | Purpose |
| --- | --- |
| `SLAYER_SETS` | The `sets/` directory of the assets checkout |
| `SLAYER_SHELF` | The source shelf for pinned terrain and other cited material |
| `SLAYER_DATA` | External scene inputs, such as a pinned star catalogue |
| `SLAYER_CACHE` | Reusable renderer work, separate from authored files |

Use absolute paths for these settings. Scenes with terrain, catalogues,
audio, or imports can require extra data. If assessment names a missing
source, check the specified source and its pin. If a scene requests a
native renderer, use a compatible device and toolchain.
