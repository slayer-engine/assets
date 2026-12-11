const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync } = require('node:child_process');

// Let Slayer write and validate the archive from the authored files.
function packYaz(output, document, files) {
  const staging = fs.mkdtempSync(path.join(os.tmpdir(), 'slayer-yaz-'));
  try {
    fs.writeFileSync(path.join(staging, 'yaz.yaml'), document);
    for (const [name, contents] of files) {
      const file = path.join(staging, name);
      fs.mkdirSync(path.dirname(file), {recursive: true});
      fs.writeFileSync(file, contents);
    }
    execFileSync(process.env.SLAYER_BIN || 'slayer',
      ['vaults', 'pack', staging, '--out', output], {stdio: 'inherit'});
  } finally {
    fs.rmSync(staging, {recursive: true, force: true});
  }
}

module.exports = { packYaz };
