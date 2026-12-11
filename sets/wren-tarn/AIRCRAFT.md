# Civil survey floatplane

This original display profile uses the Beaver as a scale and silhouette reference. The museum lists a 14.6 m wingspan and a 9.2 m overall length. The floatplane reference shows a high, braced wing, a single nose propeller, and two supported floats. The survey trim, glazing, floater sections, bracing geometry, and still propeller pose were authored for this scene. [Canada Aviation and Space Museum Beaver record](https://ingenium.ca/aviation/en/collection-highlight/de-havilland-canada-dhc-2-beaver/) · [Transportation Safety Board of Canada float-equipped Beaver, Figure 3](https://www.tsb.gc.ca/sites/default/files/2024-08/A22P0057-ENG.pdf#page=9)

## Placement

- Vehicle ID `civil-survey-floatplane`. Use `vehicle: {file: survey-floatplane.vehicle.yaml}` in the scene recipe and set the instance's scale to its default of one.
- Local axes are +X right, +Y up, and −Z forward. A set heading of zero points the nose north, and positive headings turn clockwise.
- Wingtip span is 14.60 m. Spinner to tail is 9.30 m. Float centres sit at X = ±1.42 m, and the lowest keel is Y = −0.274 m. Fin and roof aerial reach about Y = 3.8 m.
- Set the instance's world `position.up` to the water elevation. The aircraft origin represents its calm-water pose at the chosen exhibit draft.

The asset uses Slayer's existing native `body`, `foil`, `beam`, and `rotor` profile constructors. The resting pose and waterline are authored for visual staging.
