# Fixed button style measurements

`metrics.json` records the fixed `.cn-button` and `.cn-button-size-*` measurements
for Vega, Nova, Maia, Lyra, Mira, Luma, Rhea and Sera. Padding, gap and graphic
sizes use the source's 4-DIP spacing unit. Radius samples use a 20-DIP radius
token to exercise the proportional radii and the explicit caps.

To regenerate, download `apps/v4/app/globals.css` and `style-*.css` from
`apps/v4/registry/styles` at shadcn commit
`8ab27715521cbd4f87ae6886cd989cbb678f6de7` into one directory. Vega can also be
read from the archived repository copy. The extractor checks the original
SHA-256 values in the fixed [source manifest](../../../../docs/upstream.json).

```sh
python3 pkg/control/testdata/shadcn-button-styles/metrics.py /path/to/css > metrics.json
```

Native tests verify actual layout for all 64 styles and sizes, painted corners,
dark outline surfaces and hover feedback. They also cover Sera's visible
uppercase caption and preserved accessible name.
