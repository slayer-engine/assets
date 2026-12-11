# Propulsion census and moving assemblies

The census covers postwar military turboprops in Western service, shipboard gas
turbines, civilian nuclear propulsion, offshore performance boats, 500 cu in
Top Fuel, and the requested Nissan and Toyota production engine families.
The unit of coverage is a representative **architecture and installation**.
Variant rows identify the pictured installation. Exhibit trials and new designs
remain in the survey queue until their as-built configuration is evidenced.

The model gate uses Slayer's current Webb at `quick` detail, seed 1. Webb has
**183 manufactured parts** and **2,120 connected geometry pieces**. The census
requires at least 183 distinct leaf solids, each a single connected piece.
Tessellation and alternative views contribute no additional parts. The tests
measure the reference from the same checkout. The public catalogue counts the
2,120 connected components. The first census ranged from 213 to 976
components. The dressed studies measure 287–2,184 modeled pieces.
An engine must also have
stationary and moving leaves, replay its settled pose in any sample order,
and stay inside conservative swept bounds. Road crank pins and piston wrist
pins are checked at matching scene times. Rotation rates are slowed and
authored for inspection.

## Available assemblies

Every name in the inventory is an assembly in manufactory's registry and has
a set with the same basename in this directory.
The `assembled`, `cutaway` and `exploded` cameras see three views of the
same profile. The set names the assembly with `gadget-assembly: {name: ...}`,
and the registry builds it. Group and part paths can select any individual subassembly in
its installed frame. Use the [profile schema](../../../gadgets/assembly/gadget-assembly.schema.json)
to author or check sidecars.

Each of the current YAML profiles has an installed power-unit study. The
older exterior cards remain available alongside the newer studies. The Wide
V12 uses its existing checked cranktrain and carries its installed compressor
and turbine rotors through the same scene-time renderer.

| Group | Available architectures | Primary evidence |
| --- | --- | --- |
| Western military turboprops | R-R Dart transport family, T34-P-3, Double Mamba, Tyne Mk 22, T56-A-15, AE 2100D2/D3, CT7-9C3, T76/TPE331, PW127G, PT6A-68, TP400-D6 | [Smithsonian Dart cutaway](https://www.si.edu/object/rolls-royce-dart-mk-520-turboprop-engine-cutaway%3Anasm_A19820071000), [Smithsonian T34 cutaway](https://www.si.edu/object/turboprop-pratt-whitney-t34-p-3-cutaway%3Anasm_A19721344000), [Deutsches Museum Double Mamba](https://www.deutsches-museum.de/en/flugwerft-schleissheim/ausstellung/flugantriebe-und-raketen/double-mamba), [Transall Tyne manual](https://www.enginehistory.org/GasTurbines/Rolls-Royce/Transall-SAAF,R-RTyneEngine_1.pdf), [USAF Hercules variants](https://www.af.mil/About-Us/Fact-Sheets/Display/Article/1555054/c-130-hercules/), [GE CN-235 application](https://www.geaerospace.com/news/tr/press-releases/regional-business-engines/ges-ct7-9c3-turboprop-engines-receives-faa-certification), [EASA PT6A-68](https://www.easa.europa.eu/en/document-library/type-certificates/engine-cs-e/easaime038-pratt-whitney-corp-pt6a-68-series-engine), [Europrop TP400](https://www.europrop-int.com/the-tp400-d6/) |
| Shipboard gas turbines | GE LM500, LM1600, LM2500, LM2500+G4 and Rolls-Royce MT30 | [GE marine programme](https://www.geaerospace.com/marine/), [GE LM1600 twin spool](https://www.ge.com/content/dam/gepower-pgdp/global/en_US/documents/technical/ger/ger-3695e-ge-aero-gas-turbine-design-op-features.pdf), [GE LM2500 cutaway data sheet](https://www.geaerospace.com/sites/default/files/datasheet-lm2500.pdf), [Rolls-Royce MT30](https://www.rolls-royce.com/products-and-services/defence/naval/gas-turbines/mt30-marine-gas-turbine.aspx) |
| Civilian nuclear propulsion | Savannah, Otto Hahn, Mutsu, Sevmorput, Lenin pre- and post-refit, first Arktika class, Taymyr class and Project 22220 | [IAEA fleet table](https://www-pub.iaea.org/MTCD/Publications/PDF/te_1242_prn.pdf), [EMSA vessel comparison](https://www.emsa.europa.eu/tags/download/7997/5366/23.html), [MARAD Savannah](https://www.maritime.dot.gov/nssavannah), [JAEA Mutsu](https://www.jaea.go.jp/04/aomori/nuclear-power-ship/outline.html) |
| Offshore | Mercury QC4 1100 Competition and 1550/1350 Dual Cal | [APBA 1100 Competition](https://www.mercuryracing.com/engines/competition/1100.html), [Mercury Racing sterndrive brochure](https://www.mercuryracing.com/content/dam/mercury-racing/engines/sterndrive/MR-Sterndrive-Brochure.pdf) |
| Drag racing | NHRA Top Fuel 500 cu in Hemi, rule-envelope reference | [NHRA class and public engine specification](https://www.nhra.com/news/2020/engine-wars-f1-vs-indycar-vs-pro-stock-vs-nascar-vs-top-fuel) |
| Nissan and Toyota | VR38DETT NISMO, VR30DDTT, L28E and L28ET, 1JZ-GTE early twin turbo, 1JZ-GE, 1JZ-FSE D-4, 2JZ-GTE, 2JZ-GE and 2JZ-FSE D-4 | [Nissan GT-R](https://usa.nissannews.com/en-US/releases/2024-nissan-gt-r-press-kit), [Nissan Z](https://usa.nissannews.com/en-US/releases/2023-nissan-z-press-kit), [Nissan L28E](https://www.nissan-global.com/EN/HERITAGE_COLLECTION/fairlady_280z_t.html), [Nissan S130 parts catalogue](https://zman.knocklein.com/_EPC/PARTS/00000-00000/FICHE/S130-280ZX.pdf), [Toyota early 1JZ-GTE](https://global.toyota/en/detail/7875528), [Toyota BEAMS JZ](https://global.toyota/en/detail/12581944), [Toyota A80 Supra](https://global.toyota/en/detail/7868203) |

## Survey queue

The following are identified families or variants still missing an approved
moving assembly. Several need a different architecture or better drawings.
The source links establish the survey entry; they do not automatically
establish every geometry claim.

| Group | Survey entries awaiting a model or stronger evidence |
| --- | --- |
| Early Western turboprops | Rolls-Royce RB.50 Trent and Clyde, Bristol Theseus and Proteus, Armstrong Siddeley Python, and GE T31 and Allison T38/T40/T54 experimental lines. Flying trials and operational equipment need separate labels. [RAF Museum engine collection](https://www.rafmuseum.org.uk/collection-collections/aero-engines/), [Science Museum Proteus](https://collection.sciencemuseumgroup.org.uk/objects/co30334/bristol-proteus-turboprop-aero-engine), [Smithsonian XT40](https://avpreservation.si.edu/object/nasm_A19660148000) |
| Later Western turboprops | GE T64/CT64, other military TPE331 and PT6A variants, other PW100/PW150 military installations, and Walter M601/GE H-series where an applicable Western operator is evidenced. Split C-130, E-2 and P-3 T56 variants only where propeller, casing or core geometry differs. [Honeywell TPE331](https://aerospace.honeywell.com/content/dam/aerobt/en/documents/learn/products/engines/infographics/honeywell-aero-tpe331-turboprop-engine-en.pdf), [Airbus C295](https://www.airbus.com/en/products-services/defence/military-aircraft/c295), [NAVAIR P-3](https://www.navair.navy.mil/product/P-3C-Orion), [US Navy E-2](https://www.navy.mil/Resources/Fact-Files/Display-FactFiles/Article/2382134/e-2-hawkeye-airborne-command-and-control-aircraft/) |
| Shipboard gas turbines | Marine Olympus, Tyne, Proteus and Spey, GE LM2500+ and LM6000, Vericor TF40/TF50, other manufacturers and non-Western families. Ship-service and accessory-only installations belong in different entries. [Royal Navy technical paper](https://library.imarest.org/record/2140/files/2167.pdf), [GE cruise and fast ferry programme](https://www.geaerospace.com/news/press-releases/marine-industrial-engines/ge-marine-industrial-engines-world-leader-marine-gas), [Vericor marine programme](https://www.vericor.com/product-industries/marine-propulsion/) |
| Civilian nuclear | Map individual icebreaker hulls to the family and documented refits; future RITM-400 installations are a distinct status. Marketed concepts and barges supplying shore electricity belong outside the propulsion roster. [IAEA fleet table](https://www-pub.iaea.org/MTCD/Publications/PDF/te_1242_prn.pdf), [EMSA comparison](https://www.emsa.europa.eu/tags/download/7997/5366/23.html) |
| Offshore | Mercury Racing outboard families, Ilmor V10 and other race-specific engines and turbine boats. Use race entries to distinguish competition fitments from recreational offerings. [Mercury race series](https://www.mercuryracing.com/lifestyle-landing/competition/p1-offshore.html), [Ilmor Marine](https://www.ilmor.com/Marine/High-Performance/) |
| Top Fuel | Team-specific 500 cu in billet implementations and historical blown engines. The NHRA envelope supplies the class reference; it does not fix every team's crank, blower rotor or combustion chamber. [NHRA Hemi history](https://www.nhra.com/news/2025/426-hemi-drag-racing-s-ultimate-engine-architecture) |
| Nissan and Toyota | Additional VR38 NISMO/GT3 road and race editions, Z NISMO cooling/boost packaging, carburetted L28 installations, and later single-turbo 1JZ-GTE VVT-i. Variant-specific geometry stays separate from the base model. [Nissan GT3 release](https://usa.nissannews.com/en-US/releases/2018-nissan-gt-r-nismo-gt3-to-go-on-sale), [Nissan Z NISMO](https://usa.nissannews.com/en-US/releases/2024-nissan-z-nismo-press-kit), [Toyota Mark II](https://global.toyota/en/detail/12581944) |

## Training labels

Use the public **architecture** labels listed in a profile and backed by its
sources. Distinguish verified source claims from visual reconstructions in
captions and supervision. Use the manufactured part count, sampled moving
paths and transforms as labels about **the Slayer model**. Blade airfoils,
per-row blade/vane counts, exact accessory routing, finish, installed
clearances, the non-reactor internals of steam machines, and operating rate
are authored display geometry unless a profile specifically documents a
measurement. The complete civilian nuclear exhibits are topology schematics,
with sealed reactor envelopes. Physical dimensions and hidden parts of
those trains are excluded from source-grounded labels.

Keep related siblings together during a train/validation split, including
all camera views and phases of one profile, both AE 2100 variants, both
Mercury QC4 configurations, the JZ and VR families, both L28s, and related
nuclear train schematics. No release-grade reconstruction sign-off is
recorded for these specimens.

## YAML authoring

A set recipe points at a local sidecar. The reader snapshots its SHA-256,
which feeds the set recipe digest. Motion uses the ordinary scene clock and
the same placement composition used by the Wide V12.

```yaml
recipes:
  l28et: {gadget-assembly: {name: nissan-l28et, component: cutaway}}
```

The profile hierarchy uses one ID per sibling, slash-separated stable
instance paths, metre-valued local placement, and Euler degrees applied
about X, then Y, then Z. A repeated row rotates around its parent +Z
and can advance by a fixed translation. Set `cover: true` to omit a
piece or subtree from the cutaway. `explode` offsets a piece or group in
parent space and preserves the group's internal motion. The optional
`mounts` map declares rigid assembly-interface frames in the root frame. An
`on` entry names a nested instance and expresses the mount in that instance's
local frame. This lets a shaft endpoint carry the rotation of its shaft at
the requested scene time. Installed mount frames stay in assembly space in
exploded views. A `scale` on an instance uniformly sizes reusable geometry
and its local travel. The public mount frame remains rigid.

A `spin` joint turns about its local +Z. Give each independent shaft its
own drive. Signed ratios link gears and counter-rotating shafts, and a
ratio of 0.5 drives a four-stroke cam from the crank. `rod` and `piston`
joints share a drive, throw, seat, phase, rod length and authored bore
axis. Rod local +Z reaches from crankpin to wrist pin. The slider keeps
the wrist pin on the cylinder axis. Scene time can be sampled forward,
backward or directly, without stepping a simulation.

Use the existing catalogue inventory for actual part counts and moving
leaf counts, and the scene below for a cutaway. The regular job interface
can sample film frames or output a GIF.

```sh
game run catalogue -- inventory nissan-l28et europrop-tp400-d6 ge-lm2500 webb
game run slayer -- draw assets/sets/gadgets/propulsion/nissan-l28et.yaml --camera cutaway --out out/l28et.png
```

## Installed power units

| Family | Installed additions |
| --- | --- |
| Automotive, motorcycle and marine piston | Sectional port or direct injectors, spark plugs, ignition coils or distributors, control electronics, accessory drives, cooling and oil pumps. RB26DETT and the Ducati V4 include individual throttle bodies. Detroit has mechanical unit injectors, a scavenging blower and exhaust valves. Top Fuel has a mechanical fuel-pump and spray-nozzle study. |
| Mazda rotary | Two- and three-rotor versions, with separate eccentrics, apex seals, side plates, twin turbo rotors and primary and secondary fuel hardware. Each rotor's centre follows its eccentric shaft while its orientation advances one turn in three. |
| Railway diesel | The Class 55 Napier Deltic D18-25 has three six-cylinder banks, 36 opposed pistons, and a central generator drive. Its cutaways show shared fork-and-blade journals, the lower crankshaft turning the opposite way, and the phasing gearcase. [Deltic study](napier-deltic.yaml) |
| Turboprop and marine turbine | Accessory pumps, filters, propeller control, and clocked propeller or power-output frames. The NK-12 carries two opposite-handed propellers on the common axis. |
| Civilian steam propulsion | Sectional condensers, condensate and circulating-water pumps, external water frames and timed shaft outputs. Reactor blocks remain sealed educational representations. |
| Earlier aerospace displays | J58, YJ93, F110, F119, F135, XA102, Merlin XX and ASh-73TK have additional `-power-unit` cards with time-sampled rotors. The XA102 interior is a concept illustration. The ASh-73TK models both radial rows with master and articulated rods. The J58 test stand is a mounting fixture. |

The [power-unit library](../../../manufacture/propulsion/libraries/power-unit-hardware.yaml)
provides the reusable filters, gear pumps, centrifugal pumps, electrical
machines, distributor, side-feed and direct injectors, mechanical injector,
throttle and condenser. Profiles choose the system that belongs with their
installation. Use the cited service and museum evidence for architecture and
the model's own component paths and scene-time transforms for supervision.
Gear ratios, hidden packaging, electronics, and most attachment dimensions
are authored. No exact OEM fit or release-grade training approval is recorded.

### Deltic D18-25

The railway study includes a flange-mounted DC traction generator and the
centrifugal scavenge blower. The phasing case combines three crank inputs
into the generator drive, with one idler on each upper path and two on the
lower path. The clocked gear wheels use authored pitch radii and display
teeth. The two opposing pistons share a headless liner. The exhaust piston
leads the intake piston by 20 degrees. Axial throw order, service routing,
mount positions, and detailed hardware are display choices.
[Napier rail variants](https://npht.org/about-napier/products/marine-engines/deltic/series-2-deltic-engines/) ·
[Deltic engineering paper](https://library.imarest.org/record/10207/files/v07b3p03a.pdf#page=2) ·
[National Railway Museum cutaway](https://www.youtube.com/watch?v=5pH6k71rREI)

## Dressed VR38DETT and reusable hardware

The VR38 study now includes two fuel rails, six individually timed top-feed
port injectors, six coil-on-plug units, separate spark plugs and a harness to
the ECU. It includes dual throttles, engine-side cooling and lubrication
hardware, and the front accessory pulleys. Named installation frames
identify the fuel, harness, oil, coolant, charge-air and exhaust interfaces.
The ECU is shown adjacent to the engine on a separate datum. Nissan supplies
the equipment and system layout. Internal ignition and injection geometry uses
generic cutaways, and the ECU board is a functional layout study. Accessory
placement and pump shapes are schematic. The accessory belt, timing chain
drive and cam-driven valve lift await their own mechanisms.
[Nissan 2024 GT-R specifications](https://usa.nissannews.com/en-US/releases/2024-nissan-gt-r-press-kit) ·
[Nissan factory mechanical diagrams](https://www.nicoclub.com/service-manual?fsm_download=GTR%2F2016%2FEM.pdf) ·
[Nissan ignition parts](https://parts.nissanusa.com/v-2024-nissan-gt-r--nismo--3-8l-v6-gas/ignition--sensors)

The [hardware library](../../../manufacture/propulsion/libraries/engine-hardware.yaml)
defines the injector, coil, plug and ECU independently of an engine. A
profile lists relative `libraries` and places series of named `use` instances.
`bind-drives` maps library clock names to the enclosing profile's drives.
An instance's `phase-deg` offsets driven children in their own joint cycle.
A closed `helix` is one continuous wire, with all turns in the same part.
A `pulse` joint moves along its local Z axis and returns smoothly to the seat.
Scene recipes can select a filtered view, such as
`cutaway/fuel-system/right-rail/injector-2`. Libraries and profiles are frozen
together for render identity.

```yaml
libraries: [libraries/engine-hardware.yaml]
drives: {crank: {hz: 1}}
parts:
  - id: injector-2
    use: top-feed-port-injector
    bind-drives: {engine-cycle: crank}
    phase-deg: -60
```

## Combining shaft-driven assemblies

The [planetary library](../../../manufacture/propulsion/libraries/planetary.yaml)
defines a stationary ring, a sun input, three orbiting planets, and a carrier
output. `planet-carrier` and `planet-spin` derive their rates from the
three tooth counts. The planet's spin is local to the carrier, so mounting
the carrier on a host carries the entire mechanism. For the 24-tooth sun and
60-tooth ring, the carrier runs at 2/7 input speed. The profile uses display
teeth and tests pitch station, coaxial pin fit, and the relative rates.
[Planetary study](../planetary-gearbox.yaml) ·
[KHK planetary pitch and assembly conditions](https://khkgears.net/pdf/2025/internal-gears.pdf)

A twin Wide V12 can use two copies of the same engine at distinct
placements. Each exposes a timed `crank-output` frame. A combining
gearbox would expose two independent input frames and one output,
and declare the speed and direction constraint on its two input shafts.
Two synchronized engines can drive a common shaft through a fixed
combiner. A differential permits different input speeds, in which case
the reaction and load conditions determine operating behavior. This
stage implements fixed-ring reduction. The cross-assembly shaft
connection solver, two-engine combiner, differential and torque sharing
remain outside the current proof.
