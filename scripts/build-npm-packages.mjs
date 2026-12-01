#!/usr/bin/env node
import { execFileSync } from "node:child_process";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const repoRoot = path.resolve(__dirname, "..");
const rootPkgSrcDir = path.join(repoRoot, "npm", "ideatree");
const distNpmDir = path.join(repoRoot, "dist", "npm");

const SCOPE = "@masteryogo";
const BASE_NAME = "ideatree";

const TARGETS = [
  { key: "win32-x64", os: "win32", cpu: "x64", goos: "windows", goarch: "amd64", binName: "ideatree.exe" },
  { key: "darwin-arm64", os: "darwin", cpu: "arm64", goos: "darwin", goarch: "arm64", binName: "ideatree" },
  { key: "darwin-x64", os: "darwin", cpu: "x64", goos: "darwin", goarch: "amd64", binName: "ideatree" },
  { key: "linux-x64", os: "linux", cpu: "x64", goos: "linux", goarch: "amd64", binName: "ideatree" },
  { key: "linux-arm64", os: "linux", cpu: "arm64", goos: "linux", goarch: "arm64", binName: "ideatree" },
];

function parseArgs(argv) {
  let version = "";
  let only = "";
  for (let i = 0; i < argv.length; i++) {
    if (argv[i] === "--version" && argv[i + 1]) {
      version = argv[++i];
    } else if (argv[i].startsWith("--version=")) {
      version = argv[i].slice("--version=".length);
    } else if (argv[i] === "--only" && argv[i + 1]) {
      only = argv[++i];
    } else if (argv[i].startsWith("--only=")) {
      only = argv[i].slice("--only=".length);
    }
  }
  return { version, only };
}

function resolveGoBinary() {
  if (process.env.GO_BIN) return process.env.GO_BIN;
  if (process.platform === "win32") {
    const defaultWinGo = "C:\\Program Files\\Go\\bin\\go.exe";
    if (fs.existsSync(defaultWinGo)) return defaultWinGo;
  }
  return "go";
}

function main() {
  const args = parseArgs(process.argv.slice(2));
  const rootPkg = JSON.parse(fs.readFileSync(path.join(rootPkgSrcDir, "package.json"), "utf8"));
  const version = (args.version || rootPkg.version).replace(/^v/, "").trim();

  if (!/^\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$/.test(version)) {
    throw new Error(`Invalid semver version: "${version}"`);
  }

  const selectedTargets = args.only
    ? TARGETS.filter((t) => args.only.split(",").includes(t.key))
    : TARGETS;

  if (selectedTargets.length === 0) {
    throw new Error(`No matching target for --only=${args.only}`);
  }

  const goBin = resolveGoBinary();
  fs.rmSync(distNpmDir, { recursive: true, force: true });
  fs.mkdirSync(distNpmDir, { recursive: true });

  console.log(`Building ${SCOPE}/${BASE_NAME} v${version} (${selectedTargets.length} targets)...`);

  for (const target of selectedTargets) {
    const pkgName = `${SCOPE}/${BASE_NAME}-${target.key}`;
    const pkgDir = path.join(distNpmDir, "platforms", target.key);
    const binDir = path.join(pkgDir, "bin");
    const outBin = path.join(binDir, target.binName);

    fs.mkdirSync(binDir, { recursive: true });

    const env = {
      ...process.env,
      CGO_ENABLED: "0",
      GOOS: target.goos,
      GOARCH: target.goarch,
    };

    execFileSync(
      goBin,
      [
        "build",
        "-trimpath",
        "-ldflags",
        `-s -w -X main.version=${version}`,
        "-o",
        outBin,
        "./cmd/ideatree",
      ],
      { cwd: repoRoot, env, stdio: "inherit" }
    );

    if (target.os !== "win32") {
      fs.chmodSync(outBin, 0o755);
    }

    const platformPkg = {
      name: pkgName,
      version,
      description: `Prebuilt ${target.key} native binary for ${SCOPE}/${BASE_NAME}`,
      license: rootPkg.license,
      repository: rootPkg.repository,
      os: [target.os],
      cpu: [target.cpu],
      files: ["bin/"],
      preferUnplugged: true,
      publishConfig: {
        access: "public",
      },
    };

    fs.writeFileSync(path.join(pkgDir, "package.json"), JSON.stringify(platformPkg, null, 2) + "\n", "utf8");

    const sizeMB = (fs.statSync(outBin).size / (1024 * 1024)).toFixed(2);
    console.log(`  ok  ${pkgName}@${version} -> ${target.binName} (${sizeMB} MB)`);
  }

  // Stage root wrapper package with synchronized version & optionalDependencies
  const rootDistDir = path.join(distNpmDir, BASE_NAME);
  fs.mkdirSync(path.join(rootDistDir, "bin"), { recursive: true });
  const wrapperSrc = fs
    .readFileSync(path.join(rootPkgSrcDir, "bin", "ideatree.js"), "utf8")
    .replace(/\r\n/g, "\n");
  const wrapperDest = path.join(rootDistDir, "bin", "ideatree.js");
  fs.writeFileSync(wrapperDest, wrapperSrc, "utf8");
  if (process.platform !== "win32") {
    fs.chmodSync(wrapperDest, 0o755);
  }

  const readmeSrc = path.join(repoRoot, "README.md");
  if (fs.existsSync(readmeSrc)) {
    fs.copyFileSync(readmeSrc, path.join(rootDistDir, "README.md"));
  }

  const optionalDependencies = {};
  for (const target of TARGETS) {
    optionalDependencies[`${SCOPE}/${BASE_NAME}-${target.key}`] = version;
  }

  const stagedRootPkg = {
    ...rootPkg,
    version,
    optionalDependencies,
  };
  fs.writeFileSync(
    path.join(rootDistDir, "package.json"),
    JSON.stringify(stagedRootPkg, null, 2) + "\n",
    "utf8"
  );

  console.log(`  ok  ${SCOPE}/${BASE_NAME}@${version} -> ${path.relative(repoRoot, rootDistDir)}`);
}

main();
