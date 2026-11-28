# Chrono for the native date examples

The Gallery and `examples/date-composition` embed the English entry point from
`chrono-node` 2.8.4 and its `dayjs` 1.11.13 dependency. `manifest.json` records
the fixed shadcn lockfile and npm release checksums used to verify the source
archives. Goja runs the bundle in process. The supplied Go reference controls
the JavaScript local date operations, including skipped and repeated hours.
The app can use its date picker offline.

To reproduce the bundle, install the pinned npm versions into a temporary
project and pass that project and its esbuild executable to the generator.
Run from the repository root. The generated Go tests use the saved fixtures
and can run offline.

```sh
npm install --prefix /tmp/chrono-project --ignore-scripts --save-exact \
    chrono-node@2.8.4 dayjs@1.11.13 esbuild@0.28.1
node scripts/chrono-date-bundle.mjs /tmp/chrono-project \
    /tmp/chrono-project/node_modules/.bin/esbuild --check
```

Omit `--check` to regenerate after editing the entry point or the phrases in
the [fixtures](../testdata/chrono.json). The generator runs the original npm package under
Node in UTC, America/New_York and Asia/Tehran to record the expected instants.
Runtime license notices are in `licenses/` and ship with the associated macOS
apps. [Fixed shadcn lockfile](https://github.com/shadcn-ui/ui/blob/8ab27715521cbd4f87ae6886cd989cbb678f6de7/pnpm-lock.yaml)
