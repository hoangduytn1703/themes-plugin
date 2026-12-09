#!/usr/bin/env node
/**
 * Reversible launcher patcher for Antigravity Desktop (App Menu, ~/Desktop, Autostart, CLI).
 * Injects: --remote-debugging-port=9229 --remote-debugging-address=127.0.0.1
 *
 * Usage:
 *   node scripts/launcher.mjs patch
 *   node scripts/launcher.mjs restore
 *   node scripts/launcher.mjs status
 */

import { execFileSync } from "node:child_process";
import {
  chmodSync,
  existsSync,
  mkdirSync,
  readdirSync,
  readFileSync,
  rmSync,
  statSync,
  writeFileSync,
} from "node:fs";
import { homedir } from "node:os";
import { dirname, join } from "node:path";

const CDP_PORT = Number(process.env.ANTIGRAVITY_CDP_PORT || 9229);
const CDP_ADDR = process.env.ANTIGRAVITY_CDP_ADDRESS || "127.0.0.1";
const CDP_FLAGS = [
  `--remote-debugging-port=${CDP_PORT}`,
  `--remote-debugging-address=${CDP_ADDR}`,
];
const MARKER = "managed-by: antigravity-themes-plugin";

const HOME = homedir();
const BACKUP_DIR = join(HOME, ".local", "share", "antigravity-themes-plugin");
const BACKUP_FILE = join(BACKUP_DIR, "launcher-backup.json");

const DESKTOP_CANDIDATES = [
  {
    source: "/var/lib/snapd/desktop/applications/antigravity_antigravity.desktop",
    target: join(HOME, ".local", "share", "applications", "antigravity_antigravity.desktop"),
    binary: "/snap/bin/antigravity",
  },
  {
    source: "/usr/share/applications/antigravity.desktop",
    target: join(HOME, ".local", "share", "applications", "antigravity.desktop"),
    binary: "/usr/bin/antigravity",
  },
];

const CLI_WRAPPER_PATH = join(HOME, ".local", "bin", "antigravity");

function loadBackup() {
  if (!existsSync(BACKUP_FILE)) return null;
  return JSON.parse(readFileSync(BACKUP_FILE, "utf8"));
}

function saveBackup(data) {
  mkdirSync(BACKUP_DIR, { recursive: true });
  writeFileSync(BACKUP_FILE, JSON.stringify(data, null, 2) + "\n", "utf8");
}

function recordEntry(manifest, filePath) {
  if (manifest.entries.some((e) => e.path === filePath)) return;
  if (existsSync(filePath)) {
    const st = statSync(filePath);
    manifest.entries.push({
      path: filePath,
      existed: true,
      mode: st.mode & 0o777,
      content: readFileSync(filePath, "utf8"),
    });
  } else {
    manifest.entries.push({
      path: filePath,
      existed: false,
    });
  }
}

function isAntigravityDesktopShortcut(content) {
  // Match Antigravity Desktop (Electron) only — never Antigravity IDE or agy CLI.
  const execLine = content
    .split(/\r?\n/)
    .find((l) => l.startsWith("Exec="));
  if (!execLine) return false;
  if (/antigravity-ide|\/agy\b/i.test(execLine)) return false;
  return /\/snap\/bin\/antigravity(\s|$)|\/opt\/antigravity\/antigravity(\s|$)|\/usr\/bin\/antigravity(\s|$)|Applications\/Antigravity\/antigravity(\s|$)/i.test(
    execLine
  );
}

function patchExecLine(line) {
  if (!line.startsWith("Exec=")) return line;
  let value = line.slice("Exec=".length).trim();
  value = value
    .replace(/\s*--remote-debugging-port=\S+/g, "")
    .replace(/\s*--remote-debugging-address=\S+/g, "")
    .replace(/\s+/g, " ")
    .trim();

  const fieldCodeMatch = value.match(/(\s+%[uUfF])+$/);
  const fieldCodes = fieldCodeMatch ? fieldCodeMatch[0] : "";
  const baseCmd = fieldCodes ? value.slice(0, -fieldCodes.length).trim() : value;

  return `Exec=${baseCmd} ${CDP_FLAGS.join(" ")}${fieldCodes}`;
}

function patchDesktopContent(raw) {
  // Keep [Desktop Entry] strictly on line 1 for desktop-file-validate & GNOME DING compatibility.
  const lines = raw.split(/\r?\n/).filter((l) => !l.includes(MARKER));
  const out = lines.map((line) => (line.startsWith("Exec=") ? patchExecLine(line) : line));
  while (out.length > 0 && out[out.length - 1] === "") out.pop();
  out.push(`# ${MARKER}`);
  return out.join("\n") + "\n";
}

function buildCliWrapper(targetBinary) {
  return `#!/usr/bin/env sh
# ${MARKER}
HAS_PORT=0
for arg in "$@"; do
  case "$arg" in
    --remote-debugging-port=*|--remote-debugging-port)
      HAS_PORT=1
      break
      ;;
  esac
done

if [ "$HAS_PORT" -eq 1 ]; then
  exec "${targetBinary}" "$@"
else
  exec "${targetBinary}" ${CDP_FLAGS.join(" ")} "$@"
fi
`;
}

function markDesktopTrusted(filePath) {
  try {
    execFileSync("gio", ["set", filePath, "metadata::trusted", "true"], { stdio: "ignore" });
  } catch {
    // Non-fatal on non-GNOME desktops.
  }
}

function refreshDesktopDatabase() {
  const appsDir = join(HOME, ".local", "share", "applications");
  try {
    execFileSync("update-desktop-database", [appsDir], { stdio: "ignore" });
  } catch {}
}

function detectInstall() {
  for (const candidate of DESKTOP_CANDIDATES) {
    if (existsSync(candidate.source) || existsSync(candidate.binary)) {
      return candidate;
    }
  }
  return null;
}

function findUserDesktopShortcuts() {
  const dirs = [
    join(HOME, "Desktop"),
    join(HOME, ".config", "autostart"),
    join(HOME, ".local", "share", "applications"),
  ];
  const found = [];
  for (const dir of dirs) {
    if (!existsSync(dir)) continue;
    for (const name of readdirSync(dir)) {
      if (!name.endsWith(".desktop")) continue;
      const full = join(dir, name);
      try {
        const text = readFileSync(full, "utf8");
        if (isAntigravityDesktopShortcut(text)) {
          found.push(full);
        }
      } catch {}
    }
  }
  return found;
}

export function patchLauncher() {
  const detected = detectInstall();
  if (!detected) {
    throw new Error(
      "Could not locate Antigravity Desktop launcher (.desktop or binary)."
    );
  }

  const manifest = loadBackup() || {
    version: 2,
    patchedAt: new Date().toISOString(),
    cdpPort: CDP_PORT,
    cdpAddress: CDP_ADDR,
    entries: [],
  };

  // 1. User-level App Menu override (~/.local/share/applications/antigravity_antigravity.desktop)
  if (existsSync(detected.source)) {
    recordEntry(manifest, detected.target);
    const prevEntry = manifest.entries.find((e) => e.path === detected.target);
    const sourceText = prevEntry?.existed ? prevEntry.content : readFileSync(detected.source, "utf8");
    mkdirSync(dirname(detected.target), { recursive: true });
    writeFileSync(detected.target, patchDesktopContent(sourceText), "utf8");
    chmodSync(detected.target, 0o644);
  }

  // 2. Patch ALL existing ~/Desktop, ~/.config/autostart, and ~/.local/share/applications shortcuts
  for (const shortcutPath of findUserDesktopShortcuts()) {
    if (shortcutPath === detected.target) continue;
    recordEntry(manifest, shortcutPath);
    const prevEntry = manifest.entries.find((e) => e.path === shortcutPath);
    const baseText = prevEntry?.existed ? prevEntry.content : readFileSync(shortcutPath, "utf8");
    const mode = prevEntry?.mode || (statSync(shortcutPath).mode & 0o777);
    writeFileSync(shortcutPath, patchDesktopContent(baseText), "utf8");
    chmodSync(shortcutPath, mode);
    if (shortcutPath.startsWith(join(HOME, "Desktop"))) {
      markDesktopTrusted(shortcutPath);
    }
  }

  // 3. CLI wrapper (~/.local/bin/antigravity)
  if (existsSync(detected.binary)) {
    recordEntry(manifest, CLI_WRAPPER_PATH);
    mkdirSync(dirname(CLI_WRAPPER_PATH), { recursive: true });
    writeFileSync(CLI_WRAPPER_PATH, buildCliWrapper(detected.binary), "utf8");
    chmodSync(CLI_WRAPPER_PATH, 0o755);
  }

  manifest.version = 2;
  manifest.patchedAt = new Date().toISOString();
  manifest.cdpPort = CDP_PORT;
  manifest.cdpAddress = CDP_ADDR;
  saveBackup(manifest);
  refreshDesktopDatabase();

  return {
    patched: true,
    backupFile: BACKUP_FILE,
    files: manifest.entries.map((e) => e.path),
    flags: CDP_FLAGS,
  };
}

export function restoreLauncher() {
  const manifest = loadBackup();
  if (!manifest) {
    return { restored: false, message: "No launcher backup found; nothing to restore." };
  }

  const restoredFiles = [];
  for (const entry of manifest.entries) {
    if (entry.existed) {
      mkdirSync(dirname(entry.path), { recursive: true });
      writeFileSync(entry.path, entry.content, "utf8");
      if (typeof entry.mode === "number") {
        chmodSync(entry.path, entry.mode);
      }
      if (entry.path.startsWith(join(HOME, "Desktop"))) {
        markDesktopTrusted(entry.path);
      }
      restoredFiles.push({ path: entry.path, action: "restored" });
    } else if (existsSync(entry.path)) {
      rmSync(entry.path, { force: true });
      restoredFiles.push({ path: entry.path, action: "removed" });
    }
  }

  rmSync(BACKUP_FILE, { force: true });
  try {
    rmSync(BACKUP_DIR, { recursive: true, force: true });
  } catch {}
  refreshDesktopDatabase();

  return { restored: true, files: restoredFiles };
}

export function getStatus() {
  const detected = detectInstall();
  const manifest = loadBackup();
  const files = (manifest?.entries || []).map((e) => {
    const exists = existsSync(e.path);
    const hasMarker = exists ? readFileSync(e.path, "utf8").includes(MARKER) : false;
    return { path: e.path, exists, managed: hasMarker, originallyExisted: e.existed };
  });
  return {
    detected,
    patched: Boolean(manifest),
    backupFile: existsSync(BACKUP_FILE) ? BACKUP_FILE : null,
    cdpEndpoint: `http://${manifest?.cdpAddress || CDP_ADDR}:${manifest?.cdpPort || CDP_PORT}`,
    files,
  };
}

const isMain = import.meta.url === `file://${process.argv[1]}`;
if (isMain) {
  const cmd = process.argv[2] || "status";
  try {
    if (cmd === "patch") console.log(JSON.stringify(patchLauncher(), null, 2));
    else if (cmd === "restore") console.log(JSON.stringify(restoreLauncher(), null, 2));
    else if (cmd === "status") console.log(JSON.stringify(getStatus(), null, 2));
    else {
      console.error(`Unknown command: ${cmd}. Use patch | restore | status`);
      process.exit(1);
    }
  } catch (err) {
    console.error(`Error: ${err.message}`);
    process.exit(1);
  }
}
