// Package the scene and its exact assembly profiles in one Vaults document.
const fs = require('node:fs');
const path = require('node:path');
const { packYaz } = require('../tools/pack-yaz.cjs');

const files = ['installation.yaml', 'site.yaml', 'reactor.yaml', 'turbine-generator.yaml'];
const document = `version: 1
world: san-onofre
scene: installation.yaml
cameras:
  site: {name: site}
  dusk: {name: site, scene: dusk.yaml}
  reactor: {name: reactor, scene: cutaway.yaml}
  turbine: {name: turbine, scene: cutaway.yaml}
entities:
  site: {kind: gadget, scale: terrestrial, selector: site}
  unit-2: {kind: group, parent: site}
  unit-3: {kind: group, parent: site}
  reactor-2: {kind: gadget, parent: unit-2, selector: unit-2-reactor, asset: reactor.yaml}
  reactor-3: {kind: gadget, parent: unit-3, selector: unit-3-reactor, asset: reactor.yaml}
  turbine-2: {kind: gadget, parent: unit-2, selector: unit-2-turbine, asset: turbine-generator.yaml}
  turbine-3: {kind: gadget, parent: unit-3, selector: unit-3-turbine, asset: turbine-generator.yaml}
`;
const assets = files.map(file => [file, fs.readFileSync(path.join(__dirname, file))]);
const source = fs.readFileSync(path.join(__dirname, 'installation.yaml'), 'utf8');
const dusk = source
  .replace('[1.5, 1.38, 1.22]', '[0.24, 0.20, 0.17]')
  .replace('[0.59, 0.72, 0.92]', '[0.08, 0.10, 0.16]')
  .replace('[0.42, 0.55, 0.68]', '[0.045, 0.055, 0.09]')
  .replace('[0.18, 0.32, 0.52]', '[0.012, 0.02, 0.045]')
  .replace('[0.18, 0.20, 0.20]', '[0.02, 0.025, 0.035]')
  .replace('    suns:\n', `    spots:
      unit-2-containment-wash: {at: [-85, -62, 14], aim: [55, 62, 18], cone: 40, soft: 27, temperature: 4200, strength: 3500, source: eye}
      unit-3-containment-wash: {at: [85, -62, 14], aim: [-55, 62, 18], cone: 40, soft: 27, temperature: 4200, strength: 3500, source: eye}
    suns:\n`);
const cutaway = source.replaceAll('component: assembled', 'component: cutaway')
  .replace('file: reactor.yaml, component: cutaway', 'file: reactor-open.yaml, component: cutaway');
const reactor = fs.readFileSync(path.join(__dirname, 'reactor.yaml'), 'utf8');
const openReactor = reactor.split('\n').map(line => {
  if (!line.includes('id: shell,') || !line.includes('kind: ring')) return line;
  return line.replace(', cover: true', '').replace(/(length: [0-9.]+)(}})$/, '$1, sweep-deg: 240$2');
}).join('\n');
assets.push(['dusk.yaml', dusk], ['cutaway.yaml', cutaway], ['reactor-open.yaml', openReactor]);
packYaz(path.join(__dirname, 'san-onofre.yaz'), document, assets);
