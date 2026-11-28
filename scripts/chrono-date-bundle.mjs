import { readFileSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { spawnSync } from "node:child_process";
import { createRequire } from "node:module";
import { gzipSync } from "node:zlib";

const [project, compiler, mode] = process.argv.slice(2);
if (!project || !compiler || (mode && mode !== "--check")) {
  throw new Error("Usage: node scripts/chrono-date-bundle.mjs NPM_PROJECT ESBUILD [--check]");
}

const cwd = resolve(project);
const esbuild = resolve(compiler);
const root = fileURLToPath(new URL("../internal/datedemo/", import.meta.url));
const require = createRequire(resolve(cwd, "package.json"));
const manifest = JSON.parse(readFileSync(resolve(root, "chrono/manifest.json"), "utf8"));
for (const [name, version] of Object.entries(manifest.versions)) {
  if (name !== "esbuild") {
    const metadata = JSON.parse(readFileSync(resolve(cwd, "node_modules", name, "package.json"), "utf8"));
    if (metadata.version !== version) throw new Error(`Expected ${name}@${version}`);
  }
}

function build(args, input) {
  const { status, stdout, stderr, error } = spawnSync(esbuild, args, { cwd, input });
  if (error) throw error;
  if (status !== 0) throw new Error(`esbuild failed: ${stderr}`);
  return stdout;
}

if (build(["--version"]).toString().trim() !== manifest.versions.esbuild) {
  throw new Error(`Expected esbuild ${manifest.versions.esbuild}`);
}

function writeOrCheck(path, data) {
  if (mode === "--check") {
    if (!readFileSync(path).equals(data)) throw new Error(`Generated output differs: ${path}`);
  } else {
    writeFileSync(path, data);
  }
}

const source = readFileSync(resolve(root, "chrono/entry.js"));
const bundle = build([
  "--bundle", "--format=iife", "--platform=node", "--target=es2020",
  "--keep-names", "--sourcefile=chrono-date-entry.js", "--log-level=warning",
], source);
writeOrCheck(resolve(root, "chrono/bundle.js.gz"), gzipSync(bundle, { level: 9 }));

const chrono = require("chrono-node");
const fixturePath = resolve(root, "testdata/chrono.json");
const fixtures = JSON.parse(readFileSync(fixturePath, "utf8"));
for (const group of fixtures) {
  process.env.TZ = group.location;
  const reference = new Date(group.reference);
  for (const sample of group.cases) {
    const result = chrono.parseDate(sample.text, reference);
    sample.result = result?.toISOString() ?? null;
  }
}
writeOrCheck(fixturePath, Buffer.from(`${JSON.stringify(fixtures, null, 2)}\n`));
