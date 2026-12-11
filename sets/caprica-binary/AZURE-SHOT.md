# Azure local-shot plan

This is a construction plan, not a rendered scene. The brief calls for
roughly a dozen Hatzegopteryx soaring within Azure's atmosphere with both
suns in the distance. The flying animals, their placement, cloud shapes and the
fictional ability to soar here are artistic choices. The more detailed
Hatzegopteryx model is being adapted separately; no completed flock is asserted.

## Local frame and star directions

For the artistic inputs in `working-system.yaml`, `system-anchor` reports
Azure's generated radius as 46,726,027.1872 m. At the fixed system epoch,
set a local shot's camera at map [0, 0, 0] metres and Azure's centre at
[0, 0, -46725997.1872] metres: the eye is about 30 m inside the generated
gas volume's outer radius. Positions are east, north, up. The translated
primary and companion positions are approximately
[-2991957414000, 0, -46725997.1872] and
[-3438324706130, -1340101720235, -46725997.1872] metres, respectively.
Their angular separation at Azure is about 21.29 degrees, so both geometric
directions fit within a 50-degree view aimed between them. Their actual
visibility and exposure are unrendered, particularly the fainter white
dwarf. Fresno's translated `drop_at` is approximately
[3830375473414, -2214876735866, -46725997.1872] metres. These positions
are a translation and change of unit of the selected system snapshot, not
new star orbits or invented lights.

Give individual animals metre-scale positions around the origin, not
global coordinates near Azure's authored 20-AU position. This protects the
animals' local coordinates from that particular global float32 magnitude,
but does not establish that all surrounding geometry and lighting retain
the needed precision. The pair, its far star lamps and the camera must be
derived from the same source snapshot. Any omitted distant objects or
artistic local fills must be declared; do not silently substitute a
different system.

## Atmosphere and numerical boundaries

The generated giant is a `medium.Giant` volume with no opaque surface:
it is clear outside the radius and density rises smoothly over its depth
below the radius (`scene/bodies/bodies.go` and `scene/medium/medium.go`).
The first 30 m of its roughly 3,738 km density ramp are almost transparent;
being inside this nominal volume does not produce visible close clouds by
itself. Any local blue wisps or haze introduced for composition must be
declared an artistic atmosphere proxy, not asserted to be resolved fluid
weather or a physical simulation. Keep the actual gas medium and avoid
unsupported renderer combinations; whether the eye-inside-volume path and
both stars render correctly remains to be observed.

Azure's centre is still about 46.7 million metres from this eye, where a
global float32 coordinate has roughly four-metre granularity. The sphere's
crossings and the near-edge density still need numerical observation.
Further, the tracer's default secondary-ray offset scales with the combined
reflective scene extent (`trace/stage.go`); keeping distant reflective
Caprica while staging metre-sized animals can make that offset inappropriate.
`thing.World.RayOriginReference` can override the reference internally, but
no set authoring key is presently established. A safe implementation needs a
declared reference or another evidenced local-origin approach; simply adding
the flock to the old global set does not solve the problem. Native/GPU
numeric limits, medium shadows, culling and source exposure must remain
explicit. Do not bypass a renderer refusal to make the picture run.

Candidate shots and visual proxies should be recorded and chosen with the creative lead
and the system draft's author before rendering. No frame, animation, physical
flight or end-to-end precision guarantee is claimed by this plan.


## CPU cloud deck prototype

`working-system-cloud-deck.yaml` keeps the participants of
`working-system.yaml` and adds the V15 finite cloud deck as a metre-space
volume attached to Azure's fixed centre. Its thickness, extinction,
noise and feather width come from the original V15 deck. The new named
camera `azure-cloud-level` uses the V15 eye and look offsets with respect
to Azure. The `transfer` camera remains available from the same file.

Run these staging assessments from the checkout root after building Slayer:

```sh
game run slayer -- assess sets/caprica-binary/working-system-cloud-deck.yaml --renderer cpu --camera azure-cloud-level
game run slayer -- assess sets/caprica-binary/working-system-cloud-deck.yaml --renderer cpu --camera transfer
```

The CPU prototype adds the deck alone. Its lighting comes from the
working system, including the binary. The V15 flock, cue discs, artistic
fill lights and its low-opacity Azure override are absent. The prototype
refuses GPU requests until the precision of the attached deck is
validated on that path. The deck is an authored density field.


## CPU flock prototype

`working-system-flock.yaml` adds the twelve individually placed V15
Hatzegopteryx recipes to the cloud-deck prototype. Both `azure-flock`
and `transfer` are cameras of this one definition. The placements use
the V15 local metre positions and headings lifted into Azure's
fixed-centre frame, with four static poses. The binary, Fresno, Caprica,
Amber, Azure, comets and wisps remain in the scene.

`working-system-flock-preview-job.yaml` asks for a 160 × 100 exact CPU
diagnostic at one sample per pixel, a developed PNG, and separate raw PFM.
The scene inherits the working system's lighting and includes neither
theatrical discs nor the V15's added fill lights. The study coordinates
and static pose are artistic. GPU rendering and moving attachments are
outside this prototype.

## Art-directed CPU flock variant

`working-system-flock-art-directed.yaml` keeps the full staged system and
the actual binary. Its `azure-flock-art-directed` camera sees the same
twelve V15 study recipes in a reblocked formation. The art direction spreads
the actors across the picture at different distances, slants the look down
slightly, and uses a darker cloud tint. Three separately named local spots
provide a warm-neutral key, cool fill and warm rim. They are invented
lights aimed at the flock and do not represent either star. This variant
adds no theatrical star discs.

`working-system-flock-art-directed-job.yaml` requests a 288 × 180 CPU
diagnostic at one sample per pixel, with an explicit print and a separate raw
output. The original CPU proof and its recipe remain available. The animal
and attached cloud routes continue to refuse GPU rendering.

Azazel #937 produced the first art-directed composition. The foremost animal
read clearly, but the upper group competed with the bright stellar region
and the smallest shapes were difficult to distinguish. Azazel #938 used
a lower view, revised spacing and softer front light. Its developed plate
shows twelve separate winged forms above the dark textured deck: four in
the upper band, five in the middle including the foreground animal, and
three in the lower band. Several distant forms lack fine detail at this
resolution, and the clipped stellar region still looks streaked. The
gallery retains both plates with their exact inputs, raw PFM files and
queue receipts.

### Bright chain in the V2 stellar region

Fermat reproduced 19 selected pixels from #938 bit-for-bit. Pixel (100, 25)
hit the companion sphere and (188, 25) hit the primary sphere. Horizontally
interleaved pixels (105, 25) through (178, 25), plus (191, 25), missed
surfaces and picked up light from the wind core and sheath volumes.
At (150, 25) the dominant samples came from core and sheath 05. At
(191, 25) they came from core and sheath 01. The archived ray traces
identify the overlapping bright chain as the authored sequence of
scattering puffs at this viewpoint. They establish the source of the
effect in the CPU path and do not establish the physical fidelity of its
scattering model.

The V3 control renders the same camera, print, flock, clouds, lights,
and stellar geometry. Its only scene parameter change is a 1e-5 grade
on the RGB scattering tint of all 22 wind core and sheath volumes.
Their centres, extents, densities, and shadowing remain in the world.
The grade is an artistic setting of this variant and also dims the
wind in its other cameras. The prior system and V2 recipe retain the
original wind colour.

Azazel #945 finished the V3 control. Pixel (150, 25) fell from RGB
(43.15, 31.27, 52.61) to (0.000432, 0.000313, 0.000526). At the
volume-only lobe (191, 25), RGB fell from (63,880, 35,219, 48,194) to
(0.668, 0.410, 0.599). The foreground actor and lower-cloud samples
matched V2 exactly. Fermat also reproduced the six selected pixels
from the final V3 raw bit-for-bit. The developed image shows two
compact stars in their previous positions, with the primary still
clipped. Twelve winged forms remain separate over the dark cloud
bank at the preview resolution. The gallery retains the V2 and V3
sources, renders, raw files and ray traces.
