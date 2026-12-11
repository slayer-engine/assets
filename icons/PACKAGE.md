# icons

rg search terms: application icon, app icon, Miami icon, PNG dark light,
icons.PNG, favicon, viewer icon, 1024 icon

**What it is.** Holds Slayer's application icon as two embedded 1024 by 1024
PNG files, one for dark and one for light appearance. `PNG(dark)` returns the
bytes of the one asked for. It draws and decides nothing else.

**Where it sits.** Its own Go module in the assets repository,
`github.com/slayer-engine/assets/icons`, moved from Slayer's
`internal/appicon`. Imported by grissom and by Slayer's door `catalogue`.
It imports no other package.

**Start reading at.** `icon.go` (short) and the `README.md` beside it.

**Notes.** The README says the images are copied unchanged from Miami's
`dist/`; the code does not check this.
