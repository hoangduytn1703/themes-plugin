#!/usr/bin/env node
/**
 * Installer for Antigravity Theme Studio Plugin (Go zero-dependency sidecar).
 * Inspired by agy-tools atomic binary install & absolute sidecar path conventions:
 * 1. Builds static zero-dep Go binary sidecars/theme-daemon/theme-daemon
 * 2. Patches ALL Antigravity Desktop launchers (App Menu, ~/Desktop, Autostart, CLI) with backup
 * 3. Atomically installs bundle to ~/.gemini/config/plugins/themes-plugin with absolute binary path in sidecar.json
 * 4. Signals any running older theme-daemon so Antigravity respawns the updated binary immediately
 *
 * Usage:
 *   node scripts/install.mjs [--skip-build] [--skip-launcher]
 */

import { execFileSync } from "node:child_process";
import {
  chmodSync,
  cpSync,
  existsSync,
  mkdirSync,
  readFileSync,
  renameSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { patchLauncher } from "./launcher.mjs";

const __dirname = dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = resolve(__dirname, "..");
const SIDECAR_SRC = join(REPO_ROOT, "sidecars", "theme-daemon");
const BINARY_PATH = join(SIDECAR_SRC, "theme-daemon");
const PLUGIN_NAME = "themes-plugin";
const PLUGIN_INSTALL_DIR = join(homedir(), ".gemini", "config", "plugins", PLUGIN_NAME);

const args = new Set(process.argv.slice(2));
const skipBuild = args.has("--skip-build");
const skipLauncher = args.has("--skip-launcher");

function findGo() {
  for (const candidate of [
    join(homedir(), ".local", "go", "bin", "go"),
    "/usr/local/go/bin/go",
    "go",
  ]) {
    try {
      execFileSync(candidate, ["version"], { stdio: "ignore" });
      return candidate;
    } catch {}
  }
  return null;
}

function buildGoBinary() {
  if (skipBuild && existsSync(BINARY_PATH)) {
    return { built: false, skipped: true, path: BINARY_PATH };
  }
  const goBin = findGo();
  if (!goBin) {
    if (existsSync(BINARY_PATH)) {
      return { built: false, prebuilt: true, path: BINARY_PATH };
    }
    throw new Error("Go binary not found and prebuilt theme-daemon missing.");
  }
  const tmpBuild = `${BINARY_PATH}.${process.pid}.tmp`;
  execFileSync(goBin, ["build", "-trimpath", "-ldflags=-s -w", "-o", tmpBuild, "."], {
    cwd: SIDECAR_SRC,
    env: { ...process.env, CGO_ENABLED: "0" },
    stdio: "inherit",
  });
  chmodSync(tmpBuild, 0o755);
  renameSync(tmpBuild, BINARY_PATH);
  return { built: true, goBin, path: BINARY_PATH };
}

function installBundle() {
  const sidecarInstallDir = join(PLUGIN_INSTALL_DIR, "sidecars", "theme-daemon");
  mkdirSync(sidecarInstallDir, { recursive: true });

  for (const rel of ["plugin.json", "mcp_config.json", "README.md", "assets"]) {
    const src = join(REPO_ROOT, rel);
    if (existsSync(src)) {
      cpSync(src, join(PLUGIN_INSTALL_DIR, rel), { recursive: true });
    }
  }

  // Atomic binary install (prevents ETXTBSY while sidecar is running)
  const dstBin = join(sidecarInstallDir, "theme-daemon");
  const tmpBin = `${dstBin}.${process.pid}.tmp`;
  cpSync(BINARY_PATH, tmpBin);
  chmodSync(tmpBin, 0o755);
  renameSync(tmpBin, dstBin);

  // Write sidecar.json with absolute path to binary (reliable regardless of sidecar runner CWD)
  const sidecarCfg = JSON.parse(readFileSync(join(SIDECAR_SRC, "sidecar.json"), "utf8"));
  sidecarCfg.command = dstBin;
  writeFileSync(
    join(sidecarInstallDir, "sidecar.json"),
    JSON.stringify(sidecarCfg, null, 2) + "\n",
    "utf8"
  );

  // Cleanly signal any running older theme-daemon so Antigravity respawns the new binary
  try {
    execFileSync("pkill", ["-TERM", "-x", "theme-daemon"], { stdio: "ignore" });
  } catch {}

  return { mode: "binary-bundle", path: PLUGIN_INSTALL_DIR, binary: dstBin };
}

try {
  const buildResult = buildGoBinary();
  const launcherResult = skipLauncher ? { skipped: true } : patchLauncher();
  const pluginResult = installBundle();

  console.log(
    JSON.stringify(
      {
        installed: true,
        build: buildResult,
        plugin: pluginResult,
        launcher: launcherResult,
      },
      null,
      2
    )
  );
} catch (err) {
  console.error("Install failed:", err.message);
  try {
    rmSync(`${BINARY_PATH}.${process.pid}.tmp`, { force: true });
  } catch {}
  process.exit(1);
}
