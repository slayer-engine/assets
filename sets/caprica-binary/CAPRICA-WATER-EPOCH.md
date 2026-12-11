# Caprica's fixed-epoch viewing tank

The [populated system](working-system-populated-epoch.yaml) is one
authored scene based on the Azure V3 control in
[working-system-flock-art-directed.yaml](working-system-flock-art-directed.yaml)
at integration revision `7c19e7884`. It keeps the named optics, V3 flock
and cloud deck, local Azure lights, binary geometry and 22 graded wind
tints. It carries over the 10,000-building city, footing and camera from
[the epoch city test](working-system-city-epoch.yaml). The scene adds
three 200-sardine schools, their tank, an underwater camera and two
explicitly named artistic tank lights. The separate city key and fill
are an optional study and are absent from this source.

The three schools retain the same constructor seeds, headings and
relative positions as [the local shoals](population/shoals.yaml).
Their tank is an artificial 48 × 44 × 12 m body-attached box beside the
elevated city footing, with its top at an authored 6,550 km up offset
from Caprica's centre. The motions, body centre and boxes share the
existing CPU fixed-epoch attachment route. No planetary shoreline,
terrain contact, waves, ecological simulation or orbital motion is
inferred from this frozen model.

The camera starts inside the tank's closed boundary at refractive
index 1.333. Refraction and reflection use the existing clear-interface
path. Blue-green sediment and two submerged key/rim spots give the tank's
authored appearance. The spots use native world coordinates at the
authored epoch. The physical emitters and the earlier artistic system
cues are inherited from the V3 source. The named RGB absorption and
scattering from the separate underlight study are absent. The tracer
refuses named clear-medium extinction with the retained planetary and
wind volumes, whose integrators lack the required clear-cloud contract.
An artificial tank and pure interface are the bounded supported case.

```sh
game run slayer -- assess sets/caprica-binary/working-system-populated-epoch-fish-job.yaml
game run slayer -- assess sets/caprica-binary/working-system-populated-epoch-fish-job.yaml --camera transfer
```

The underwater and transfer views both assess with 1,165 staged things
and 5,178,832 staged faces. The transfer view starts outside the tank.
Azazel #950 rendered the underwater camera on CPU at 200 × 112 and one
sample per pixel. Time from Azazel claim to success was 55.61 seconds,
including a compatibility-lane wait. The renderer reported 24 seconds,
and peak sampled process-group residency was 535,117,824 B. The nearest
shoal is visible in the frame. The hard floor edge and black distance
still make the setting read as an artificial tank.
