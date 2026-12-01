#!/usr/bin/env node
"use strict";

const { spawnSync } = require("node:child_process");

const PLATFORMS = {
  "win32-x64": { pkg: "@masteryogo/ideatree-win32-x64", bin: "bin/ideatree.exe" },
  "darwin-arm64": { pkg: "@masteryogo/ideatree-darwin-arm64", bin: "bin/ideatree" },
  "darwin-x64": { pkg: "@masteryogo/ideatree-darwin-x64", bin: "bin/ideatree" },
  "linux-x64": { pkg: "@masteryogo/ideatree-linux-x64", bin: "bin/ideatree" },
  "linux-arm64": { pkg: "@masteryogo/ideatree-linux-arm64", bin: "bin/ideatree" },
};

function resolveBinary() {
  if (process.env.IDEATREE_BIN) {
    return process.env.IDEATREE_BIN;
  }

  const key = `${process.platform}-${process.arch}`;
  const target = PLATFORMS[key];
  if (!target) {
    process.stderr.write(
      `ideatree: unsupported platform ${key}. Supported: ${Object.keys(PLATFORMS).join(", ")}.\n`
    );
    process.exit(1);
  }

  try {
    return require.resolve(`${target.pkg}/${target.bin}`);
  } catch {
    process.stderr.write(
      `ideatree: native binary package ${target.pkg} was not installed.\n` +
        `Try reinstalling without --no-optional (e.g. npx -y @masteryogo/ideatree).\n`
    );
    process.exit(1);
  }
}

const binPath = resolveBinary();
const res = spawnSync(binPath, process.argv.slice(2), { stdio: "inherit" });

if (res.error) {
  process.stderr.write(`ideatree: failed to start ${binPath}: ${res.error.message}\n`);
  process.exit(1);
}

if (res.signal) {
  process.kill(process.pid, res.signal);
}

process.exit(res.status ?? 0);
