package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"syscall"
	"time"
)

//go:embed studio.html
var studioHTML []byte

type LiveConversation struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Selected bool   `json:"selected"`
}

type App struct {
	mu            sync.Mutex
	state         ThemeState
	presets       []Preset
	conversations []LiveConversation
	stateFile     string
	studioURL     string
	cdp           *CdpManager

	saveMu    sync.Mutex
	saveTimer *time.Timer
}

func envInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func envStr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func resolveDataDir() string {
	if d := os.Getenv("ANTIGRAVITY_EXECUTABLE_DATA_DIR"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "antigravity-themes-plugin")
}

func loadState(path string) ThemeState {
	st := DefaultState()
	raw, err := os.ReadFile(path)
	if err != nil {
		return st
	}
	if err := json.Unmarshal(raw, &st); err != nil {
		log.Printf("[theme-daemon] state parse error, using defaults: %v", err)
		return DefaultState()
	}
	// Migrate older schema fields seamlessly without losing user icons
	if st.Effects.ComposerRidge == "companions" || st.Effects.ComposerRidge == "icons-only" {
		st.Effects.ComposerRidge = "custom"
	}
	if st.Icons.RidgeItems == nil {
		st.Icons.RidgeItems = DefaultVillageRidge()
	}
	if st.Borders.ActiveRowAnim == "" {
		st.Borders.ActiveRowAnim = "spin"
	}
	if st.Borders.ComposerAnim == "" {
		st.Borders.ComposerAnim = "static"
	}
	if st.Borders.ActiveRowRadius == 0 {
		st.Borders.ActiveRowRadius = 10
	}
	if st.Borders.NewConvStyle == "" {
		st.Borders.NewConvStyle = "default"
	}
	if st.Effects.GlowIntensity == 0 {
		st.Effects.GlowIntensity = 1.0
	}
	if st.Layout.FontSize == 0 {
		st.Layout = DefaultState().Layout
	}
	if st.Icons.WatermarkMode == "" {
		st.Icons.WatermarkMode = "watermark"
	}
	if st.Effects.RidgeLineStyle == "" {
		st.Effects.RidgeLineStyle = "frost"
	}
	if st.Effects.RidgeLineColor == "" {
		st.Effects.RidgeLineColor = "#8caaee"
	}
	if st.Effects.RidgeLineHeight == 0 {
		st.Effects.RidgeLineHeight = 3
	}
	if st.Effects.RidgeLineAnim == "" {
		st.Effects.RidgeLineAnim = "static"
	}
	if st.Navigator.Visibility == "" {
		st.Navigator = DefaultState().Navigator
	}
	if st.Titlebar.Style == "" {
		st.Titlebar = DefaultState().Titlebar
	}
	if st.Favorites.RowStyle == "" {
		def := DefaultState().Favorites
		st.Favorites = def
	}
	if st.Favorites.Items == nil {
		st.Favorites.Items = map[string]FavoriteItem{}
	}
	return st
}

func (a *App) scheduleSave() {
	a.saveMu.Lock()
	defer a.saveMu.Unlock()
	if a.saveTimer != nil {
		a.saveTimer.Stop()
	}
	a.saveTimer = time.AfterFunc(450*time.Millisecond, func() {
		a.saveNow()
	})
}

func (a *App) saveNow() {
	a.mu.Lock()
	data, err := json.MarshalIndent(a.state, "", "  ")
	a.mu.Unlock()
	if err != nil {
		return
	}
	_ = os.MkdirAll(filepath.Dir(a.stateFile), 0o755)
	_ = os.WriteFile(a.stateFile, append(data, '\n'), 0o644)
}

func deepMergeMap(dst, src map[string]any) {
	for k, v := range src {
		if vm, ok := v.(map[string]any); ok {
			if dm, ok2 := dst[k].(map[string]any); ok2 {
				deepMergeMap(dm, vm)
				continue
			}
		}
		dst[k] = v
	}
}

func (a *App) patchState(rawPatch []byte) (ThemeState, error) {
	var patchMap map[string]any
	if err := json.Unmarshal(rawPatch, &patchMap); err != nil {
		return ThemeState{}, err
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	curBytes, _ := json.Marshal(a.state)
	var curMap map[string]any
	_ = json.Unmarshal(curBytes, &curMap)
	deepMergeMap(curMap, patchMap)

	mergedBytes, err := json.Marshal(curMap)
	if err != nil {
		return ThemeState{}, err
	}
	var next ThemeState
	if err := json.Unmarshal(mergedBytes, &next); err != nil {
		return ThemeState{}, err
	}
	a.state = next
	a.scheduleSave()
	return a.state, nil
}

func (a *App) selectPreset(id string) (ThemeState, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	for _, p := range a.presets {
		if p.ID == id {
			uploads := a.state.Icons.UploadedIcons
			favs := a.state.Favorites
			next := p.State
			next.Icons.UploadedIcons = uploads
			next.Favorites = favs
			a.state = next
			a.scheduleSave()
			return a.state, true
		}
	}
	return ThemeState{}, false
}

func (a *App) statusWithMem() map[string]any {
	st := a.cdp.Status()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	memMB := fmt.Sprintf("%.1f", float64(m.Sys)/1024/1024)
	return map[string]any{
		"cdpEndpoint":     st.Endpoint,
		"cdpReachable":    st.Reachable,
		"lastError":       st.LastError,
		"attachedTargets": st.AttachedTargets,
		"memMb":           memMB,
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func main() {
	cdpHost := envStr("ANTIGRAVITY_CDP_ADDRESS", "127.0.0.1")
	cdpPort := envInt("ANTIGRAVITY_CDP_PORT", 9229)

	// One-shot cleanup or stdio MCP App server mode
	for _, arg := range os.Args[1:] {
		if arg == "--mcp" {
			runMCPServer()
			return
		}
		if arg == "--cleanup-once" {
			cdp := NewCdpManager(cdpHost, cdpPort)
			cdp.PollOnce()
			n := cdp.CleanupAll()
			cdp.Stop()
			fmt.Printf(`{"cleaned":true,"targets":%d}`+"\n", n)
			return
		}
	}

	webPort := envInt("ANTIGRAVITY_SIDECAR_WEB_PORT", envInt("THEMES_STUDIO_PORT", 19229))
	stateFile := filepath.Join(resolveDataDir(), "theme-state.json")

	presets := BuildPresets()
	bootstrapJS := BuildBootstrapScript(presets)

	app := &App{
		state:     loadState(stateFile),
		presets:   presets,
		stateFile: stateFile,
		cdp:       NewCdpManager(cdpHost, cdpPort),
	}

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", webPort))
	if err != nil {
		if os.Getenv("ANTIGRAVITY_SIDECAR_WEB_PORT") == "" {
			ln, err = net.Listen("tcp", "127.0.0.1:0")
		}
		if err != nil {
			log.Fatalf("[theme-daemon] listen failed: %v", err)
		}
	}
	actualPort := ln.Addr().(*net.TCPAddr).Port
	app.studioURL = fmt.Sprintf("http://127.0.0.1:%d/", actualPort)
	writeDaemonURL(app.studioURL)

	app.cdp.SetHooks(
		func() string { return bootstrapJS },
		func() string {
			app.mu.Lock()
			st := app.state
			app.mu.Unlock()
			return BuildStatePushScript(st, app.studioURL)
		},
		func() string {
			app.mu.Lock()
			st := app.state
			app.mu.Unlock()
			return BuildCSSOnlyPushScript(st)
		},
		func(msg BridgePayload) {
			switch msg.Action {
			case "selectPreset":
				var p struct {
					PresetID string `json:"presetId"`
				}
				if json.Unmarshal(msg.Data, &p) == nil {
					if _, ok := app.selectPreset(p.PresetID); ok {
						app.cdp.BroadcastFull()
					}
				}
			case "patchState":
				if _, err := app.patchState(msg.Data); err == nil {
					app.cdp.BroadcastFull()
				}
			case "toggleFavorite":
				var p struct {
					ID    string `json:"id"`
					Title string `json:"title"`
				}
				if json.Unmarshal(msg.Data, &p) == nil && p.ID != "" {
					app.mu.Lock()
					if app.state.Favorites.Items == nil {
						app.state.Favorites.Items = map[string]FavoriteItem{}
					}
					if _, exists := app.state.Favorites.Items[p.ID]; exists {
						delete(app.state.Favorites.Items, p.ID)
					} else {
						col := app.state.Favorites.DefaultColor
						if col == "" {
							col = "#f59e0b"
						}
						ic := app.state.Favorites.DefaultIcon
						if ic == "" {
							ic = "★"
						}
						app.state.Favorites.Items[p.ID] = FavoriteItem{
							ID:    p.ID,
							Title: p.Title,
							Color: col,
							Label: "",
							Icon:  ic,
						}
					}
					app.scheduleSave()
					app.mu.Unlock()
					app.cdp.BroadcastFull()
				}
			case "reportConversations":
				var p struct {
					Conversations []LiveConversation `json:"conversations"`
				}
				if json.Unmarshal(msg.Data, &p) == nil {
					app.mu.Lock()
					app.conversations = p.Conversations
					// Keep saved favorite titles fresh if user renamed a chat
					changed := false
					for _, c := range p.Conversations {
						if it, ok := app.state.Favorites.Items[c.ID]; ok && c.Title != "" && it.Title != c.Title {
							it.Title = c.Title
							app.state.Favorites.Items[c.ID] = it
							changed = true
						}
					}
					if changed {
						app.scheduleSave()
					}
					app.mu.Unlock()
				}
			}
		},
	)

	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && r.URL.Path != "/index.html" && r.URL.Path != "/ui.html" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(studioHTML)
	})

	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, map[string]any{"ok": true, "cdp": app.statusWithMem()})
	})

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, 200, app.statusWithMem())
	})

	mux.HandleFunc("/api/bootstrap", func(w http.ResponseWriter, r *http.Request) {
		app.mu.Lock()
		st := app.state
		convs := append([]LiveConversation(nil), app.conversations...)
		app.mu.Unlock()
		writeJSON(w, 200, map[string]any{
			"state":         st,
			"presets":       app.presets,
			"icons":         BuiltinIcons,
			"conversations": convs,
			"status":        app.statusWithMem(),
		})
	})

	mux.HandleFunc("/api/favorite", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		var body struct {
			Action string       `json:"action"` // toggle | upsert | remove
			Item   FavoriteItem `json:"item"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 256*1024)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		if body.Item.ID == "" {
			writeJSON(w, 400, map[string]string{"error": "missing item.id"})
			return
		}
		app.mu.Lock()
		if app.state.Favorites.Items == nil {
			app.state.Favorites.Items = map[string]FavoriteItem{}
		}
		switch body.Action {
		case "remove":
			delete(app.state.Favorites.Items, body.Item.ID)
		case "toggle":
			if _, ok := app.state.Favorites.Items[body.Item.ID]; ok {
				delete(app.state.Favorites.Items, body.Item.ID)
			} else {
				it := body.Item
				if it.Color == "" {
					it.Color = app.state.Favorites.DefaultColor
				}
				if it.Icon == "" {
					it.Icon = app.state.Favorites.DefaultIcon
				}
				app.state.Favorites.Items[it.ID] = it
			}
		default: // upsert
			it := body.Item
			if prev, ok := app.state.Favorites.Items[it.ID]; ok {
				if it.Title == "" {
					it.Title = prev.Title
				}
				if it.Color == "" {
					it.Color = prev.Color
				}
				if it.Icon == "" {
					it.Icon = prev.Icon
				}
			}
			app.state.Favorites.Items[it.ID] = it
		}
		st := app.state
		convs := append([]LiveConversation(nil), app.conversations...)
		app.scheduleSave()
		app.mu.Unlock()
		app.cdp.BroadcastFull()
		writeJSON(w, 200, map[string]any{"ok": true, "state": st, "conversations": convs})
	})

	mux.HandleFunc("/api/state", func(w http.ResponseWriter, r *http.Request) {
		app.mu.Lock()
		st := app.state
		app.mu.Unlock()
		writeJSON(w, 200, map[string]any{"state": st})
	})

	mux.HandleFunc("/api/preset", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		var body struct {
			PresetID string `json:"presetId"`
		}
		if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&body); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		st, ok := app.selectPreset(body.PresetID)
		if !ok {
			writeJSON(w, 404, map[string]string{"error": "unknown preset"})
			return
		}
		app.cdp.BroadcastFull()
		writeJSON(w, 200, map[string]any{"ok": true, "state": st})
	})

	// Fast CSS-only patch endpoint for silky color-picker & slider drags
	mux.HandleFunc("/api/patch-css", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 1*1024*1024))
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		st, err := app.patchState(raw)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		app.cdp.BroadcastCSSOnly()
		writeJSON(w, 200, map[string]any{"ok": true, "state": st})
	})

	// Full state patch (icons, ridge, mode, border spin toggle, etc.)
	mux.HandleFunc("/api/patch", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 4*1024*1024))
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		st, err := app.patchState(raw)
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		app.cdp.BroadcastFull()
		writeJSON(w, 200, map[string]any{"ok": true, "state": st})
	})

	mux.HandleFunc("/api/replace", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, 405, map[string]string{"error": "method not allowed"})
			return
		}
		raw, err := io.ReadAll(io.LimitReader(r.Body, 4*1024*1024))
		if err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		next := DefaultState()
		if err := json.Unmarshal(raw, &next); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		app.mu.Lock()
		app.state = next
		app.mu.Unlock()
		app.scheduleSave()
		app.cdp.BroadcastFull()
		writeJSON(w, 200, map[string]any{"ok": true, "state": next})
	})

	mux.HandleFunc("/api/reset", func(w http.ResponseWriter, r *http.Request) {
		st, _ := app.selectPreset("original")
		app.cdp.BroadcastFull()
		writeJSON(w, 200, map[string]any{"ok": true, "state": st})
	})

	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("[theme-daemon] Go Theme Studio UI listening at %s", app.studioURL)
	log.Printf("[theme-daemon] Watching CDP at http://%s:%d", cdpHost, cdpPort)
	app.cdp.Start()

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatalf("[theme-daemon] HTTP error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	sig := <-sigCh
	log.Printf("[theme-daemon] Received %s, shutting down cleanly...", sig)
	app.saveNow()
	app.cdp.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
	defer cancel()
	_ = srv.Shutdown(ctx)
}
