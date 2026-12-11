# Local fish habitat placement

The placement command uses the same per-member seeded stream as Slayer's
stand scatterer. Each draw supplies a candidate centre, depth, heading
and constructor seed. The planner accepts the first three feasible
candidates for the existing 200-sardine constructor and records all 32
draws in candidate order. The seed and candidate number reproduce a
proposal independently of earlier decisions. Neighbour separation
depends on which earlier sites were selected.

```sh
game run caprica-place -- habitat --seed 381726
game run caprica-place -- habitat --seed 381726 --format json
```

These commands reproduce [the ecosystem set](habitat.yaml) and [candidate
ledger](habitat-candidates.json). Save the generated set in this directory
so it resolves the relative profile path. JSON remains available even if
too few candidates fit. The YAML command refuses a partial scene.

The bathymetry is an authored 40 × 40 m tile model with tops from 3 to
13 m below mean water level. Each proposal uses a conservative horizontal
square extending 3 m from its centre and a vertical half-height of 1 m.
The footprint must stay within the tile model. It must have at least 1 m
vertical clearance above the shallowest floor it overlaps and below the
mean water level. Centres must be at least 9 m apart horizontally. The
preview scene builds the same tiles from the same data. The cutaway omits
the water surface and uses colour to distinguish shelf, basin and trench.

For seed 381726 the command selected candidates 1, 2 and 3, left one
eligible reserve and rejected 28. Eight candidates failed floor
clearance, fourteen exceeded bounds, twelve failed separation and three
failed surface clearance. A candidate can have multiple rejections.
The ledger records shallowest floor where the whole footprint lies inside
the domain, and nearest previously selected centre where one exists.
The accepted locations agree with Slayer's staged placement CSV.

The depths and envelopes are placement rules, with no ecological model
or wave clearance guarantee. The bathymetry is separate from global
Caprica and no map, model training, or learned selection ran here. The
labels represent authored rules and selection order. An eligible reserve
is viable under those rules, and should not be treated as a negative
training example. The ledger can serve as a small reproducible baseline
for testing learned proposals against independent constraints.

## Cutaway renders

Both GPU-native stills use one sample per pixel and the same 600 fish.
Azazel #930 (512 × 288) took 3.63 s from start to finish and reached
117,981,184 B of sampled process-group RSS. It clipped the nearest school.
The revised view #931 (640 × 360) took 1.70 s and reached 106,872,832 B
with warm caches possible. The complete cutaway shows all three schools
as points over the stepped floor. It is a placement review, with fish
anatomy visible in the separate underlight study. Elapsed times exclude
queue admission wait and are single observations.
