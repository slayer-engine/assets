# San Onofre operating-plant study

This is a visual reconstruction of Units 2 and 3, not an engineering
model. The YAZ embeds the site and the two assembly recipes. It has
`site`, `dusk`, `reactor` and `turbine` views. The latter two remove the
containment and equipment covers to expose the components. Rebuild the
bundle after editing the sources with `node san-onofre/package-yaz.cjs`.
The packager calls `vaults pack` through `slayer` on your path, or the
executable named by `SLAYER_BIN`.

The reactor recipe expands to 217 fuel-assembly groups and at least
2,000 separate solid instances. Each fuel group contains nine
representative rods, rather than every rod in the real assembly. The
steam-generator tube banks, pipe routing, dimensions not cited in the
recipe, and the turbine blade counts and shapes are illustrative. The
site is a simplified operating-era reconstruction; the sloping sandy
shoreline, wind-driven ocean, pavement details and lighting are authored
interpretations, and are not a complete as-built survey. Concrete, asphalt
and sand use procedural colour variation. The source links are in each profile.

The turbine recipe has one high-pressure turbine and three low-pressure
turbines on the generator shaft. Its inspection drive is deliberately
slow. Vaults identifies the site, units and assemblies and can open a
gadget locket on the reactor's provider. The current Vaults draw path
renders the bundled scene; catalogue overlay edits do not yet modify the
rendered scene.

The [2005 site plan](https://ia.cpuc.ca.gov/Environment/info/aspen/sanonofre/deir/figs/Fig%20ES-2.pdf)
and [operating-era aerial](https://upload.wikimedia.org/wikipedia/commons/c/cd/San_Onofre_Nuclear_Generating_Station%2C_2012.jpg)
inform the relative coastal, containment and switchyard layout. They do
not supply measured positions for every modeled detail.

The bundle requires a Slayer build containing the local-gadget Vaults
route and dome solid in this branch. Its authored frame is 2048 by 1365;
an output-size setting is not itself evidence of a completed 2K render.

The `dusk` view uses the same site and wave state under a darker sky and
authored yard lights. Ocean optics, wind and shore profile are illustrative;
the beach does not yet model breaking surf or mapped local terrain.
