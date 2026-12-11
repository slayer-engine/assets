# Spring at the Tidal Basin

The terrain is an export of the DC GIS 2024 hydro-enforced lidar elevation model in UTM zone 18N. Slayer pins the one-metre GeoTIFF as `dcgis-tidal-basin-dtm-2024`. The authored scene reads a two-metre ground mesh. The basin is flattened in the elevation data. The water stage, wind, and optical transmission are drawn as an interpretation of an April morning.

The [National Park Service's 2021 cherry inventory](https://catalog.data.gov/dataset/cherry-trees-national-mall-and-memorial-parks) supplies the tree locations. The scene contains 1,515 points from the Tidal Basin, the Jefferson, Franklin Delano Roosevelt and Martin Luther King Jr. memorials, and West Potomac Park. Points within 42 cm of an earlier point, or at or below 42 cm elevation on the 2024 terrain, were omitted. Object names retain the inventory object ID. Crown width and height inform the specimen scale where those measurements are credible. The scene uses the Yoshino factory shape across the inventory, where many rows carry a generic flowering-cherry name. The planting represents the 2021 inventory over the later terrain. The scene keeps the Yoshino crowns at full bloom at 10:00 a.m. EDT (14:00 UTC) on April 14, 2027. Slayer computes the direct sun from the scene coordinates and local date and time. The sky palette and diffuse fill are authored. The [Park Service bloom calendar](https://www.nps.gov/subjects/cherryblossom/bloom-watch.htm) places their usual peak earlier, in late March or early April.

The lusher near turf tiles use bent blades with stochastic flowers. Wider tufts and the terrain's mottled colour and shading relief carry the lawn at longer distances. Shoreline paths and clearances around the memorials use the [2023 DC planimetrics](https://maps2.dcgis.dc.gov/dcgis/rest/services/DCGIS_DATA/Planimetrics_2023/MapServer) and the elevation model.

The [Jefferson Memorial measured drawings](https://www.loc.gov/resource/hhh.dc0473.sheet/?st=gallery) and the [National Park Service's Martin Luther King Jr. Memorial design references](https://www.nps.gov/mlkm/learn/building-the-memorial.htm) ground the two models. Jefferson’s shape also follows the National Archives north elevation, first floor plan and longitudinal section. The exterior Danby marble, gray granite paving, pink floor and interior limestone have separate procedural finishes. The carved likenesses and the Jefferson pediment are interpretive.

The Yoshino crown carries a dominant leader with laterals at staggered heights and finer branches branching off those laterals. The bark has a footprint-filtered surface and shallow relief for the horizontal lenticels. [NC State Extension Yoshino reference](https://plants.ces.ncsu.edu/plants/prunus-x-yedoensis/)

Soft-edged ground strips lay the blond dirt directly on the terrain. The grove section curves between the surveyed trunks. Fallen petals gather in pockets along the path shoulders and under the crowns. The spring cumulus backdrop is authored for this view and appears in sky reflections.

The low crowns extend across the walk and overlap. The near grove uses the surveyed trunk locations with slim trunks and broad, curved boughs. The taller inland canopy represents American elm and London plane, both documented at the basin. Their positions and foliage are authored. [NPS environmental assessment](https://parkplanning.nps.gov/showFile.cfm?projectID=13015&sfid=50802#page=19)

The three-course masonry wall follows the shore alignment derived from DC planimetrics and lidar. Its stone blocks and coping are an authored interpretation of the historic waterline in the reference photos. The scene combines the 2021 tree inventory and 2024 terrain with the requested lighting date. [NPS Tidal Basin seawall project](https://www.nps.gov/nama/learn/news/seawallcomplete.htm)

The Washington Monument sits at the National Park Service coordinates, with base elevation sampled from the lidar. Its tapered shaft and pyramidion use the National Register dimensions. [NPS location](https://www.nps.gov/wamo/planyourvisit/basicinfo.htm) · [National Register nomination](https://npgallery.nps.gov/pdfhost/docs/NRHP/Text/66000035.pdf#page=37)

The American elm uses curved spreading limbs and individual leaves near the upper end of the published size range. The grove lawn uses short-bladed turf stock at the detailed shoulder of the dirt walk. Each 1.2 m turf tile has 4,608 seeded blades. [NC State Extension American elm](https://plants.ces.ncsu.edu/plants/ulmus-americana/)

## Release scene

`tidal-basin.yaz` is the drawable package for the complete set. It carries the memorials, Washington Monument, groves, rolling lawn, dirt walk, water, and binary masonry, with the DC GIS source catalogue embedded. The GeoTIFF is checked against that pin in the normal Slayer source shelf.

The eight compositions have matching `spring-`, `fall-`, and `winter-` camera aliases. The shared shot names are `seawall`, `grove`, `elm`, `lawn`, `fisheye`, `across`, `bower`, and `memorial`.

- Spring uses April 14, 2027 at 10:00 a.m. EDT. `spring-afternoon` also keeps the across-basin view at 4:30 p.m.
- Fall uses November 6, 2027 at 2:30 p.m. EDT.
- Winter uses January 24, 2027 at 6:45 p.m. EST. `winter-washington-lights` frames the pyramidion. Use `spring-washington-recess` and `winter-washington-recess` for a matched oblique view.

Run `slayer draw tidal-basin/tidal-basin.yaz --camera spring-seawall --renderer cpu --out seawall.png`. Use the same command with `--camera spring-fisheye` to see NinjaFilm's equidistant projection. The scene keeps the surveyed cherry placements.
To rebuild the bundles with Slayer's `vaults pack` verb, run
`node tidal-basin/package-yaz.cjs` from the `sets/` directory of the assets checkout. The
packager reads the same [source manifest](sources.yaml) as the raw sets.
The packager uses `slayer` on your path, or the executable named by
`SLAYER_BIN`.

Fall uses bare Yoshinos and predominantly gold elm leaves, with copper-red and brown accents authored into the crowns. Winter uses bare deciduous trees, continuous snow cover on the ground and path, and cool urban skyglow. Ground fixtures light the Washington Monument, and the close winter view shows the south pair at their lit phase. [American elm seasonal colour](https://plants.ces.ncsu.edu/plants/ulmus-americana/) · [Jefferson lighting](https://nslights.com/latest-news/jefferson-memorial-architectural-lighting-project) · [Washington Monument National Register nomination](https://npgallery.nps.gov/pdfhost/docs/NRHP/Text/66000035.pdf#page=38)

Each red lamp sits behind a 14-inch round opening above a recessed rectangular observation window. The model uses measured opening sizes, authored recess depths and window positions, and a grid-aligned heading. [Historic Structure Report, obstruction lights](https://irma.nps.gov/DataStore/FileSource/Get/2203445?filename=JohnMilnerAssociates_2004_WashingtonMonumentandAssociatedStructuresHSRVolume1WashingtonMonument.pdf#page=113)

The Jefferson Memorial night rig pairs warm interior and portico downlights with exterior marble washes and a separate wash for the stairs. The positions and intensities are authored for this scene. Calm water makes those light levels legible in reflection. Use `dusk-jefferson-reflection` or `dusk-jefferson-west` at 5:45 p.m. EST, or their `winter-jefferson-*` counterparts at 6:45 p.m. Both dusk and night use authored sky colours. [Department of Energy case study](https://www.govinfo.gov/content/pkg/GOVPUB-E10-PURL-LPS119073/pdf/GOVPUB-E10-PURL-LPS119073.pdf#page=2) · [North Star Lighting](https://nslights.com/latest-news/jefferson-memorial-architectural-lighting-project)

`jefferson-seasons.yaz` replays the four winter Jefferson compositions with the April 14 and November 6 planting. In spring, `spring-blue-hour` uses 8:10 p.m. EDT and the three night views use 9:10 p.m. In fall, `fall-blue-hour` uses 6:25 p.m. EDT and the night views use 7:25 p.m. Use `spring-` or `fall-` with `portico`, `reflection`, or `west` for the night views. The scene keeps the winter camera placements, architectural lights, authored sky palettes, and calm water while changing the seasonal planting and ground cover.

`tidal-basin-golden-hour.yaz` uses April 14, 2027 at 7:10 a.m. EDT, with a warm direct-sun tint, a denser authored cloud backdrop, and the established spring ground cover and blossoms. Select the eight original compositions with the `morning-` prefix. `morning-jefferson-reflection` and `morning-jefferson-west` add the matched across-water views.
