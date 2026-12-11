# Caprica city at the authored epoch

[The opt-in system set](working-system-city-epoch.yaml) adds one
10,000-building city, its 6 km square footing and a named local camera
to the [Azure flock system variant](working-system-flock.yaml). Its
city uses the first placement's seed and heading from the
[local basin trial](population/basin.yaml). The original system bodies,
stars, emitters, volumes and flock remain in the opt-in set. It duplicates
an earlier flock-system snapshot. Later optics and art-directed Azure
changes do not flow into this file automatically. A shared system
definition is still needed to eliminate that drift.

The city and pad use metre offsets from Caprica's centre, with axes
aligned to the system. Caprica's centre is obtained from the same
drop-relative orbit as its rendered body at scene time zero. The binary
keeps its authored four-year epoch. For the close camera the renderer
translates the entire world to the eye and converts the city's metre
model into the system's units. The pad's 6,550 km up offset is an authored
elevated test footing. There is no terrain contact, geographic datum,
water or terrain-derived city placement here.

The orbital anchor is CPU-only and accepts a fixed still at scene time
zero. Nonzero scene times, films, moving cameras and shutters are refused.
This does not supply a rotating tangent frame or motion with Caprica.
Cloud decks still use their previous fixed-centre-only contract. The
existing habitat and shoal sets are separate and do not import water or
schools into this system.

```sh
game run slayer -- assess sets/caprica-binary/working-system-city-epoch-job.yaml --census out/caprica-city-epoch/local-census.json
game run slayer -- assess sets/caprica-binary/working-system-city-epoch-job.yaml --camera transfer --census out/caprica-city-epoch/transfer-census.json
```

Both assessed views staged 1,043 things and 2,993,608 faces. Tests
compare system membership and the pad and city anchors before and after
the local translation, with a one-millimetre tolerance. The city is about
6.9 km from the local eye. At the transfer camera's roughly 9.7 trillion
metre distance, the same footprint is orders of magnitude below a pixel. The transfer census
tests shared staging and cannot establish per-pixel visibility. The
exact solid-sphere check confirms both authored centre sightlines
clear Caprica and an opposite-side sightline is blocked by it.

## CPU diagnostic prints

Azazel #940 and #941 were cancelled after the 400 × 225 local attempt
was projected beyond its time budget. The 160 × 90 baseline attempts
#943 and #944 both succeeded, as did the exposure-only local reprint
#946. Baseline exposure leaves the footing nearly black. The reprint
shows the planet behind the city pad but leaves its top a silhouette
with scattered roof glints. These jobs retain the physical and authored
system sources. The gallery archives the two cancellations, all three
pictures, exact recipes, census files and queue records.

## Optional artistic key and fill

[The additive patch](caprica-city-art.patch) introduces a 52° close camera
and two named artistic spots over the city centre. It preserves the
baseline system, existing sources, city and pad. The spots use native
world coordinates for the fixed epoch and are separate from physical
illumination. The close view is a small city-block study. It does not
describe lighting over the entire pad or planet.

From the repository root, stage the variant and assess its job with Game.

```sh
city_set=sets/caprica-binary
city_art=out/caprica-city-epoch/art
mkdir -p "$city_art"
cp "$city_set"/hatz-{glide,left,right,lift}.yaml "$city_art/"
cp "$city_set"/working-system-city-epoch-art-job.yaml "$city_art/"
patch -s -o "$city_art/working-system-city-epoch-art.yaml" \
  "$city_set/working-system-city-epoch.yaml" "$city_set/caprica-city-art.patch"
game run slayer -- assess "$city_art/working-system-city-epoch-art-job.yaml"
```

Azazel #949 rendered this check at 160 × 90 with one sample per pixel
and four CPU workers. It took 6.35 seconds from queue start to finish
and reached 528,826,368 B of sampled process-group residency. Individual
building masses, roofs, streets and junctions are visible in the close
frame. The result uses the artistic spots and a different camera from
the system-light baseline, so it is a local framing and lighting study.
