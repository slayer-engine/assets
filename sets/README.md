# Slayer sets

This is the companion library of authored scenes and places, jobs, films,
and Vaults packages for Slayer. Studies of one thing are in `../models/`.
The engine, schemas, built-in constructors, and the small set of engine
goldens live in the Slayer checkout.

## Start here

- [Open, check, and render a scene](../docs/getting-started.md)
- [Author and move portable scenes](../docs/authoring.md)
- [Find a collection or project](../docs/collections.md)
- [Work with companion revisions and verify changes](../docs/maintenance.md)
- [Searching, the film project](searching/README.md)

Pin a companion revision alongside the Slayer revision when a render
needs to be reproducible. This library lives in the `sets/` directory
of the assets repository.

Set `SLAYER_SETS` to the absolute path of that directory in a local
checkout to browse it in Ferruccio and use it in Slayer's companion
integration tests. You can also pass an absolute file path to Slayer
directly.
