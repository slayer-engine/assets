// Package bajor constructs the authored Bajor galaxy.
package bajor

import (
	"io"

	"github.com/slayer-engine/slayer/vaults"
	"github.com/slayer-engine/slayer/vaults/authoring"
)

// WriteYAZ writes the authored galaxy as one YAZ document.
func WriteYAZ(out io.Writer) error {
	return authoring.EncodeConstructionYAZ(out, Construction())
}

// Construction builds the authored world at its default epoch.
func Construction() authoring.Construction {

	const (
		galaxy       authoring.EntityPath = "milky-way"
		centre       authoring.EntityPath = galaxy + "/galactic-centre"
		sgrA         authoring.EntityPath = centre + "/sgr-a-star"
		s2           authoring.EntityPath = sgrA + "/s2"
		sol          authoring.EntityPath = galaxy + "/sol"
		sun          authoring.EntityPath = sol + "/sun"
		earth        authoring.EntityPath = sol + "/earth"
		sanFrancisco authoring.EntityPath = earth + "/san-francisco"
		bay          authoring.EntityPath = earth + "/san-francisco-bay"
		poloFields   authoring.EntityPath = sanFrancisco + "/polo-fields"
		diplodocus   authoring.EntityPath = poloFields + "/diplodocus"
		bajorSystem  authoring.EntityPath = galaxy + "/bajor-system"
		bajorPlanet  authoring.EntityPath = bajorSystem + "/bajor"
		bajorCity    authoring.EntityPath = bajorPlanet + "/featured-city"
		nearMouth    authoring.EntityPath = bajorSystem + "/near-mouth"
		idiran       authoring.EntityPath = galaxy + "/idiran-neighborhood"
		farMouth     authoring.EntityPath = idiran + "/far-mouth"
		bajorWebb    authoring.EntityPath = bajorSystem + "/bajor-webb"
		idiranWebb   authoring.EntityPath = idiran + "/idiran-webb"
		firang       authoring.EntityPath = galaxy + "/firang"
		firang2      authoring.EntityPath = galaxy + "/firang-2"
		noahStar     authoring.EntityPath = galaxy + "/noahs-star"
		noahDrop     authoring.EntityPath = noahStar + "/noah"
	)

	// Counts and seeds are authored examples. Recipes await a generator
	// binding and request no eager expansion.
	const recipeVersion = "v1"
	const directLightTime = "Direct light time is on the order of 90,000 years if the telescopes sit close to the respective mouths. If the target existed at emission, its history and a solver would determine the emission time and location. No claim of received light has been established. Wormhole transit is a separate path."
	cometSeed, fishSeed, citySeed := uint64(1), uint64(2), uint64(3)
	cometCount, fishCount, cityCount := uint32(1000), uint32(10000), uint32(1000)

	return authoring.Construction{
		Version: authoring.ConstructionVersion,
		World:   "milky-way",
		Epoch:   authoring.Epoch{Label: "2369-01-01T00:00:00Z", TickUnit: "second"},
		Entities: map[authoring.EntityPath]authoring.ScopedEntity{
			galaxy: {
				Kind: "galaxy", Label: "Milky Way", Scale: vaults.ScaleGalaxy,
				Placement:   "World root. Galactocentric coordinate frame unbound.",
				AssetStatus: "Galactic structure and survey inputs remain to be sourced.",
			},
			centre: {
				Kind: "galactic-centre", Label: "Galactic centre", Scale: vaults.ScaleStellarNeighborhood,
				Placement: "Named observed region. Frame and survey positions unbound.",
			},
			sgrA: {
				Kind: "black-hole", Label: "Sagittarius A*", Scale: vaults.ScaleLocallyBoundSystem,
				Placement: "Observed at the Galactic centre. Position at the scene epoch and render asset unbound. EHT observational reference: https://doi.org/10.3847/2041-8213/ac6674.",
			},
			s2: {
				Kind: "star", Label: "S2", Scale: vaults.ScaleLocallyBoundSystem,
				Placement: "Observed bound orbit. GRAVITY Collaboration observations cover the May 2018 pericentre, https://doi.org/10.1051/0004-6361/201833718, and data through 2019, https://arxiv.org/abs/2004.07187. A position at the 2369 scene epoch would require an explicit extrapolation.",
			},
			sol: {
				Kind: "planetary-system", Label: "Sol", Scale: vaults.ScaleLocallyBoundSystem,
				Placement: "Observed system. Galactocentric position at scene epoch unbound.",
			},
			sun: {
				Kind: "star", Label: "Sun", Scale: vaults.ScalePlanetaryBody,
				Placement: "Solar-system frame unbound.",
			},
			earth: {
				Kind: "planet", Label: "Earth", Scale: vaults.ScalePlanetaryBody,
				Placement:   "Ephemeris and Earth orientation at the authored epoch unbound.",
				AssetStatus: "Sourced Earth imagery and terrain remain to be bound.",
			},
			sanFrancisco: {
				Kind: "city", Label: "San Francisco", Scale: vaults.ScaleTerrestrial,
				Placement: "Named real locality. Geodetic placement unbound.",
			},
			bay: {
				Kind: "bay", Label: "San Francisco Bay", Scale: vaults.ScaleLocale,
				Placement: "Named real locality. Water domain and bathymetry unbound.",
			},
			poloFields: {
				Kind: "park-field", Label: "Polo Fields, Golden Gate Park", Scale: vaults.ScaleParque,
				Placement: "Named real locality. Geodetic frame and local terrain unbound.",
			},
			diplodocus: {
				Kind: "dinosaur", Label: "Diplodocus", Scale: vaults.ScaleRonin,
				Placement:   "Fictional living animal in the Polo Fields. Pose and ground contact unbound.",
				AssetStatus: "Slayer manufacture.SauropodProfiles.NewDiplodocus profile available. Specimen and pose unbound.",
			},
			bajorSystem: {
				Kind: "planetary-system", Label: "Bajor system", Scale: vaults.ScaleLocallyBoundSystem,
				Placement: "Fictional system. Distance from Sol is an authored constraint and leaves the direction open.",
			},
			bajorPlanet: {
				Kind: "planet", Label: "Bajor", Scale: vaults.ScalePlanetaryBody,
				Placement:   "Fictional planet. Orbit and orientation unbound.",
				AssetStatus: "Terrain, atmosphere and lighting assets unbound.",
			},
			bajorCity: {
				Kind: "city", Label: "Bajor featured city", Scale: vaults.ScaleLocale,
				Placement: "Fictional shot anchor. City site and generator member unbound.",
			},
			nearMouth: {
				Kind: "wormhole-mouth", Label: "Bajor wormhole mouth", Scale: vaults.ScalePlanetaryBody,
				Placement:   "Fictional mouth in the Bajor system. Local position and orientation unbound.",
				AssetStatus: "Wormhole optics and geometry unbound.",
			},
			idiran: {
				Kind: "stellar-neighborhood", Label: "Idiran neighborhood", Scale: vaults.ScaleStellarNeighborhood,
				Placement: "Fictional far-side neighborhood. Galactocentric position unbound.",
			},
			farMouth: {
				Kind: "wormhole-mouth", Label: "Idiran wormhole mouth", Scale: vaults.ScalePlanetaryBody,
				Placement: "Fictional mouth. Local position and orientation unbound.",
			},
			bajorWebb: {
				Kind: "space-telescope", Label: "Bajor JWST", Scale: vaults.ScaleRonin,
				Placement:   "Fictional observing anchor near the Bajor mouth. Telescope position and attitude unbound.",
				AssetStatus: "Slayer has a Webb model, used by sets/webb-at-l2.yaml. The instance and deployment state remain unbound.",
			},
			idiranWebb: {
				Kind: "space-telescope", Label: "Idiran JWST", Scale: vaults.ScaleRonin,
				Placement:   "Fictional observing anchor near the Idiran mouth. Telescope position and attitude unbound.",
				AssetStatus: "Slayer has a Webb model, used by sets/webb-at-l2.yaml. The instance and deployment state remain unbound.",
			},
			firang: {
				Kind: "research-reference", Label: "Nilgai Firang", Scale: vaults.ScaleGalaxy,
				AssetStatus: "Search for stars that may have come from the Galactic Centre. https://github.com/janearc/nilgai/blob/main/searches/firang/README.md",
			},
			firang2: {
				Kind: "research-reference", Label: "Nilgai Firang-2", Scale: vaults.ScaleGalaxy,
				AssetStatus: "Follow-up search developing tests for chemical traces of swallowed rocky material. https://github.com/janearc/nilgai/blob/main/searches/firang-2/README.md",
			},
			noahStar: {
				Kind: "star", Label: "Noah's star (Firang candidate)", Scale: vaults.ScaleLocallyBoundSystem,
				Placement: "Firang candidate star, Gaia DR3 4081136684118965760 (ICRS, reference epoch 2016, also cited in Slayer scene/smoke/webb_sky.go). Gaia-Enceladus membership is tentative. The 2369 position remains unbound. https://github.com/janearc/nilgai/blob/main/searches/firang/candidates/4081136684118965760/findings.md",
			},
			noahDrop: {
				Kind: "lava-drop", Label: "Noah (fictional lava drop)", Scale: vaults.ScalePlanetaryBody,
				Placement:   "Fictional companion inspired by the Firang searches. Orbit, capture event and timing unspecified.",
				AssetStatus: "Lava-drop model unbound.",
			},
		},
		Pins: map[string]authoring.EntityPath{
			"earth": earth, "polo-fields": poloFields, "diplodocus": diplodocus,
			"sgr-a-star": sgrA, "s2": s2, "bajor": bajorPlanet, "bajor-city": bajorCity,
			"near-mouth": nearMouth, "far-mouth": farMouth, "noah": noahDrop,
			"bajor-webb": bajorWebb, "idiran-webb": idiranWebb,
		},
		Relations: map[string]authoring.Relation{
			"sol-bajor-distance": {
				Kind: authoring.RelationReferenceDistance, From: sol, To: bajorSystem,
				Distance: &authoring.Distance{Value: 300, Unit: authoring.DistanceLightYears},
				Evidence: "Approximate fictional separation chosen for this scene. Direction unspecified.",
			},
			"bajoran-wormhole": {
				Kind: authoring.RelationWormhole, From: nearMouth, To: farMouth,
				Distance: &authoring.Distance{Value: 90000, Unit: authoring.DistanceLightYears},
				Evidence: "Approximate fictional mouth separation in ordinary space, along a line parallel to the galactic plane. Wormhole traversal length unspecified.",
			},
		},
		Recipes: map[string]authoring.Recipe{
			"sol-comets": {
				Kind: "comet-population", Version: recipeVersion, Parent: sol, Seed: &cometSeed, Count: &cometCount,
				Parameters: map[string]string{"basis": "Illustrative population. Ephemerides and source distribution unbound."},
			},
			"bay-fish": {
				Kind: "fish-school", Version: recipeVersion, Parent: bay, Seed: &fishSeed, Count: &fishCount,
				Parameters: map[string]string{"basis": "Illustrative school. Species mix and local water volume unbound."},
			},
			"bajor-cities": {
				Kind: "city-population", Version: recipeVersion, Parent: bajorPlanet, Seed: &citySeed, Count: &cityCount,
				Parameters: map[string]string{"basis": "Illustrative city count. Terrain and settlement distribution unbound."},
			},
		},
		Views: map[string]authoring.ViewIntent{
			"galaxy-overview": {
				Anchor: galaxy, Dependencies: []authoring.EntityPath{sgrA, sol, bajorSystem, nearMouth, farMouth},
				Description: "Milky Way overview with the Galactic centre, Sol, Bajor and the far-side wormhole mouth readable at galaxy scale.",
				Placement:   "Galaxy model and camera orientation unbound.",
			},
			"earth-orbit-imax": {
				Anchor: earth, Dependencies: []authoring.EntityPath{sun},
				Description: "IMAX view from Earth orbit across the sunlit atmospheric limb.",
				Placement:   "Orbital position, sun angle, lens and exposure unbound.",
			},
			"polo-fields-wide": {
				Anchor: poloFields, Dependencies: []authoring.EntityPath{diplodocus, earth, sun},
				Description: "Wide ground-level view with the full Diplodocus and enough field to convey scale.",
				Placement:   "Local terrain, animal pose and camera location unbound.",
			},
			"bajor-orbit-imax": {
				Anchor: bajorPlanet, Dependencies: []authoring.EntityPath{bajorSystem},
				Description: "IMAX view from Bajor orbit across the atmospheric limb.",
				Placement:   "Orbital position, illuminant, lens and exposure unbound.",
			},
			"bajor-city-telephoto": {
				Anchor: bajorCity, Dependencies: []authoring.EntityPath{bajorPlanet},
				Description: "Telephoto view of a featured city on Bajor, with the landscape behind it.",
				Placement:   "City site, vantage point and focal length unbound.",
			},
			"near-wormhole-wide": {
				Anchor: nearMouth, Dependencies: []authoring.EntityPath{bajorSystem, farMouth},
				Description: "Wide view from the Bajor side that frames the nearby wormhole mouth and its surrounding space.",
				Placement:   "Mouth geometry, local camera location and optical model unbound.",
			},
			"bajor-webb-to-idiran-webb": {
				Anchor: bajorWebb, Target: idiranWebb, LightPath: authoring.LightPathDirect,
				Dependencies: []authoring.EntityPath{nearMouth, farMouth},
				Description:  "At tick zero, the Bajor JWST looks for light emitted at the historical position of the Idiran JWST through ordinary space.",
				Placement:    directLightTime,
			},
			"idiran-webb-to-bajor-webb": {
				Anchor: idiranWebb, Target: bajorWebb, LightPath: authoring.LightPathDirect,
				Dependencies: []authoring.EntityPath{nearMouth, farMouth},
				Description:  "At tick zero, the Idiran JWST looks for light emitted at the historical position of the Bajor JWST through ordinary space.",
				Placement:    directLightTime,
			},
			"webb-pointing-map": {
				Anchor: galaxy, Dependencies: []authoring.EntityPath{bajorWebb, idiranWebb, nearMouth, farMouth},
				Description: "Top-down map looking along the Galactic pole at the authored epoch and successive observation times. For each telescope, mark its position at reception and the other telescope’s historical position where the light received then was emitted. Show the corresponding pointing direction when it can be solved.",
				Placement:   "Observation schedule, trajectories, emission times and emission locations unbound. Time-varying pointing directions and the physical curvature of each light path require separate calculations.",
			},
		},
	}
}
