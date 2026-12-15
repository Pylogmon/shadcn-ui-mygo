import { createHash } from "node:crypto";
import { mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { spawnSync } from "node:child_process";
import { gzipSync } from "node:zlib";

const args = process.argv.slice(2);
const check = args.at(-1) === "--check";
if (check) args.pop();
if ((args.length !== 0 && args.length !== 2) || args.some((arg) => arg.startsWith("-"))) {
  throw new Error("Usage: node scripts/chrono-date-bundle.mjs [NPM_PROJECT ESBUILD] [--check]");
}

const root = fileURLToPath(new URL("../internal/datedemo/chrono/", import.meta.url));
const manifestPath = join(root, "manifest.json");
const readJSON = (path) => JSON.parse(readFileSync(path, "utf8"));
const manifest = readJSON(manifestPath);

function run(command, args, options) {
  const { status, stdout, stderr, error } = spawnSync(command, args, options);
  if (error) throw error;
  if (status !== 0) throw new Error(`${command} failed: ${stderr}`);
  return stdout;
}

function install(cwd) {
  writeFileSync(join(cwd, "package.json"), JSON.stringify({
    private: true,
    dependencies: manifest.versions,
  }));
  // npm.cmd needs the Windows command interpreter. Only pass fixed npm flags.
  const [command, ...prefix] = process.platform === "win32"
    ? [process.env.ComSpec || "cmd.exe", "/d", "/c", "npm.cmd"]
    : ["npm"];
  const npm = (args) => run(command, [
    ...prefix, ...args, "--ignore-scripts", "--no-audit", "--no-fund",
  ], { cwd });
  npm(["install", "--package-lock-only"]);
  const { packages } = readJSON(join(cwd, "package-lock.json"));
  for (const [name, integrity] of Object.entries(manifest.npmIntegrity)) {
    if (packages[`node_modules/${name}`]?.integrity !== integrity) {
      throw new Error(`NPM integrity changed for ${name}`);
    }
  }
  npm(["ci"]);
}

function bundle(cwd, command, prefix) {
  for (const [name, version] of Object.entries(manifest.versions)) {
    if (name === "esbuild") continue;
    const metadata = readJSON(join(cwd, "node_modules", name, "package.json"));
    if (metadata.version !== version) throw new Error(`Expected ${name}@${version}`);
  }
  const build = (args, input) => run(command, [...prefix, ...args], { cwd, input });
  if (build(["--version"]).toString().trim() !== manifest.versions.esbuild) {
    throw new Error(`Expected esbuild ${manifest.versions.esbuild}`);
  }

  const source = readFileSync(join(root, "entry.js"));
  const js = build([
    "--bundle", "--format=iife", "--platform=node", "--target=es2020",
    "--keep-names", "--sourcefile=chrono-date-entry.js", "--log-level=warning",
  ], source);
  const compressed = gzipSync(js, { level: 9 });
  // zlib writes the host OS into the gzip header (19 on macOS, 3 on Linux).
  // Pin it to 255 ("unknown") so every platform produces the same bytes.
  compressed[9] = 255;
  const digest = createHash("sha256").update(compressed).digest("hex");
  const bundlePath = join(root, "bundle.js.gz");
  if (check) {
    if (!readFileSync(bundlePath).equals(compressed)) {
      throw new Error(`Generated output differs: ${bundlePath}`);
    }
    if (manifest.bundleSHA256 !== digest) throw new Error("Chrono bundle checksum differs from manifest");
  } else {
    writeFileSync(bundlePath, compressed);
    if (manifest.bundleSHA256 !== digest) {
      manifest.bundleSHA256 = digest;
      writeFileSync(manifestPath, JSON.stringify(manifest, null, 2) + "\n");
    }
  }
}

if (args.length) {
  const [project, compiler] = args;
  bundle(resolve(project), resolve(compiler), []);
} else {
  const project = mkdtempSync(join(tmpdir(), "mygo-chrono-"));
  try {
    install(project);
    bundle(project, process.execPath, [join(project, "node_modules/esbuild/bin/esbuild")]);
  } finally {
    rmSync(project, { recursive: true, force: true });
  }
}
