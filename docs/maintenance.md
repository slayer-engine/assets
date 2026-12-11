# Maintain the companion library

Record the Slayer and companion revisions for a test, render, or archive
regeneration. For a migration that needs a new engine feature, land the
reader and its tests before making the companion files depend on it.

For a scene move:

1. Inventory the scene and the files it names, including sources, jobs,
   audio, and archive members.
2. Copy authored files to their project directory. Preserve the original
   bytes of fixed assets and update references that depended on the old
   checkout layout.
3. Assess the moved scene from its new location. For a film, run its plan
   checker and check a bounded representative shot when the required
   media and renderer are available.
4. Run affected Slayer tests through Game with `SLAYER_SETS` pointing
   to the `sets/` directory of the assets checkout. Keep small
   synthetic fixtures in Slayer for engine behavior that needs to be
   checked without the companion.
5. For a packed scene, regenerate twice and compare bytes. Check that
   the archive still selects the intended cameras and carries its scene
   dependencies.
6. Remove the engine-side copies once the companion copies and their
   callers are verified. Update the entry-point documentation.

A missing companion checkout or missing optional fixture should produce
an explicit skip in the relevant integration test. A fixture that is
present and fails to load should still fail the test.
