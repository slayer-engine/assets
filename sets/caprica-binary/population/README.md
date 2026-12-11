# Caprica local population trials

These two stand-alone metre-scale scenes exercise population before a
Caprica body attachment exists. Both use east, north and up coordinates
above flat authored beds and lighting chosen for the trial. They do not
share an origin or connect to the system set. The shoals use the existing
Pacific sardine profile as an artistic stand-in.

- **Basin** places six independently seeded clustered cities, 10,000
  buildings each. A 3 × 2 grid of 7.6 km cells, ±350 m centre jitter, and
  quarter-turn headings keep the 5.4 km reference city footprints separate.
  The constructor supplies the districts, streets and parks. Between
  cities the trial has flat ground and no road network. The survey frames
  the grid and the approach frames the first city.
- **Shoals** places three independently seeded schools of 200 sardines,
  for 600 fish. School centres are spaced on 10 m cells along the east
  axis with ±1 m jitter, ±2 m north shift, and depth from 4 to 6 m below
  mean water level. The fish constructor makes the internal ellipsoidal
  scatter and shares prototype meshes within each school. The approach
  watches the first school. The survey frames the three school centres.
  The ocean has a sampled instantaneous surface and the appearance uses
  authored light and materials. Fish are static placements in these stills.

## Reproduce the placements

Run from the repository root. The Puzzlemouth command prints the full set.
Save a generated shoal set in this directory so the fish profile path resolves.
The saved YAML is authoritative for an individual shot.

```sh
game run caprica-place -- place basin --seed 381726
game run caprica-place -- place shoals --seed 381726
```

Use `--count` from 1 to 6 for cities and 1 to 3 for schools. This is a
deliberately bounded trial. Each property draws from its own seed and
stable name, so existing centres, headings and constructor seeds do not
move when another population member is added. The generator uses fixed
cells and bounds, with no terrain, habitat or camera-quality search.
Saved placements, rejected regions and render assessments can support
future evaluations of a learned placer. No trained model was used here.

## What staged and drew

Game built Slayer at `d5003da58fced5f855dcc9fc2c179039d39c4f72`.
Binary SHA-256 was
`e0117a2bb07465667c8176deb3dacbe617270811c9989664143d7c52f8c7eee0`.
We assessed each preview job with `--census` and `--places` with
`SLAYER_SCROOGE` unset and again with it set to `1`. One staged run per
mode, using two CPU workers, gave the same placements and geometry counts.

| Region | Staged faces | Stored faces | Owned geometry bytes | Assess seconds, off / on | Assess peak RSS, off / on |
| --- | ---: | ---: | ---: | ---: | ---: |
| Shoals | 2,180,712 | 87,240 | 3,993,056 | 1.65 / 1.61 | 625,442,816 / 625,590,272 B |
| Basin | 5,926,328 | 5,926,328 | 498,459,968 | 2.80 / 2.81 | 982,745,088 / 956,907,520 B |

Faces are staged geometry before visibility, with mesh references counted
at every instance. The assessment includes startup and may use warmed
caches. These single measurements do not establish a speed or memory
change. With `setting: space`, the explicit placements use
`session/afloat.go`, which stages each at its authored complexity and
does not use the terrain Scrooge prepass. These results are not a
Scrooge efficacy test on terrain. The same route refuses configurable
city batch recipes, so the basin uses the direct city kind and default
batch storage. That difference matters when considering the cost of
more cities.

The archived preview recipes predate an update to the generator attribution
comment. The scene bodies are byte-identical. The two preview jobs ran through Azazel on `gpu-native` at 320 × 180
with one sample per pixel, seed 381726 and no Scrooge override.
Elapsed times are queue start to finish, excluding admission wait.
Memory is the queue's sampled peak process-group residency.

| Azazel | Camera | Elapsed | Peak RSS | Visual review |
| ---: | --- | ---: | ---: | --- |
| 918 | shoal-approach | 7.34 s | 669,581,312 B | Near school reads as a dark silhouette beneath the rippling surface. A second school clips the right edge, and the flat scene boundary is conspicuous. |
| 919 | basin-survey | 17.53 s | 2,980,315,136 B | All six cities fit. The regular street and park patterns read, and individual building detail is small. The flat test pad is conspicuous. |

The measured city frame reached about 2.78 GiB of process-group residency
despite the small picture. Reducing the pixel count alone does not
eliminate geometry cost. The samples establish two working population
sizes on this machine, without locating a maximum or measuring an
integrated planetary view.

[Habitat placement](HABITAT.md) extends the local shoal experiment with
variable-depth checks and a saved candidate ledger.


## Underlight camera study

The underlight set preserves all three seeded sardine placements and
adds a hand-placed California yellowtail in front of the nearest
school. The camera starts inside the water. The named medium uses
RGB extinction and single scattering from two submerged spots. The
lights and coefficients are artistic settings. The wide surface and
the seabed remain local approximations.

Slayer's GPU preflight reports that the yellowtail skin and eye use
CPU-only rest-point painting on a posed mesh. Both studies used the CPU
renderer and four CPU workers. This deployed Azazel version refuses the
newer `render` lane, so the two requests used its legacy `tests`
lane for CPU render compatibility.

| Azazel | Picture | Elapsed | Peak RSS | Visual review |
| ---: | --- | ---: | ---: | --- |
| 922 | 400 × 225, one sample per pixel | 6.52 s | 642,056,192 B | The shoal catches cool light. The foreground fish is nearly end-on and reads poorly. |
| 924 | 512 × 288, four samples per pixel | 26.95 s | 642,367,488 B | The brighter broadside foreground fish has a recognizable eye, stripe and yellow tail. Individual sardines read behind it, with repeated poses and little scene depth. |

The committed underlight set and job reproduce #924. The render gallery
retains both drafts and their exact inputs and receipts. This is a
local camera and lighting study with the same seeded school layout.
