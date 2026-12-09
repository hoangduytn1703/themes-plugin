package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	mcpAppURI     = "ui://themes-plugin/studio.html"
	mcpAppMime    = "text/html;profile=mcp-app"
	mcpAppVersion = "2.6.0"
)

func daemonURLFile() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share", "antigravity-themes-plugin", "daemon-url.txt")
}

func writeDaemonURL(u string) {
	p := daemonURLFile()
	_ = os.MkdirAll(filepath.Dir(p), 0o755)
	_ = os.WriteFile(p, []byte(strings.TrimSpace(u)+"\n"), 0o644)
}

func readDaemonURL() string {
	b, err := os.ReadFile(daemonURLFile())
	if err != nil {
		return "http://127.0.0.1:19229"
	}
	u := strings.TrimSpace(string(b))
	if u == "" {
		return "http://127.0.0.1:19229"
	}
	return strings.TrimRight(u, "/")
}

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

func buildMCPTools() []map[string]any {
	return []map[string]any{
		{
			"name":        "open_theme_studio",
			"title":       "Theme Studio",
			"description": "Mở Theme Studio để tùy chỉnh màu sắc, viền animation, icon/logo đội bóng, hạt hiệu ứng, font chữ và bố cục cho Antigravity Desktop.",
			"inputSchema": map[string]any{
				"type":       "object",
				"properties": map[string]any{},
				"required":   []string{},
			},
			"_meta": map[string]any{
				"ui": map[string]any{
					"resourceUri": mcpAppURI,
				},
				"com.google.antigravity/ui": map[string]any{
					"entrypoints": []map[string]any{
						{"type": "global", "title": "Theme Studio"},
						{"type": "aux_pane", "title": "Theme Studio"},
					},
				},
			},
		},
		{
			"name":        "theme_api",
			"description": "Internal bridge used by Theme Studio UI to read and update live Antigravity themes.",
			"inputSchema": map[string]any{
				"type": "object",
				"properties": map[string]any{
					"method": map[string]any{"type": "string"},
					"path":   map[string]any{"type": "string"},
					"body":   map[string]any{},
				},
				"required": []string{"path"},
			},
			"_meta": map[string]any{
				"ui": map[string]any{
					"visibility": []string{"app"},
				},
			},
		},
	}
}

func renderMCPStudioHTML() string {
	// Mark HTML so studio.html switches `api()` from fetch() to MCP App postMessage tools/call
	raw := string(studioHTML)
	return strings.Replace(raw, "<head>", `<head><meta name="agy-mcp-app" content="1"/>`, 1)
}

func proxyToDaemon(client *http.Client, method, path string, body json.RawMessage) (any, error) {
	if method == "" {
		method = "GET"
	}
	if !strings.HasPrefix(path, "/api/") && path != "/healthz" {
		return nil, fmt.Errorf("disallowed path: %s", path)
	}
	base := readDaemonURL()
	var reqBody io.Reader
	if len(body) > 0 && string(body) != "null" && method != "GET" {
		reqBody = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, base+path, reqBody)
	if err != nil {
		return nil, err
	}
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil {
		return nil, err
	}
	var parsed any
	if err := json.Unmarshal(data, &parsed); err != nil {
		return map[string]any{"raw": string(data)}, nil
	}
	return parsed, nil
}

func runMCPServer() {
	tr := &http.Transport{
		Proxy:       nil, // Never proxy 127.0.0.1
		DialContext: (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
	}
	httpClient := &http.Client{Transport: tr, Timeout: 6 * time.Second}
	tools := buildMCPTools()

	writeResp := func(resp mcpResponse) {
		b, err := json.Marshal(resp)
		if err != nil {
			return
		}
		_, _ = os.Stdout.Write(append(b, '\n'))
	}

	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 64*1024), 8*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req mcpRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			writeResp(mcpResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &mcpError{Code: -32700, Message: "parse error"},
			})
			continue
		}
		// Notifications have no id -> no response
		if len(req.ID) == 0 || string(req.ID) == "null" {
			continue
		}

		var result any
		var rpcErr *mcpError

		switch req.Method {
		case "initialize":
			var p struct {
				ProtocolVersion string `json:"protocolVersion"`
			}
			_ = json.Unmarshal(req.Params, &p)
			pv := p.ProtocolVersion
			if pv == "" {
				pv = "2025-06-18"
			}
			result = map[string]any{
				"protocolVersion": pv,
				"capabilities": map[string]any{
					"tools":     map[string]any{},
					"resources": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "themes-plugin",
					"version": mcpAppVersion,
				},
			}
		case "ping":
			result = map[string]any{}
		case "tools/list":
			result = map[string]any{"tools": tools}
		case "resources/list":
			result = map[string]any{
				"resources": []map[string]any{
					{
						"uri":         mcpAppURI,
						"name":        "Theme Studio",
						"description": "Giao diện tùy chỉnh Theme Studio cho Antigravity Desktop",
						"mimeType":    mcpAppMime,
						"_meta":       map[string]any{"ui": map[string]any{"prefersBorder": false}},
					},
				},
			}
		case "resources/templates/list":
			result = map[string]any{"resourceTemplates": []any{}}
		case "resources/read":
			var p struct {
				URI string `json:"uri"`
			}
			_ = json.Unmarshal(req.Params, &p)
			if p.URI != mcpAppURI {
				rpcErr = &mcpError{Code: -32602, Message: "unknown resource: " + p.URI}
			} else {
				result = map[string]any{
					"contents": []map[string]any{
						{
							"uri":      mcpAppURI,
							"mimeType": mcpAppMime,
							"text":     renderMCPStudioHTML(),
							"_meta":    map[string]any{"ui": map[string]any{"prefersBorder": false}},
						},
					},
				}
			}
		case "tools/call":
			var p struct {
				Name      string          `json:"name"`
				Arguments json.RawMessage `json:"arguments"`
			}
			_ = json.Unmarshal(req.Params, &p)
			switch p.Name {
			case "open_theme_studio":
				result = map[string]any{
					"content": []map[string]any{
						{"type": "text", "text": "Theme Studio đang mở — bạn có thể tùy chỉnh màu sắc, viền animation, icon/logo đội bóng và bố cục trực tiếp."},
					},
				}
			case "theme_api":
				var args struct {
					Method string          `json:"method"`
					Path   string          `json:"path"`
					Body   json.RawMessage `json:"body"`
				}
				_ = json.Unmarshal(p.Arguments, &args)
				data, err := proxyToDaemon(httpClient, args.Method, args.Path, args.Body)
				if err != nil {
					// Graceful fallback if sidecar isn't reachable yet
					if args.Path == "/api/bootstrap" {
						st := loadState(filepath.Join(resolveDataDir(), "theme-state.json"))
						data = map[string]any{
							"state":   st,
							"presets": BuildPresets(),
							"icons":   BuiltinIcons,
							"status": map[string]any{
								"cdpReachable":    false,
								"attachedTargets": []any{},
								"lastError":       "sidecar unreachable: " + err.Error(),
							},
						}
					} else {
						rpcErr = &mcpError{Code: -32000, Message: "daemon bridge error: " + err.Error()}
					}
				}
				if rpcErr == nil {
					result = map[string]any{
						"content":           []map[string]any{{"type": "text", "text": "ok"}},
						"structuredContent": data,
					}
				}
			default:
				rpcErr = &mcpError{Code: -32602, Message: "unknown tool: " + p.Name}
			}
		default:
			rpcErr = &mcpError{Code: -32601, Message: "method not found: " + req.Method}
		}

		writeResp(mcpResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result:  result,
			Error:   rpcErr,
		})
	}
}
