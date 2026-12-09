#!/usr/bin/env node
/**
 * Clean uninstaller for Antigravity Theme Studio Plugin.
 * 1. Strips live injected DOM/CSS from any running Antigravity window via CDP 9229
 * 2. Removes ~/.gemini/config/plugins/themes-plugin
 * 3. Restores Antigravity Desktop launcher cleanly from backup
 *
 * Usage:
 *   node scripts/uninstall.mjs [--purge-data]
 */

import { execFileSync } from "node:child_process";
import { existsSync, lstatSync, rmSync } from "node:fs";
import { homedir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

import { restoreLauncher } from "./launcher.mjs";

const __dirname = dirname(fileURLToPath(import.meta.url));
const REPO_ROOT = resolve(__dirname, "..");
const PLUGIN_NAME = "themes-plugin";
const PLUGIN_INSTALL_DIR = join(homedir(), ".gemini", "config", "plugins", PLUGIN_NAME);
const DATA_DIR = join(homedir(), ".local", "share", "antigravity-themes-plugin");
const purgeData = process.argv.includes("--purge-data");

let liveCleanup = { skipped: true };
try {
  const binPath = existsSync(join(PLUGIN_INSTALL_DIR, "sidecars", "theme-daemon", "theme-daemon"))
    ? join(PLUGIN_INSTALL_DIR, "sidecars", "theme-daemon", "theme-daemon")
    : join(REPO_ROOT, "sidecars", "theme-daemon", "theme-daemon");
  if (existsSync(binPath)) {
    const out = execFileSync(binPath, ["--cleanup-once"], {
      encoding: "utf8",
      timeout: 5000,
    });
    liveCleanup = JSON.parse(out.trim());
  }
} catch (err) {
  liveCleanup = { skipped: true, reason: err.message };
}

let removedPlugin = false;
try {
  lstatSync(PLUGIN_INSTALL_DIR);
  rmSync(PLUGIN_INSTALL_DIR, { recursive: true, force: true });
  removedPlugin = true;
} catch {}

const launcherResult = restoreLauncher();

let purgedData = false;
if (purgeData && existsSync(DATA_DIR)) {
  rmSync(DATA_DIR, { recursive: true, force: true });
  purgedData = true;
}

console.log(
  JSON.stringify(
    {
      uninstalled: true,
      liveCleanup,
      removedPlugin,
      pluginPath: PLUGIN_INSTALL_DIR,
      launcher: launcherResult,
      purgedData,
    },
    null,
    2
  )
);
