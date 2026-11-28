# Font assets

`manifest.json` records each bundled font, its upstream location and checksum.
Original licenses and copyright notices live in `assets/<family>/`.
`Font.Licenses()` returns the accompanying texts for distribution.

Run `go generate ./pkg/fonts` from the repository root to verify the assets and
regenerate the Go entry points. From this directory, the generator accepts
`-source-dir /path/to/google-fonts` or `-download` to restore missing original
assets. Space Grotesk's supplemental static instance is reproduced with
`internal/generate/static-instance.py`.
