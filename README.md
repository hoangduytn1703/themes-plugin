# Antigravity Theme Studio (`themes-plugin`)

A **zero-dependency Go** Antigravity plugin (`~12 MB` sidecar + `~6 MB` MCP App) for live, GPU-accelerated UI theming of **Antigravity Desktop** — complete with native sidebar **Plugins → Theme Studio** integration.

## Features

- **Zero-Dependency Go Architecture**: Single statically linked Go binary (`CGO_ENABLED=0`, stdlib only) powering both the background CDP daemon and the stdio MCP App server (`--mcp`).
- **Native Sidebar Entry (`Plugins → Theme Studio`)**: Opens full-page or in the auxiliary side pane via `com.google.antigravity/ui` (`global` + `aux_pane` entrypoints), plus an optional quick-toggle pill inside Antigravity.
- **GPU-Composited Border Animations**: `Xoay 360°` (Spin), `Tia sáng chạy vòng` (Comet), `Sóng màu ngang` (Wave), `Nhịp thở` (Pulse), and static modes for the selected sidebar conversation, chat composer, and `+ New Conversation` button.
- **Favorite Conversations & Anti-Mistype Guard (`Yêu thích ★`)**:
  - One-click star toggle (`☆/★`) directly on every sidebar conversation (persisted by `data-cascade-id`).
  - Per-conversation custom color, short tag (`PROD`, `MAIN`, `DEV`…), and icon.
  - Automatic composer border + pill badge, main frame highlight, and top titlebar badge when inside a favorited conversation so you never send a message to the wrong chat.
- **Custom Icons, Club Crests & Chat Composer Ridge**:
  - Upload any PNG/SVG/JPG/WebP logo (stored offline as data URI) for the sidebar top-left logo, active row crest, chat canvas watermark/wallpaper, or composer top ridge.
  - Per-icon animations on the composer ridge: `Tĩnh`, `Nhún`, `Nhún chậm`, `Lơ lửng`, `Xoay tròn`, `Đi trái ↔ phải` (`patrol`), and `Lăn trái ↔ phải` (`roll`).
  - Customizable ridge base line (`Tuyết sáng`, `Cầu vồng`, `Màu đội bóng`, `Laser Neon`, `Thảm cỏ sân bóng`, custom color, height, wave/pulse animation).
- **Turn Navigator Dots & Titlebar Styling**: Customize shape (`dot`, `dash`, `square`, `diamond`, `pill-v`), size, neon glow, rainbow, hover-only visibility for turn dots, and pill/gradient/underline styles for titlebar breadcrumbs.
- **10 Lightweight Particle Effects (15fps max / 0% CPU CSS stars)**, **Typography & Layout** (font family, font size, conversation max width, sidebar density, message bubble & code block styles), **Focus Zen sidebar auto-dim**, **Titlebar clock**, and **1-click Ultra-Lite Mode**.
- **Reversible Launcher Patcher**: Patches Desktop shortcuts (`~/Desktop/*.desktop`), App Menu (`~/.local/share/applications/`), Autostart, and CLI wrapper (`~/.local/bin/antigravity`) with `--remote-debugging-port=9229 --remote-debugging-address=127.0.0.1` — with full backup and clean restore.

## Install

Requirements: Go `1.22+` (for building from source) and Node.js `18+` (for install/uninstall scripts).

```bash
node scripts/install.mjs
```

Quit and reopen Antigravity Desktop once so CDP port `9229` is active.

## Uninstall (Clean Restore)

```bash
node scripts/uninstall.mjs
```

Pass `--purge-data` to also delete saved custom themes, favorites, and uploaded icons.
