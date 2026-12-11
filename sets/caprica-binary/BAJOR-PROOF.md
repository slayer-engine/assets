# Bajor Caprica render proof

Render the inline [Vaults sample](vaults-authoring-inline.yaz) with its
authored camera and film response. The initial sample SHA-256 is
`7b6796deeb760e291e5ee92f22d2ae6e9e1103b45e630e3377b8f1100fdfbe67`
at Slayer revision `5eb772f4e7a1bd98dda30082851bd086dab096f0`.

| Vaults camera | CPU proof | What to inspect |
| --- | --- | --- |
| `transfer` | First, 320 × 200, 1 sample per pixel | The arc of wind from the bright primary toward the dwarf, plus useful exposure and separation between the stars. |
| `jovian-crown` | Follow-up, 320 × 200, 1 sample per pixel | The hot giant's northern limb and the separation between teal and violet. The wisps are illuminated scattering volumes. |
| `underwater` | Separate exposure study | Prior CPU proof #950 used exposure 0.02. The inline sample defaults to 0.00006. A matched comparison needs a separate package with the exposure amended or an explicit supported film override. The water is an artificial tank. |

Use elapsed time zero. The populated scene includes distant lights, wind
volumes, and body-relative geometry. The earlier CPU assessment reported
1,165 things and 5,178,832 faces even for `transfer`. Give the small first
proof a ten-minute queue timeout, then check the actual scene receipt and
runtime before increasing resolution or sampling. Catalogue scope visits
describe the selected camera's context. The first draw uses the complete
authored scene.

## Isolated Azazel submission

Use a unique local queue and render root when the shared queue is paused.
Use one CPU attempt with two workers and leave default pressure and disk safeguards in
effect. Azazel samples the host and locks its own queue independently
of Game's build and test lanes. This proof requests no GPU work.

Set the shell variables in the example to absolute paths. `WORKTREE` is
the checkout with the direct .yaz renderer and `SLAYER` is a copy of its
Game-built binary kept at a revision-specific path. `AZAZEL` is the
Game-built queue client. `RUN` is a new private run directory.
`PUBLISH_ROOT` is the existing render gallery's root.

```sh
export SLAYER_CACHE="$RUN/cache"
camera=transfer
package="$RUN/caprica-bajor-inline.yaz"
folder="frames/$(date +%F)-bajor-caprica-$camera-$(basename "$RUN")"
queue="$RUN/queue"
render_root="$RUN/renders"
output_folder="$render_root/$folder"
request="$RUN/$camera.yaml"

mkdir -p "$output_folder" "$SLAYER_CACHE"
cp "$WORKTREE/sets/caprica-binary/vaults-authoring-inline.yaz" "$package"

cat > "$request" <<EOF_REQUEST
agent: render-submitter
key: bajor-caprica-$camera-v1
command: "$SLAYER"
args:
  - draw
  - "$package"
  - --camera
  - "$camera"
  - --renderer
  - cpu
  - --width
  - "320"
  - --height
  - "200"
  - --rays
  - "1"
  - --fresh
  - --out
  - "$output_folder/$camera.png"
directory: "$RUN"
inputs:
  - "$package"
environment:
  SLAYER_RENDERS: "$render_root"
  SLAYER_CACHE: "$SLAYER_CACHE"
  SLAYER_CONFIG: "$RUN/no-personal-config"
  SLAYER_SHELF: ""
  SLAYER_CPU_WORKERS: "2"
lane: render
timeout_seconds: 600
pictures: 1
EOF_REQUEST

"$AZAZEL" init --queue "$queue"
"$AZAZEL" tune --queue "$queue" --cpu-jobs 1
"$AZAZEL" submit --queue "$queue" "$request"
"$AZAZEL" work --queue "$queue" --renders "$render_root"
"$AZAZEL" status --queue "$queue" > "$RUN/queue-status.json"
```

Keep the acknowledgement, final status, request, command and package
SHA-256, full renderer revision and frame SHA-256 with the result.
Record the exact camera alias, authored epoch, and resolved settings.
A separate optional Vaults inspect receipt can record its database
revision and stable IDs. Use elapsed time zero and leave orbital preview
off so the inspection and renderer refer to the same epoch. The
inline package holds the authored profile bytes, so the Azazel request
declares that file as the scene input.

After queue success, decode and inspect the PNG and verify its dimensions
before sharing. The worker writes a private folder page, gallery and
Barkeep progress line. To publish the verified still to the existing
gallery, stage the receipt and PNG in a temporary sibling directory on
the same filesystem and rename it to the new `$PUBLISH_ROOT/$folder`.
Then run `azazel publish --renders "$PUBLISH_ROOT" --folder "$folder"
--pictures 1` while the shared publisher is idle. The one-shot publisher
respects another writer's fresh Barkeep progress line. Keep the private
queue and logs with the receipt.

For live progress in an existing Barkeep display, set
`render_root="$PUBLISH_ROOT"` before constructing the output and request.
Do this only while no other publisher is serving that gallery root.
The isolated queue then publishes the new folder, the gallery and the
shared Barkeep line itself. The publisher leaves a fresh line owned by
another writer in place. This exposes the folder while the proof runs.
Verify the completed image and receipt in that folder after success.

## Completed proofs

Both stills ran from the inline archive with Slayer revision `bc58c1131`
and published through the isolated Azazel queue to the render gallery.

- **Transfer** used the original archive at exposure 0.00006. CPU job 1
  succeeded in 319.781 seconds at 320 × 200 with one sample per pixel.
  The two stars appear as points, and the wind arc is too dark to read.
  The PNG SHA-256 is
  `3da316a93eb29ceb43fdfea58a120a4d9c5235816cb324a030b4df6866d17ce6`.
  Gallery folder `2026-11-28-bajor-caprica-transfer-9BezIdbR`.
- **Underwater** used a derivative of the original archive. Change the
  embedded populated set's `scene.film.exposure` from `0.00006` to
  `0.02` and update that asset's SHA-256. Preserve the other decompressed
  YAML bytes, including all embedded profiles. Write one gzip member
  with no filename or timestamp. The new set SHA-256 is
  `18df3df270ee01357b7acd4dddff1a6690a921c691ccd347f0f7089d64f32a37` and
  the derivative archive SHA-256 is
  `94cbabf1bc50ce59a5a28bad34e66512774442291b9181e855580367134f9582`.
  CPU job 2 succeeded in 20.638 seconds at 200 × 112 with one sample per
  pixel. Its PNG is byte-for-byte identical to the prior native YAML
  still from Azazel job 950. Both PNGs have SHA-256
  `ac73a5f241620689f86545c975d71e36c194e65ca79e0a242028343e11c9d87f`.
  Gallery folder `2026-11-28-bajor-caprica-underwater-0p02-9BezIdbR`
  includes the derivative archive and its generation script.
