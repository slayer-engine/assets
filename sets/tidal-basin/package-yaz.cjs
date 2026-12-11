// Regenerates tidal-basin.yaz from the set and its checked-in assets.
const fs = require('node:fs');
const path = require('node:path');
const { packYaz } = require('../tools/pack-yaz.cjs');

const folder = __dirname;
const read = name => fs.readFileSync(path.join(folder, name));
const cataloguePath = process.env.SLAYER_SOURCE_CATALOGUE || path.join(folder, 'sources.yaml');
const catalogue = fs.readFileSync(cataloguePath, 'utf8');
const pin = catalogue.match(/^  - key: dcgis-tidal-basin-dtm-2024\n(?:    .*\n)+/m);
if (!pin) throw Error('Missing the DC GIS terrain pin');

const spring = read('spring.yaml').toString()
  .replace('    grove-footpath:\n', `    washington-lights:
      title: Washington Monument pyramidion, south face
      wide: 14
      location: {at: [1083.436,-142,160]}
      orientation: {look_at: [1083.436,-40.986,174]}
    washington-recess:
      title: Washington Monument observation windows and warning lamps
      wide: 13
      location: {at: [1102.436,-81,165.2]}
      orientation: {look_at: [1083.436,-40.986,168]}
    grove-footpath:
`)
  .replace(/(yoshino-\d+: \{kind: yoshino-cherry, seed: )(\d+)(, complexity: hull)/g,
    (_, before, seed, after) => before + (8 + Number(seed) % 2) + after);
const afternoon = spring.replace('Tidal Basin on an April morning', 'Tidal Basin on an April afternoon')
  .replace('timeofday: 1000', 'timeofday: 1630');
const dormant = spring
  .replaceAll('kind: yoshino-cherry,', 'kind: yoshino-cherry-bare,')
  .replace(/^      .*kind: fallen-cherry-petals,.*\n/gm, '');
const autumn = dormant.replace('Tidal Basin on an April morning', 'Tidal Basin on a November afternoon')
  .replace('date: "2027-04-14"', 'date: "2027-11-06"')
  .replace('timeofday: 1000', 'timeofday: 1430')
  .replaceAll('kind: american-elm,', 'kind: american-elm-autumn,')
  .replace('species: london-plane}}', 'species: london-plane}, season: autumn}')
  .replace('name: established spring turf', 'name: late autumn turf')
  .replace('[0.061, 0.114, 0.029]', '[0.108, 0.136, 0.038]')
  .replace('[0.207, 0.251, 0.082]', '[0.223, 0.228, 0.071]');

const eveningLighting = read('winter-lighting.yaml').toString();

const winter = dormant.replace('Tidal Basin on an April morning', 'Tidal Basin on a January evening')
  .replace('date: "2027-04-14"', 'date: "2027-01-24"')
  .replace('timeofday: 1000', 'timeofday: 1845')
  .replace('value: -4, unit: h', 'value: -5, unit: h')
  .replaceAll('kind: american-elm,', 'kind: american-elm-bare,')
  .replace('species: london-plane}}', 'species: london-plane}, season: winter}')
  .replace(/^      .*kind: basin-fine-turf,.*\n/gm, '')
  .replace('name: established spring turf', 'name: snow cover over turf')
  .replace('[0.061, 0.114, 0.029]', '[0.77, 0.83, 0.90]')
  .replace('[0.207, 0.251, 0.082], relief: 0.025', '[0.89, 0.92, 0.96], relief: 0.007')
  .replace('Authored turf colours and visible tuft relief across dry ground.', 'Authored continuous snow cover over dry ground.')
  .replace('name: compact blond dirt footpath', 'name: compacted snow on footpath')
  .replace('[0.39, 0.293, 0.145]', '[0.66, 0.71, 0.78]')
  .replace('[0.61, 0.484, 0.263]', '[0.86, 0.89, 0.93]')
  .replace('Authored blond mineral dirt, following the shoreline path and curving between the grove trees.',
    'Authored compacted snow along the footpath.')
  .replace('[0.46, 0.359, 0.194]', '[0.72, 0.77, 0.83]')
  .replace('[0.553, 0.528, 0.452]', '[0.72, 0.75, 0.78]')
  .replace('kind: washington-monument', 'kind: washington-monument-lit')
  .replace('wind: {value: 2.9, unit: m/s}', 'wind: {value: 0.55, unit: m/s}')
  .replace('Authored light breeze over a sheltered basin.', 'Authored near-calm basin for the winter reflection study.')
  .replace(/^    floods:\n[\s\S]*?(?=^    ocean:)/m, eveningLighting);

function blueHour(scene, night, dusk) {
  return scene.replace('timeofday: ' + night, 'timeofday: ' + dusk)
  .replace('wind: {value: 0.55, unit: m/s}', 'wind: {value: 0.25, unit: m/s}')
  .replace('[0.025, 0.033, 0.055]', '[0.043, 0.111, 0.240]')
  .replace('[0.004, 0.008, 0.021]', '[0.010, 0.032, 0.105]')
  .replace('[0.009, 0.014, 0.023]', '[0.014, 0.028, 0.058]')
  .replace('Authored clear winter night with urban skyglow.', 'Authored clear winter blue-hour sky.');
}
const dusk = blueHour(winter.replace('Tidal Basin on a January evening', 'Tidal Basin in January blue hour'), 1845, 1745);

const compositions = {
  seawall: 'seawall-arbor',
  grove: 'grove-footpath',
  elm: 'elm-study',
  lawn: 'fine-turf',
  fisheye: 'seawall-fisheye',
  across: 'washington-across',
  bower: 'cherry-bower',
  memorial: 'north-portico',
};
const views = {};
for (const [season, scene] of Object.entries({spring: 'spring.yaml', fall: 'autumn.yaml', winter: 'winter.yaml'})) {
  for (const [shot, name] of Object.entries(compositions)) {
    views[season + '-' + shot] = [scene, name];
  }
}
views['spring-afternoon'] = ['spring-afternoon.yaml', 'washington-across'];
views['autumn-memorial'] = views['fall-memorial'];
views['autumn-grove'] = views['fall-bower'];
views['winter-washington-lights'] = ['winter.yaml', 'washington-lights'];
views['winter-washington-recess'] = ['winter.yaml', 'washington-recess'];
views['spring-washington-recess'] = ['spring.yaml', 'washington-recess'];
views['winter-jefferson-reflection'] = ['winter.yaml', 'jefferson-reflection'];
views['winter-jefferson-west'] = ['winter.yaml', 'jefferson-west-water'];
views['dusk-jefferson-reflection'] = ['winter-dusk.yaml', 'jefferson-reflection'];
views['dusk-jefferson-west'] = ['winter-dusk.yaml', 'jefferson-west-water'];
function headerFor(scene, cameras) {
  return [
  'version: 1', 'world: tidal-basin', 'scene: ' + scene, 'cameras:',
  ...Object.entries(cameras).map(([id, [scene, name]]) => `  ${id}: {name: ${name}, scene: ${scene}}`),
  'entities:',
  '  basin: {kind: park, scale: locale, selector: tidal-basin}',
  '  terrain: {kind: terrain, parent: basin, asset: sources.yaml}',
  '  seawall: {kind: masonry, parent: basin, asset: assets/basin-seawall.glb}',
  '  jefferson: {kind: memorial, parent: basin, selector: jefferson-memorial}',
  '  stone-of-hope: {kind: memorial, parent: basin, selector: stone-of-hope}',
  '  washington: {kind: monument, parent: basin, selector: washington-monument}',
  '  yoshinos: {kind: grove, parent: basin, selector: yoshino-cherry}',
  '  elms: {kind: grove, parent: basin, selector: american-elm}',
  '  grass: {kind: lawn, parent: basin, selector: basin-fine-turf}',
  '  water: {kind: water, parent: basin, selector: tidal-water}',
  ];
}
const terrainAndMasonry = [
  ['sources.yaml', 'sources:\n' + pin[0]],
  ['basin-canopy.yaml', read('basin-canopy.yaml')],
  ['assets/basin-seawall.glb', read('assets/basin-seawall.glb')],
];
function writeBundle(output, scene, cameras, assets) {
  const document = headerFor(scene, cameras).join('\n') + '\n';
  packYaz(path.join(folder, output), document, assets.concat(terrainAndMasonry));
}
writeBundle('tidal-basin.yaz', 'spring.yaml', views, [
  ['spring.yaml', spring],
  ['spring-afternoon.yaml', afternoon],
  ['autumn.yaml', autumn],
  ['winter.yaml', winter],
  ['winter-dusk.yaml', dusk],
]);

function evening(scene, title, daytime, night) {
  return scene.replace(/^  name: .*$/m, '  name: ' + title)
    .replace('timeofday: ' + daytime, 'timeofday: ' + night)
    .replace('kind: washington-monument', 'kind: washington-monument-lit')
    .replace('wind: {value: 2.9, unit: m/s}', 'wind: {value: 0.55, unit: m/s}')
    .replace('Authored light breeze over a sheltered basin.', 'Authored near-calm basin for the evening reflection study.')
    .replace(/^    floods:\n[\s\S]*?(?=^    ocean:)/m, eveningLighting);
}

const seasonalViews = {};
const seasonalAssets = [];
for (const [season, base, daytime, night, twilight] of [
  ['spring', spring, 1000, 2110, 2010],
  ['fall', autumn, 1430, 1925, 1825],
]) {
  const nightName = season + '-night.yaml';
  const duskName = season + '-blue-hour.yaml';
  const lit = evening(base, 'Tidal Basin after dark in ' + season, daytime, night);
  const blue = blueHour(lit.replace('Tidal Basin after dark', 'Tidal Basin at blue hour'), night, twilight);
  seasonalAssets.push([nightName, lit.replaceAll('winter', season)], [duskName, blue.replaceAll('winter', season)]);
  seasonalViews[season + '-blue-hour'] = [duskName, 'jefferson-reflection'];
  seasonalViews[season + '-portico'] = [nightName, 'north-portico'];
  seasonalViews[season + '-reflection'] = [nightName, 'jefferson-reflection'];
  seasonalViews[season + '-west'] = [nightName, 'jefferson-west-water'];
}
writeBundle('jefferson-seasons.yaz', 'spring-night.yaml', seasonalViews, seasonalAssets);

// Loose banks of cumulus at different bearings keep the low eastern sun
// clear and put clouds behind the south-facing and wide-angle views too.
const morningClouds = [
  [350, 7, 4], [358, 9, 7], [7, 13, 8], [17, 10, 6], [25, 14, 5], [39, 17, 8],
  [49, 20, 7], [58, 15, 6], [68, 22, 6], [86, 25, 8], [98, 18, 6],
  [111, 14, 7], [122, 17, 9], [135, 12, 7], [145, 14, 5],
  [157, 7, 4], [166, 10, 6], [176, 15, 8], [186, 12, 7], [199, 13, 5],
  [209, 23, 8], [222, 18, 7], [234, 14, 6], [245, 10, 4],
  [255, 12, 5], [266, 16, 7], [278, 13, 6], [291, 17, 7],
  [310, 8, 4], [320, 12, 7], [332, 13, 8], [342, 10, 6],
];
const morningSky = morningClouds.map(([azimuth, elevation, radius], i) =>
  `        - {azimuth: ${azimuth}, elevation: ${elevation}, radius: ${radius}, seed: ${299 + i*19}}`).join('\n');
const morning = spring.replace('Tidal Basin on an April morning', 'Tidal Basin in April golden hour')
  .replace('timeofday: 1000', 'timeofday: 710\n  sun: {tint: [1, 0.67, 0.39]}')
  .replace('[0.168, 0.175, 0.185]', '[0.139, 0.151, 0.177]')
  .replace('[0.58, 0.71, 0.87]', '[0.78, 0.62, 0.50]')
  .replace('[0.16, 0.34, 0.64]', '[0.16, 0.34, 0.68]')
  .replace(/(^      clouds:\n)(?:^        - .*\n)+/m, (_, key) => key + morningSky + '\n');
const morningViews = Object.fromEntries(Object.entries({
  ...compositions,
  'jefferson-reflection': 'jefferson-reflection',
  'jefferson-west': 'jefferson-west-water',
}).map(([name, camera]) => ['morning-' + name, ['spring-golden-hour.yaml', camera]]));
writeBundle('tidal-basin-golden-hour.yaz', 'spring-golden-hour.yaml', morningViews, [
  ['spring-golden-hour.yaml', morning],
]);
