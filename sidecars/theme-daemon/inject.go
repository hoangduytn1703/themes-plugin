package main

import (
	"encoding/json"
	"fmt"
)

func BuildBootstrapScript(presets []Preset) string {
	type slimPreset struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Badge string `json:"badge"`
	}
	slim := make([]slimPreset, len(presets))
	for i, p := range presets {
		slim[i] = slimPreset{ID: p.ID, Name: p.Name, Badge: p.Badge}
	}
	presetJSON, _ := json.Marshal(slim)

	return fmt.Sprintf(`(() => {
  if (window.__AGY_THEMES_PLUGIN__?.version === "2.7.2") return "ok";
  if (window.__AGY_THEMES_PLUGIN__?.cleanup) {
    try { window.__AGY_THEMES_PLUGIN__.cleanup(); } catch {}
  }

  const STYLE_ID = "agy-themes-plugin-style";
  const RIDGE_ID = "agy-tp-composer-ridge";
  const PARTICLES_ID = "agy-tp-particles-canvas";
  const FAB_ID = "agy-tp-fab";
  const POPOVER_ID = "agy-tp-popover";
  const PRESET_LIST = %s;

  const origBodyDark = document.body?.classList?.contains("dark") || false;
  const origBodyThemeLight = document.body?.classList?.contains("theme-light") || false;
  const origBodyThemeDark = document.body?.classList?.contains("theme-dark") || false;

  let currentPayload = null;
  let popoverOpen = false;
  let particleTimer = null;
  let clockTimer = null;
  let observer = null;
  let debounceTimer = null;
  let lastReportedConvSig = "";

  function sendToDaemon(action, data = {}) {
    if (typeof window.__agyThemesBridge === "function") {
      try { window.__agyThemesBridge(JSON.stringify({ action, data })); } catch {}
    }
  }

  function ensureStyleTag(cssText) {
    let styleEl = document.getElementById(STYLE_ID);
    if (!styleEl) {
      styleEl = document.createElement("style");
      styleEl.id = STYLE_ID;
      (document.head || document.documentElement).appendChild(styleEl);
    }
    if (styleEl.textContent !== cssText) styleEl.textContent = cssText;
  }

  function syncRootAttributes(state) {
    const html = document.documentElement;
    const body = document.body;
    if (!html || !body) return;
    if (state?.enabled) {
      if (html.getAttribute("data-agy-custom-theme") !== "on") html.setAttribute("data-agy-custom-theme", "on");
      const mode = state.mode || "dark";
      if (html.getAttribute("data-agy-custom-mode") !== mode) html.setAttribute("data-agy-custom-mode", mode);
      if (mode === "dark") {
        if (!body.classList.contains("dark")) body.classList.add("dark", "theme-dark");
        body.classList.remove("theme-light");
      } else {
        body.classList.remove("dark", "theme-dark");
        if (!body.classList.contains("theme-light")) body.classList.add("theme-light");
      }
    } else {
      html.removeAttribute("data-agy-custom-theme");
      html.removeAttribute("data-agy-custom-mode");
      body.classList.toggle("dark", origBodyDark);
      body.classList.toggle("theme-dark", origBodyThemeDark);
      body.classList.toggle("theme-light", origBodyThemeLight);
    }
  }

  // GPU-composited border ring for BOTH active sidebar row AND chat composer (0ms main-thread paint!)
  function syncRingOn(el, want) {
    if (!el) return;
    const existing = el.querySelector(":scope > .agy-tp-ring-clip");
    if (!want) {
      existing?.remove();
      return;
    }
    if (!existing) {
      const clip = document.createElement("span");
      clip.className = "agy-tp-ring-clip";
      clip.innerHTML = '<span class="agy-tp-ring-spin"></span>';
      el.appendChild(clip);
    }
  }

  function needsRingDom(style, anim, state) {
    if (!state?.enabled || state.effects?.liteMode || !state.borders?.animateBorders) return false;
    if (!style || style === "none") return false;
    return anim === "spin" || anim === "comet" || anim === "wave";
  }

  function syncActiveRowRing(state) {
    const activeRow = document.querySelector('.agy-sidebar-row[data-selected="true"]');
    const composer = document.getElementById("antigravity.agentSidePanelInputBox") || document.querySelector(".surface-composer");
    const wantRow = needsRingDom(state?.borders?.activeRowStyle, state?.borders?.activeRowAnim || "spin", state);
    const wantComp = needsRingDom(state?.borders?.composerStyle, state?.borders?.composerAnim || "static", state);

    document.querySelectorAll(".agy-tp-ring-clip").forEach((el) => {
      const p = el.parentElement;
      if (p === activeRow && wantRow) return;
      if (p === composer && wantComp) return;
      el.remove();
    });

    syncRingOn(activeRow, wantRow);
    syncRingOn(composer, wantComp);
  }

  function stopParticles() {
    if (particleTimer) {
      clearInterval(particleTimer);
      particleTimer = null;
    }
    document.getElementById(PARTICLES_ID)?.remove();
  }

  // Lightweight canvas particles strictly capped at 15 FPS and paused when hidden!
  const CANVAS_MODES = new Set(["snow", "fireflies", "sakura", "confetti", "matrix", "bubbles", "embers", "shooting-stars"]);
  function syncParticles(composer, state) {
    const kind = state?.enabled && !state.effects?.liteMode ? (state.effects?.ambientParticles || "none") : "none";
    if (!composer || !CANVAS_MODES.has(kind)) {
      stopParticles();
      return;
    }
    let canvas = document.getElementById(PARTICLES_ID);
    if (!canvas || canvas.parentElement !== composer || canvas.dataset.kind !== kind) {
      stopParticles();
      canvas = document.createElement("canvas");
      canvas.id = PARTICLES_ID;
      canvas.dataset.kind = kind;
      composer.appendChild(canvas);
    }
    if (particleTimer) return;

    const ctx = canvas.getContext("2d");
    const count = kind === "matrix" ? 26 : kind === "shooting-stars" ? 16 : 22;
    const glyphs = "01<>/{}[]*+";
    const particles = Array.from({ length: count }, (_, i) => ({
      x: Math.random(),
      y: Math.random(),
      r: 1.2 + Math.random() * 2.2,
      vx: (Math.random() - 0.5) * 0.003,
      vy: 0.004 + Math.random() * 0.008,
      phase: Math.random() * Math.PI * 2,
      rot: Math.random() * Math.PI * 2,
      vrot: (Math.random() - 0.5) * 0.16,
      ch: glyphs[i %% glyphs.length],
      ci: i %% 4,
    }));

    let meteor = { active: false, x: 0, y: 0, vx: 0, vy: 0, life: 0 };
    let tick = 0;

    particleTimer = setInterval(() => {
      if (document.hidden) return;
      if (!canvas.isConnected) { stopParticles(); return; }
      const rect = canvas.getBoundingClientRect();
      const w = Math.max(1, Math.round(rect.width));
      const h = Math.max(1, Math.round(rect.height));
      if (canvas.width !== w || canvas.height !== h) {
        canvas.width = w;
        canvas.height = h;
      }
      ctx.clearRect(0, 0, w, h);
      tick += 0.14;
      const mode = canvas.dataset.kind;
      const c = currentPayload?.state?.colors || {};
      const pal = [c.beamColorA || "#ff5e7e", c.beamColorB || "#fde047", c.beamColorC || "#2ee59d", c.primary || "#38bdf8"];

      if (mode === "snow") {
        ctx.fillStyle = "#e0f2fe";
        for (const p of particles) {
          p.x = (p.x + Math.sin(tick * 0.6 + p.phase) * 0.0012 + 1) %% 1;
          p.y = (p.y + p.vy * 0.8 + 1) %% 1;
          ctx.globalAlpha = 0.62;
          ctx.beginPath();
          ctx.arc(p.x * w, p.y * h, p.r * 0.85, 0, Math.PI * 2);
          ctx.fill();
        }
      } else if (mode === "fireflies") {
        ctx.fillStyle = c.beamColorB || "#fde047";
        for (const p of particles) {
          p.x = (p.x + Math.sin(tick * 0.4 + p.phase) * 0.002 + 1) %% 1;
          p.y = (p.y - p.vy * 0.45 + 1) %% 1;
          ctx.globalAlpha = 0.25 + 0.65 * Math.abs(Math.sin(tick + p.phase));
          ctx.beginPath();
          ctx.arc(p.x * w, p.y * h, p.r, 0, Math.PI * 2);
          ctx.fill();
        }
      } else if (mode === "sakura") {
        for (const p of particles) {
          p.x = (p.x + 0.0025 + Math.sin(tick + p.phase) * 0.0015 + 1) %% 1;
          p.y = (p.y + p.vy * 0.75 + 1) %% 1;
          p.rot += p.vrot;
          ctx.save();
          ctx.translate(p.x * w, p.y * h);
          ctx.rotate(p.rot);
          ctx.globalAlpha = 0.78;
          ctx.fillStyle = p.ci %% 2 === 0 ? "#f9a8d4" : "#fbcfe8";
          ctx.beginPath();
          ctx.ellipse(0, 0, p.r * 1.4, p.r * 0.75, 0, 0, Math.PI * 2);
          ctx.fill();
          ctx.restore();
        }
      } else if (mode === "confetti") {
        for (const p of particles) {
          p.x = (p.x + Math.sin(tick * 0.9 + p.phase) * 0.002 + 1) %% 1;
          p.y = (p.y + p.vy * 0.85 + 1) %% 1;
          p.rot += p.vrot * 1.4;
          ctx.save();
          ctx.translate(p.x * w, p.y * h);
          ctx.rotate(p.rot);
          ctx.globalAlpha = 0.85;
          ctx.fillStyle = pal[p.ci];
          ctx.fillRect(-p.r, -p.r * 0.5, p.r * 2, p.r);
          ctx.restore();
        }
      } else if (mode === "matrix") {
        ctx.font = "10px ui-monospace, monospace";
        ctx.fillStyle = "#22c55e";
        for (const p of particles) {
          p.y = (p.y + p.vy * 1.15 + 1) %% 1;
          if (Math.random() < 0.08) p.ch = glyphs[Math.floor(Math.random() * glyphs.length)];
          ctx.globalAlpha = 0.25 + 0.65 * (1 - p.y * 0.4);
          ctx.fillText(p.ch, p.x * w, p.y * h);
        }
      } else if (mode === "bubbles") {
        ctx.strokeStyle = c.primary || "#38bdf8";
        ctx.lineWidth = 1;
        for (const p of particles) {
          p.x = (p.x + Math.sin(tick * 0.7 + p.phase) * 0.0014 + 1) %% 1;
          p.y = (p.y - p.vy * 0.6 + 1) %% 1;
          ctx.globalAlpha = 0.55;
          ctx.beginPath();
          ctx.arc(p.x * w, p.y * h, p.r * 1.5, 0, Math.PI * 2);
          ctx.stroke();
        }
      } else if (mode === "embers") {
        for (const p of particles) {
          p.x = (p.x + Math.sin(tick * 1.1 + p.phase) * 0.0022 + 1) %% 1;
          p.y = (p.y - p.vy * 1.1 + 1) %% 1;
          ctx.globalAlpha = Math.max(0.1, p.y * 0.9);
          ctx.fillStyle = p.ci %% 2 === 0 ? "#fb923c" : "#facc15";
          ctx.beginPath();
          ctx.arc(p.x * w, p.y * h, p.r * 0.8, 0, Math.PI * 2);
          ctx.fill();
        }
      } else if (mode === "shooting-stars") {
        ctx.fillStyle = "#ffffff";
        for (const p of particles) {
          ctx.globalAlpha = 0.25 + 0.65 * Math.abs(Math.sin(tick * 0.8 + p.phase));
          ctx.beginPath();
          ctx.arc(p.x * w, p.y * h, p.r * 0.65, 0, Math.PI * 2);
          ctx.fill();
        }
        if (!meteor.active && Math.random() < 0.05) {
          meteor = { active: true, x: Math.random() * w * 0.75 + w * 0.1, y: 4, vx: 9 + Math.random() * 6, vy: 3.5 + Math.random() * 2, life: 14 };
        }
        if (meteor.active) {
          const grad = ctx.createLinearGradient(meteor.x, meteor.y, meteor.x - meteor.vx * 3.5, meteor.y - meteor.vy * 3.5);
          grad.addColorStop(0, "#ffffff");
          grad.addColorStop(0.4, c.primary || "#38bdf8");
          grad.addColorStop(1, "transparent");
          ctx.globalAlpha = Math.min(1, meteor.life / 8);
          ctx.strokeStyle = grad;
          ctx.lineWidth = 1.8;
          ctx.beginPath();
          ctx.moveTo(meteor.x, meteor.y);
          ctx.lineTo(meteor.x - meteor.vx * 3.5, meteor.y - meteor.vy * 3.5);
          ctx.stroke();
          meteor.x += meteor.vx;
          meteor.y += meteor.vy;
          meteor.life--;
          if (meteor.life <= 0 || meteor.x > w + 40 || meteor.y > h + 20) meteor.active = false;
        }
      }
      ctx.globalAlpha = 1;
    }, 66);
  }

  function renderRidgeItem(item, delayIdx = 0) {
    const map = { bob: " agy-tp-bob", "bob-slow": " agy-tp-bob-slow", float: " agy-tp-float", spin: " agy-tp-spin", patrol: " agy-tp-patrol", roll: " agy-tp-roll" };
    const animCls = map[item.anim] || "";
    const sz = Math.min(48, Math.max(14, Number(item.size) || 24));
    const delayStyle = (item.anim === "patrol" || item.anim === "roll") && delayIdx > 0 ? ";animation-delay:-" + (delayIdx * 2.4).toFixed(1) + "s" : "";
    return '<img class="agy-tp-item-img' + animCls + '" src="' + item.dataUrl + '" alt="" style="width:' + sz + 'px;height:' + sz + 'px' + delayStyle + '"/>';
  }

  function syncComposerRidge(state, resolved) {
    const composer = document.getElementById("antigravity.agentSidePanelInputBox") || document.querySelector(".surface-composer");
    if (!composer || !state?.enabled) {
      document.getElementById(RIDGE_ID)?.remove();
      stopParticles();
      return;
    }
    syncParticles(composer, state);

    const ridgeMode = state.effects?.composerRidge || "custom";
    const snowBank = state.effects?.ridgeSnowBank !== false;
    const items = ridgeMode === "none" ? [] : (Array.isArray(resolved?.ridgeItems) ? resolved.ridgeItems : []);
    const wantStars = state.effects?.ambientParticles === "css-stars" && !state.effects?.liteMode;

    if (ridgeMode === "none" && !wantStars) {
      document.getElementById(RIDGE_ID)?.remove();
      return;
    }
    if (ridgeMode === "minimal-snow" && !snowBank && !wantStars) {
      document.getElementById(RIDGE_ID)?.remove();
      return;
    }

    let ridge = document.getElementById(RIDGE_ID);
    if (!ridge || ridge.parentElement !== composer) {
      ridge?.remove();
      ridge = document.createElement("div");
      ridge.id = RIDGE_ID;
      composer.appendChild(ridge);
    }

    const sig = ridgeMode + "|" + snowBank + "|" + items.map((x) => x.id + ":" + x.side + ":" + x.size + ":" + x.anim + ":" + x.dataUrl.length).join(",");
    if (ridge.dataset.sig === sig) return;
    ridge.dataset.sig = sig;

    let html = "";
    if (ridgeMode !== "none" && (snowBank || ridgeMode === "minimal-snow")) {
      html += '<div class="agy-tp-snow-bank"></div>';
    }
    if (ridgeMode !== "minimal-snow" && items.length > 0) {
      const walkers = items.filter((i) => i.anim === "patrol" || i.anim === "roll");
      const stationary = items.filter((i) => i.anim !== "patrol" && i.anim !== "roll");
      const left = stationary.filter((i) => i.side === "left" || !i.side);
      const center = stationary.filter((i) => i.side === "center");
      const right = stationary.filter((i) => i.side === "right");
      html += '<div class="agy-tp-scene-group">' + left.map((it) => renderRidgeItem(it, 0)).join("") + '</div>';
      if (center.length > 0) {
        html += '<div class="agy-tp-scene-group">' + center.map((it) => renderRidgeItem(it, 0)).join("") + '</div>';
      }
      html += '<div class="agy-tp-scene-group">' + right.map((it) => renderRidgeItem(it, 0)).join("") + '</div>';
      if (walkers.length > 0) {
        html += walkers.map((it, idx) => renderRidgeItem(it, idx)).join("");
      }
    }
    ridge.innerHTML = html;
  }

  function syncBrandIcon(state, resolved) {
    const trigger = document.querySelector('[data-testid="app-logo-menu-trigger"]');
    if (!trigger) return;
    const existingImg = trigger.querySelector(".agy-tp-brand-img, .agy-tp-brand-badge");
    const origSvg = trigger.querySelector("svg");
    const brandUrl = state?.enabled ? (resolved?.brandUrl || "") : "";
    const mode = state?.icons?.brandMode || "badge";

    if (!brandUrl || mode === "default") {
      existingImg?.remove();
      if (origSvg && origSvg.dataset.agyTpHidden === "1") {
        origSvg.style.display = "";
        delete origSvg.dataset.agyTpHidden;
      }
      return;
    }
    if (mode === "replace" && origSvg) {
      if (origSvg.style.display !== "none") {
        origSvg.style.display = "none";
        origSvg.dataset.agyTpHidden = "1";
      }
    } else if (origSvg && origSvg.dataset.agyTpHidden === "1") {
      origSvg.style.display = "";
      delete origSvg.dataset.agyTpHidden;
    }
    const cls = mode === "replace" ? "agy-tp-brand-img" : "agy-tp-brand-badge";
    if (existingImg && existingImg.src === brandUrl && existingImg.className === cls) return;
    existingImg?.remove();
    const img = document.createElement("img");
    img.src = brandUrl;
    img.alt = "";
    img.className = cls;
    if (origSvg && mode === "replace") origSvg.insertAdjacentElement("beforebegin", img);
    else trigger.insertAdjacentElement("afterbegin", img);
  }

  function syncActiveRowIcon(state, resolved) {
    const activeRow = document.querySelector('.agy-sidebar-row[data-selected="true"]');
    const want = Boolean(state?.enabled && state.icons?.activeRowIcon && resolved?.brandUrl && activeRow);
    document.querySelectorAll(".agy-tp-row-crest").forEach((el) => {
      if (!want || el.closest(".agy-sidebar-row") !== activeRow) el.remove();
    });
    if (!want) return;
    const link = activeRow.querySelector("a") || activeRow;
    let img = link.querySelector(".agy-tp-row-crest");
    if (!img) {
      img = document.createElement("img");
      img.className = "agy-tp-row-crest";
      img.alt = "";
      link.prepend(img);
    }
    if (img.src !== resolved.brandUrl) img.src = resolved.brandUrl;
  }

  // Popover renders ONLY when toggled or explicitly updated — NEVER from MutationObserver!
  function renderPopover() {
    let pop = document.getElementById(POPOVER_ID);
    if (!popoverOpen || !currentPayload) {
      pop?.remove();
      return;
    }
    const st = currentPayload.state;
    const studioUrl = currentPayload.studioUrl || "";
    if (!pop) {
      pop = document.createElement("div");
      pop.id = POPOVER_ID;
      document.body.appendChild(pop);
    }
    pop.innerHTML =
      '<h4><span>Giao diện nhanh</span><button id="agy-tp-close" class="agy-tp-btn" style="padding:2px 7px">✕</button></h4>' +
      '<div class="agy-tp-grid">' +
      PRESET_LIST.map((p) =>
        '<button class="agy-tp-btn ' + (st.presetId === p.id ? "active" : "") + '" data-preset="' + p.id + '">' +
        '<div>' + p.name + '</div><div style="opacity:.65;font-size:10px">' + p.badge + '</div></button>'
      ).join("") +
      '</div>' +
      '<div class="agy-tp-row"><label>Chế độ siêu nhẹ (0%% GPU)</label><input id="agy-tp-lite" type="checkbox"' + (st.effects?.liteMode ? " checked" : "") + '/></div>' +
      '<div class="agy-tp-row"><label>Viền mục đang chọn</label>' +
      '<select id="agy-tp-row-border">' +
        [['rainbow','Cầu vồng'],['team-beam','Màu đội bóng'],['neon','Phát sáng Neon'],['solid','Viền trơn'],['none','Tắt']].map(([v,l]) => '<option value="' + v + '"' + (st.borders?.activeRowStyle === v ? " selected" : "") + '>' + l + '</option>').join("") +
      '</select></div>' +
      '<div class="agy-tp-row"><label>Hiệu ứng viền</label>' +
      '<select id="agy-tp-row-anim">' +
        [['spin','Xoay 360°'],['comet','Tia sáng chạy vòng'],['wave','Sóng màu ngang'],['pulse','Nhịp thở'],['static','Đứng yên']].map(([v,l]) => '<option value="' + v + '"' + ((st.borders?.activeRowAnim || 'spin') === v ? " selected" : "") + '>' + l + '</option>').join("") +
      '</select></div>' +
      '<div class="agy-tp-row"><label>Mép trên thanh chat</label>' +
      '<select id="agy-tp-ridge">' +
        [['custom','Icon tùy chỉnh'],['minimal-snow','Chỉ viền sáng'],['none','Ẩn']].map(([v,l]) => '<option value="' + v + '"' + (st.effects?.composerRidge === v ? " selected" : "") + '>' + l + '</option>').join("") +
      '</select></div>' +
      '<div class="agy-tp-footer">' +
        '<button id="agy-tp-reset" class="agy-tp-btn" style="flex:1;text-align:center">Mặc định gốc</button>' +
        (studioUrl ? '<button id="agy-tp-open-full" class="agy-tp-btn active" style="flex:1.4;text-align:center">Mở bảng đầy đủ ↗</button>' : '') +
      '</div>';

    pop.querySelector("#agy-tp-close")?.addEventListener("click", () => { popoverOpen = false; renderPopover(); });
    pop.querySelectorAll("[data-preset]").forEach((btn) => {
      btn.addEventListener("click", () => sendToDaemon("selectPreset", { presetId: btn.dataset.preset }));
    });
    pop.querySelector("#agy-tp-lite")?.addEventListener("change", (ev) => {
      sendToDaemon("patchState", { enabled: true, effects: { liteMode: ev.target.checked } });
    });
    pop.querySelector("#agy-tp-row-border")?.addEventListener("change", (ev) => {
      sendToDaemon("patchState", { enabled: true, borders: { activeRowStyle: ev.target.value } });
    });
    pop.querySelector("#agy-tp-row-anim")?.addEventListener("change", (ev) => {
      const anim = ev.target.value;
      sendToDaemon("patchState", { enabled: true, effects: { liteMode: anim === "static" ? st.effects?.liteMode : false }, borders: { animateBorders: anim !== "static", activeRowAnim: anim } });
    });
    pop.querySelector("#agy-tp-ridge")?.addEventListener("change", (ev) => {
      sendToDaemon("patchState", { enabled: true, effects: { composerRidge: ev.target.value } });
    });
    pop.querySelector("#agy-tp-reset")?.addEventListener("click", () => sendToDaemon("selectPreset", { presetId: "original" }));
    pop.querySelector("#agy-tp-open-full")?.addEventListener("click", () => window.open(studioUrl, "_blank"));
  }

  function ensureFab() {
    if (document.getElementById(FAB_ID) || !document.body) return;
    const fab = document.createElement("button");
    fab.id = FAB_ID;
    fab.type = "button";
    fab.title = "Tùy chỉnh giao diện Antigravity";
    fab.innerHTML = '<span style="display:inline-block;width:9px;height:9px;border-radius:50%%;background:linear-gradient(135deg,#ff5f6d,#ffc371,#38ef7d,#4facfe,#a855f7)"></span><span>Giao diện</span>';
    fab.addEventListener("click", (ev) => {
      ev.stopPropagation();
      popoverOpen = !popoverOpen;
      renderPopover();
    });
    document.body.appendChild(fab);
  }

  function getCurrentCascadeId() {
    const m = location.pathname.match(/\/c\/([^/?#]+)/);
    if (m) return m[1];
    const sel = document.querySelector('.agy-sidebar-row[data-selected="true"]');
    return sel?.getAttribute("data-cascade-id") || "";
  }

  function extractRowTitle(row) {
    const clone = row.cloneNode(true);
    clone.querySelectorAll("a, .agy-tp-fav-btn, .agy-tp-fav-tag, .agy-tp-row-crest, .agy-tp-ring-clip, kbd, .agy-row-shortcut-badge, .agy-row-actions, .agy-row-status").forEach((n) => n.remove());
    const lines = (clone.innerText || clone.textContent || "").split(/\r?\n/).map((s) => s.trim()).filter(Boolean);
    const cleaned = lines.filter((s) => !/^(?:\d+[smhdw]|now|Ctrl\+\d+)$/i.test(s));
    return (cleaned[0] || lines[0] || "").slice(0, 64);
  }

  function syncFavorites(state) {
    const fav = state?.favorites;
    const enabled = Boolean(state?.enabled && fav?.enabled);
    const items = fav?.items || {};
    const defColor = fav?.defaultColor || "#f59e0b";
    const defIcon = fav?.defaultIcon || "★";

    const rows = [...document.querySelectorAll('.agy-sidebar-row[data-cascade-id]')];
    const seenConvs = [];

    for (const row of rows) {
      const cid = row.getAttribute("data-cascade-id");
      if (!cid) continue;
      const title = extractRowTitle(row);
      if (title) seenConvs.push({ id: cid, title, selected: row.getAttribute("data-selected") === "true" });

      const entry = enabled ? items[cid] : null;
      // Remove any old star/tag previously placed inside overlay <a>
      row.querySelectorAll("a > .agy-tp-fav-btn, a > .agy-tp-fav-tag").forEach((n) => n.remove());

      if (entry) {
        const col = entry.color || defColor;
        row.setAttribute("data-agy-fav", "true");
        row.style.setProperty("--agy-fav-color", col);
      } else {
        row.removeAttribute("data-agy-fav");
        row.style.removeProperty("--agy-fav-color");
      }

      // Quick star button directly in flex row (above overlay <a>)
      let btn = row.querySelector(":scope > .agy-tp-fav-btn");
      if (enabled && fav.showStarOnRow) {
        if (!btn) {
          btn = document.createElement("button");
          btn.type = "button";
          btn.className = "agy-tp-fav-btn";
          btn.style.position = "relative";
          btn.style.zIndex = "6";
          btn.addEventListener("click", (ev) => {
            ev.preventDefault();
            ev.stopPropagation();
            const curTitle = extractRowTitle(row) || cid.slice(0, 8);
            sendToDaemon("toggleFavorite", { id: cid, title: curTitle });
          });
          row.prepend(btn);
        }
        const wantChar = entry ? (entry.icon || defIcon) : "☆";
        if (btn.textContent !== wantChar) btn.textContent = wantChar;
        btn.title = entry ? "Bỏ yêu thích cuộc trò chuyện này" : "Đánh dấu cuộc trò chuyện yêu thích";
      } else {
        btn?.remove();
      }

      // Custom Tag pill right after star/title inside flex row
      let tagEl = row.querySelector(":scope > .agy-tp-fav-tag");
      const wantTag = entry && entry.label ? entry.label.trim() : "";
      if (wantTag) {
        if (!tagEl) {
          tagEl = document.createElement("span");
          tagEl.className = "agy-tp-fav-tag";
          tagEl.style.position = "relative";
          tagEl.style.zIndex = "5";
          tagEl.style.alignSelf = "center";
          row.appendChild(tagEl);
        }
        if (tagEl.textContent !== wantTag) tagEl.textContent = wantTag;
      } else {
        tagEl?.remove();
      }
    }

    // Report live conversation list to daemon so Theme Studio can list & star them in 1 click
    const convSig = seenConvs.map((c) => c.id + ":" + c.title + ":" + (c.selected ? 1 : 0)).join("|");
    if (convSig && convSig !== lastReportedConvSig) {
      lastReportedConvSig = convSig;
      sendToDaemon("reportConversations", { conversations: seenConvs });
    }

    // Anti-Mistype Guard on currently open conversation!
    const curId = getCurrentCascadeId();
    const activeFav = enabled && curId ? items[curId] : null;
    const html = document.documentElement;
    if (activeFav) {
      const col = activeFav.color || defColor;
      const icon = activeFav.icon || defIcon;
      const tag = activeFav.label ? (icon + " " + activeFav.label) : (icon + " Yêu thích");
      html.setAttribute("data-agy-fav-active", "true");
      html.style.setProperty("--agy-active-fav-color", col);

      // 1. Titlebar prominent badge
      const titleCrumb = document.querySelector('span[data-testid="breadcrumb-segment"]');
      let tbBadge = document.getElementById("agy-tp-title-fav-badge");
      if (fav.guardTitlebar && titleCrumb?.parentElement) {
        if (!tbBadge || tbBadge.parentElement !== titleCrumb.parentElement) {
          tbBadge?.remove();
          tbBadge = document.createElement("span");
          tbBadge.id = "agy-tp-title-fav-badge";
          titleCrumb.insertAdjacentElement("afterend", tbBadge);
        }
        if (tbBadge.textContent !== tag) tbBadge.textContent = tag;
      } else {
        tbBadge?.remove();
      }

      // 2. Composer anti-mistype pill
      const footer = document.querySelector(".agy-composer-footer");
      let compPill = document.getElementById("agy-tp-composer-fav-pill");
      if (fav.guardComposer && footer) {
        if (!compPill || compPill.parentElement !== footer) {
          compPill?.remove();
          compPill = document.createElement("span");
          compPill.id = "agy-tp-composer-fav-pill";
          footer.prepend(compPill);
        }
        const shortName = activeFav.label ? tag : (icon + " " + (activeFav.title || "Yêu thích").slice(0, 18));
        if (compPill.textContent !== shortName) compPill.textContent = shortName;
      } else {
        compPill?.remove();
      }
    } else {
      html.removeAttribute("data-agy-fav-active");
      html.style.removeProperty("--agy-active-fav-color");
      document.getElementById("agy-tp-title-fav-badge")?.remove();
      document.getElementById("agy-tp-composer-fav-pill")?.remove();
    }
  }

  function syncTitleClock(state) {
    const want = Boolean(state?.enabled && state.effects?.showTitleClock);
    const tb = document.querySelector('[data-testid="pane-titlebar-toolbar"]');
    let clk = document.getElementById("agy-tp-title-clock");
    if (!want || !tb) {
      if (clockTimer) { clearInterval(clockTimer); clockTimer = null; }
      clk?.remove();
      return;
    }
    if (!clk || clk.parentElement !== tb) {
      clk?.remove();
      clk = document.createElement("span");
      clk.id = "agy-tp-title-clock";
      tb.prepend(clk);
    }
    const fmt = () => {
      const d = new Date();
      clk.textContent = String(d.getHours()).padStart(2, "0") + ":" + String(d.getMinutes()).padStart(2, "0");
    };
    fmt();
    if (!clockTimer) {
      clockTimer = setInterval(() => { if (!document.hidden && clk.isConnected) fmt(); }, 20000);
    }
  }

  function syncDom() {
    if (!currentPayload) return;
    const { state, resolved } = currentPayload;
    syncRootAttributes(state);
    syncActiveRowRing(state);
    syncComposerRidge(state, resolved);
    syncBrandIcon(state, resolved);
    syncActiveRowIcon(state, resolved);
    syncFavorites(state);
    syncTitleClock(state);
    ensureFab();
  }

  function scheduleSync() {
    if (debounceTimer) return;
    debounceTimer = setTimeout(() => {
      debounceTimer = null;
      syncDom();
    }, 350);
  }

  function ensureObserver() {
    if (observer || !document.body) return;
    observer = new MutationObserver((mutations) => {
      for (const m of mutations) {
        const t = m.target;
        if (t && t.nodeType === 1 && (t.id?.startsWith("agy-tp-") || t.closest?.("#agy-tp-popover, #agy-tp-composer-ridge"))) {
          continue;
        }
        scheduleSync();
        break;
      }
    });
    observer.observe(document.body, {
      childList: true,
      subtree: true,
      attributes: true,
      attributeFilter: ["data-selected"],
    });
  }

  window.__AGY_THEMES_PLUGIN__ = {
    version: "2.7.2",
    applyCssOnly(cssText) {
      ensureStyleTag(cssText || "");
      return true;
    },
    apply(payload) {
      currentPayload = payload;
      ensureStyleTag(payload.css || "");
      syncDom();
      if (popoverOpen) renderPopover();
      ensureObserver();
      return { ok: true, preset: payload.state?.presetId };
    },
    cleanup() {
      popoverOpen = false;
      clearTimeout(debounceTimer);
      debounceTimer = null;
      if (clockTimer) { clearInterval(clockTimer); clockTimer = null; }
      observer?.disconnect();
      observer = null;
      stopParticles();
      document.getElementById(STYLE_ID)?.remove();
      document.getElementById(RIDGE_ID)?.remove();
      document.getElementById(FAB_ID)?.remove();
      document.getElementById(POPOVER_ID)?.remove();
      document.getElementById("agy-tp-title-fav-badge")?.remove();
      document.getElementById("agy-tp-composer-fav-pill")?.remove();
      document.getElementById("agy-tp-title-clock")?.remove();
      document.querySelectorAll(".agy-tp-brand-img, .agy-tp-brand-badge, .agy-tp-row-crest, .agy-tp-ring-clip, .agy-tp-fav-btn, .agy-tp-fav-tag").forEach((el) => el.remove());
      document.querySelectorAll("[data-agy-fav]").forEach((el) => { el.removeAttribute("data-agy-fav"); el.style.removeProperty("--agy-fav-color"); });
      document.documentElement.removeAttribute("data-agy-fav-active");
      document.documentElement.style.removeProperty("--agy-active-fav-color");
      document.querySelectorAll('[data-agy-tp-hidden="1"]').forEach((el) => {
        el.style.display = "";
        delete el.dataset.agyTpHidden;
      });
      syncRootAttributes({ enabled: false });
      return { cleaned: true };
    },
  };
  return "bootstrapped-v2.1";
})();`, string(presetJSON))
}

func BuildStatePushScript(st ThemeState, studioURL string) string {
	css := BuildThemeCSS(st)
	brandURL := ResolveIconURL(st.Icons.BrandIconID, st.Icons.BrandCustomDataURL, st.Icons.UploadedIcons)
	items := make([]RidgeItem, 0, len(st.Icons.RidgeItems))
	for _, item := range st.Icons.RidgeItems {
		u := item.DataURL
		if u == "" {
			u = ResolveIconURL(item.IconID, "", st.Icons.UploadedIcons)
		}
		if u != "" {
			sz := item.Size
			if sz <= 0 {
				sz = 24
			}
			side := item.Side
			if side != "left" && side != "center" && side != "right" {
				side = "left"
			}
			items = append(items, RidgeItem{
				ID:      item.ID,
				IconID:  item.IconID,
				Name:    item.Name,
				DataURL: u,
				Side:    side,
				Size:    sz,
				Anim:    item.Anim,
			})
		}
	}

	payload := map[string]any{
		"state":     st,
		"css":       css,
		"studioUrl": studioURL,
		"resolved": map[string]any{
			"brandUrl":   brandURL,
			"ridgeItems": items,
		},
	}
	raw, _ := json.Marshal(payload)
	return fmt.Sprintf("window.__AGY_THEMES_PLUGIN__?.apply(%s)", string(raw))
}

func BuildCSSOnlyPushScript(st ThemeState) string {
	cssJSON, _ := json.Marshal(BuildThemeCSS(st))
	return fmt.Sprintf("window.__AGY_THEMES_PLUGIN__?.applyCssOnly(%s)", string(cssJSON))
}
