package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const wsGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

var mainPagePattern = regexp.MustCompile(`^https?://(127\.0\.0\.1|localhost):\d+/`)

// LocalWS is a minimal, zero-dependency RFC 6455 WebSocket client over raw TCP.
// It never consults HTTP_PROXY / HTTPS_PROXY env vars.
type LocalWS struct {
	conn   net.Conn
	br     *bufio.Reader
	wmu    sync.Mutex
	closed atomic.Bool
}

func dialLocalWS(rawURL string, timeout time.Duration) (*LocalWS, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":80"
	}
	conn, err := net.DialTimeout("tcp", host, timeout)
	if err != nil {
		return nil, err
	}

	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		conn.Close()
		return nil, err
	}
	key := base64.StdEncoding.EncodeToString(keyBytes[:])
	h := sha1.Sum([]byte(key + wsGUID))
	expectedAccept := base64.StdEncoding.EncodeToString(h[:])

	path := u.RequestURI()
	req := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		path, host, key,
	)
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := conn.Write([]byte(req)); err != nil {
		conn.Close()
		return nil, err
	}

	br := bufio.NewReaderSize(conn, 32*1024)
	statusLine, err := br.ReadString('\n')
	if err != nil {
		conn.Close()
		return nil, err
	}
	if !strings.Contains(statusLine, "101 ") {
		conn.Close()
		return nil, fmt.Errorf("ws handshake failed: %s", strings.TrimSpace(statusLine))
	}

	acceptOK := false
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			conn.Close()
			return nil, err
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			break
		}
		if strings.HasPrefix(strings.ToLower(trimmed), "sec-websocket-accept:") {
			if strings.Contains(trimmed, expectedAccept) {
				acceptOK = true
			}
		}
	}
	if !acceptOK {
		conn.Close()
		return nil, errors.New("ws handshake invalid Sec-WebSocket-Accept")
	}

	_ = conn.SetDeadline(time.Time{})
	return &LocalWS{conn: conn, br: br}, nil
}

func (ws *LocalWS) writeFrame(opcode byte, payload []byte) error {
	if ws.closed.Load() {
		return errors.New("ws closed")
	}
	ws.wmu.Lock()
	defer ws.wmu.Unlock()

	var maskKey [4]byte
	_, _ = rand.Read(maskKey[:])

	n := len(payload)
	var header []byte
	switch {
	case n < 126:
		header = make([]byte, 6)
		header[0] = 0x80 | opcode
		header[1] = 0x80 | byte(n)
		copy(header[2:6], maskKey[:])
	case n < 65536:
		header = make([]byte, 8)
		header[0] = 0x80 | opcode
		header[1] = 0x80 | 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
		copy(header[4:8], maskKey[:])
	default:
		header = make([]byte, 14)
		header[0] = 0x80 | opcode
		header[1] = 0x80 | 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
		copy(header[10:14], maskKey[:])
	}

	buf := make([]byte, len(header)+n)
	copy(buf, header)
	for i := 0; i < n; i++ {
		buf[len(header)+i] = payload[i] ^ maskKey[i&3]
	}
	_, err := ws.conn.Write(buf)
	return err
}

func (ws *LocalWS) WriteText(data []byte) error {
	return ws.writeFrame(0x1, data)
}

func (ws *LocalWS) ReadMessage() ([]byte, error) {
	var msgBuf []byte
	for {
		b0, err := ws.br.ReadByte()
		if err != nil {
			return nil, err
		}
		b1, err := ws.br.ReadByte()
		if err != nil {
			return nil, err
		}
		fin := (b0 & 0x80) != 0
		opcode := b0 & 0x0f
		masked := (b1 & 0x80) != 0
		plen := uint64(b1 & 0x7f)

		if plen == 126 {
			var ext [2]byte
			if _, err := io.ReadFull(ws.br, ext[:]); err != nil {
				return nil, err
			}
			plen = uint64(binary.BigEndian.Uint16(ext[:]))
		} else if plen == 127 {
			var ext [8]byte
			if _, err := io.ReadFull(ws.br, ext[:]); err != nil {
				return nil, err
			}
			plen = binary.BigEndian.Uint64(ext[:])
		}

		var maskKey [4]byte
		if masked {
			if _, err := io.ReadFull(ws.br, maskKey[:]); err != nil {
				return nil, err
			}
		}

		payload := make([]byte, plen)
		if plen > 0 {
			if _, err := io.ReadFull(ws.br, payload); err != nil {
				return nil, err
			}
			if masked {
				for i := range payload {
					payload[i] ^= maskKey[i&3]
				}
			}
		}

		switch opcode {
		case 0x8: // close
			ws.Close()
			return nil, io.EOF
		case 0x9: // ping
			_ = ws.writeFrame(0xA, payload)
			continue
		case 0xA: // pong
			continue
		case 0x1, 0x2:
			if fin && len(msgBuf) == 0 {
				return payload, nil
			}
			msgBuf = append(msgBuf, payload...)
			if fin {
				return msgBuf, nil
			}
		case 0x0:
			msgBuf = append(msgBuf, payload...)
			if fin {
				return msgBuf, nil
			}
		}
	}
}

func (ws *LocalWS) Close() {
	if ws.closed.Swap(true) {
		return
	}
	_ = ws.writeFrame(0x8, nil)
	_ = ws.conn.Close()
}

// --- CDP Protocol Client ---

type CdpTarget struct {
	ID                   string `json:"id"`
	Type                 string `json:"type"`
	Title                string `json:"title"`
	URL                  string `json:"url"`
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

type cdpEnvelope struct {
	ID     int64           `json:"id,omitempty"`
	Method string          `json:"method,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

type cdpResponse struct {
	result json.RawMessage
	err    error
}

type CdpClient struct {
	target    CdpTarget
	ws        *LocalWS
	nextID    atomic.Int64
	pmu       sync.Mutex
	pending   map[int64]chan cdpResponse
	onEvent   func(method string, params json.RawMessage)
	onClose   func()
	closed    atomic.Bool
	attachedAt string
}

func newCdpClient(target CdpTarget, onEvent func(string, json.RawMessage), onClose func()) (*CdpClient, error) {
	ws, err := dialLocalWS(target.WebSocketDebuggerURL, 4*time.Second)
	if err != nil {
		return nil, err
	}
	c := &CdpClient{
		target:     target,
		ws:         ws,
		pending:    make(map[int64]chan cdpResponse),
		onEvent:    onEvent,
		onClose:    onClose,
		attachedAt: time.Now().UTC().Format(time.RFC3339),
	}
	go c.readLoop()
	return c, nil
}

func (c *CdpClient) readLoop() {
	defer func() {
		c.closed.Store(true)
		c.pmu.Lock()
		for id, ch := range c.pending {
			ch <- cdpResponse{err: errors.New("cdp closed")}
			delete(c.pending, id)
		}
		c.pmu.Unlock()
		if c.onClose != nil {
			c.onClose()
		}
	}()

	for {
		raw, err := c.ws.ReadMessage()
		if err != nil {
			return
		}
		var env cdpEnvelope
		if err := json.Unmarshal(raw, &env); err != nil {
			continue
		}
		if env.ID > 0 {
			c.pmu.Lock()
			ch, ok := c.pending[env.ID]
			if ok {
				delete(c.pending, env.ID)
			}
			c.pmu.Unlock()
			if ok {
				if env.Error != nil {
					ch <- cdpResponse{err: fmt.Errorf("cdp %d: %s", env.Error.Code, env.Error.Message)}
				} else {
					ch <- cdpResponse{result: env.Result}
				}
			}
		} else if env.Method != "" && c.onEvent != nil {
			go c.onEvent(env.Method, env.Params)
		}
	}
}

func (c *CdpClient) Send(method string, params any) (json.RawMessage, error) {
	if c.closed.Load() {
		return nil, errors.New("cdp client closed")
	}
	id := c.nextID.Add(1)
	req := map[string]any{"id": id, "method": method}
	if params != nil {
		req["params"] = params
	}
	data, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	ch := make(chan cdpResponse, 1)
	c.pmu.Lock()
	c.pending[id] = ch
	c.pmu.Unlock()

	if err := c.ws.WriteText(data); err != nil {
		c.pmu.Lock()
		delete(c.pending, id)
		c.pmu.Unlock()
		return nil, err
	}

	select {
	case res := <-ch:
		return res.result, res.err
	case <-time.After(6 * time.Second):
		c.pmu.Lock()
		delete(c.pending, id)
		c.pmu.Unlock()
		return nil, fmt.Errorf("cdp timeout: %s", method)
	}
}

func (c *CdpClient) Evaluate(expr string) error {
	_, err := c.Send("Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": true,
	})
	return err
}

func (c *CdpClient) Close() {
	c.closed.Store(true)
	c.ws.Close()
}

// --- CDP Target Manager ---

type TargetStatus struct {
	ID         string `json:"id"`
	Title      string `json:"title"`
	URL        string `json:"url"`
	AttachedAt string `json:"attachedAt"`
}

type CdpStatus struct {
	Endpoint        string         `json:"cdpEndpoint"`
	Reachable       bool           `json:"cdpReachable"`
	LastError       string         `json:"lastError"`
	AttachedTargets []TargetStatus `json:"attachedTargets"`
}

type BridgePayload struct {
	Action string          `json:"action"`
	Data   json.RawMessage `json:"data"`
}

type CdpManager struct {
	host       string
	port       int
	httpClient *http.Client

	mu        sync.Mutex
	clients   map[string]*CdpClient
	reachable bool
	lastError string
	stopCh    chan struct{}

	getBootstrap func() string
	getFullPush  func() string
	getCSSPush   func() string
	onBridge     func(BridgePayload)
}

func NewCdpManager(host string, port int) *CdpManager {
	tr := &http.Transport{
		Proxy:               nil, // NEVER use HTTP_PROXY for local CDP
		DialContext:         (&net.Dialer{Timeout: 2 * time.Second}).DialContext,
		MaxIdleConnsPerHost: 2,
		IdleConnTimeout:     30 * time.Second,
	}
	return &CdpManager{
		host:       host,
		port:       port,
		httpClient: &http.Client{Transport: tr, Timeout: 2500 * time.Millisecond},
		clients:    make(map[string]*CdpClient),
		stopCh:     make(chan struct{}),
	}
}

func (m *CdpManager) SetHooks(getBootstrap, getFullPush, getCSSPush func() string, onBridge func(BridgePayload)) {
	m.getBootstrap = getBootstrap
	m.getFullPush = getFullPush
	m.getCSSPush = getCSSPush
	m.onBridge = onBridge
}

func (m *CdpManager) Start() {
	m.PollOnce()
	go func() {
		ticker := time.NewTicker(2500 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				m.PollOnce()
			case <-m.stopCh:
				return
			}
		}
	}()
}

func (m *CdpManager) Stop() {
	select {
	case <-m.stopCh:
	default:
		close(m.stopCh)
	}
	m.mu.Lock()
	for id, c := range m.clients {
		c.Close()
		delete(m.clients, id)
	}
	m.mu.Unlock()
}

func (m *CdpManager) Status() CdpStatus {
	m.mu.Lock()
	defer m.mu.Unlock()
	list := make([]TargetStatus, 0, len(m.clients))
	for _, c := range m.clients {
		if !c.closed.Load() {
			list = append(list, TargetStatus{
				ID:         c.target.ID,
				Title:      c.target.Title,
				URL:        c.target.URL,
				AttachedAt: c.attachedAt,
			})
		}
	}
	return CdpStatus{
		Endpoint:        fmt.Sprintf("http://%s:%d", m.host, m.port),
		Reachable:       m.reachable,
		LastError:       m.lastError,
		AttachedTargets: list,
	}
}

func (m *CdpManager) fetchTargets() ([]CdpTarget, error) {
	u := fmt.Sprintf("http://%s:%d/json/list", m.host, m.port)
	resp, err := m.httpClient.Get(u)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("cdp HTTP %d", resp.StatusCode)
	}
	var targets []CdpTarget
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return nil, err
	}
	return targets, nil
}

func (m *CdpManager) PollOnce() {
	targets, err := m.fetchTargets()
	if err != nil {
		m.mu.Lock()
		m.reachable = false
		m.lastError = err.Error()
		m.mu.Unlock()
		return
	}

	active := make(map[string]CdpTarget)
	for _, t := range targets {
		if t.Type == "page" && t.WebSocketDebuggerURL != "" && mainPagePattern.MatchString(t.URL) {
			active[t.ID] = t
		}
	}

	m.mu.Lock()
	m.reachable = true
	m.lastError = ""
	for id, c := range m.clients {
		if _, ok := active[id]; !ok || c.closed.Load() {
			c.Close()
			delete(m.clients, id)
		}
	}
	var toAttach []CdpTarget
	for id, t := range active {
		if _, exists := m.clients[id]; !exists {
			toAttach = append(toAttach, t)
		}
	}
	m.mu.Unlock()

	for _, t := range toAttach {
		if err := m.attachTarget(t); err != nil {
			m.mu.Lock()
			m.lastError = err.Error()
			m.mu.Unlock()
		}
	}
}

func (m *CdpManager) attachTarget(target CdpTarget) error {
	var client *CdpClient
	var err error

	injectNow := func() {
		if client == nil || client.closed.Load() {
			return
		}
		if m.getBootstrap != nil {
			_ = client.Evaluate(m.getBootstrap())
		}
		if m.getFullPush != nil {
			_ = client.Evaluate(m.getFullPush())
		}
	}

	onEvent := func(method string, params json.RawMessage) {
		switch method {
		case "Runtime.bindingCalled":
			var bp struct {
				Name    string `json:"name"`
				Payload string `json:"payload"`
			}
			if json.Unmarshal(params, &bp) == nil && bp.Name == "__agyThemesBridge" && m.onBridge != nil {
				var msg BridgePayload
				if json.Unmarshal([]byte(bp.Payload), &msg) == nil {
					m.onBridge(msg)
				}
			}
		case "Page.loadEventFired":
			injectNow()
		case "Runtime.executionContextCreated":
			var ctxEv struct {
				Context struct {
					AuxData struct {
						IsDefault bool `json:"isDefault"`
					} `json:"auxData"`
				} `json:"context"`
			}
			if json.Unmarshal(params, &ctxEv) == nil && ctxEv.Context.AuxData.IsDefault {
				injectNow()
			}
		}
	}

	onClose := func() {
		m.mu.Lock()
		if m.clients[target.ID] == client {
			delete(m.clients, target.ID)
		}
		m.mu.Unlock()
		log.Printf("[theme-daemon] Detached CDP target: %s", target.ID)
	}

	client, err = newCdpClient(target, onEvent, onClose)
	if err != nil {
		return err
	}

	m.mu.Lock()
	m.clients[target.ID] = client
	m.mu.Unlock()

	_, _ = client.Send("Runtime.enable", nil)
	_, _ = client.Send("Page.enable", nil)
	_, _ = client.Send("Runtime.addBinding", map[string]any{"name": "__agyThemesBridge"})
	if m.getBootstrap != nil {
		_, _ = client.Send("Page.addScriptToEvaluateOnNewDocument", map[string]any{
			"source": m.getBootstrap(),
		})
	}

	injectNow()
	log.Printf("[theme-daemon] Attached CDP target: %s", target.Title)
	return nil
}

func (m *CdpManager) broadcastExpr(expr string) {
	m.mu.Lock()
	list := make([]*CdpClient, 0, len(m.clients))
	for _, c := range m.clients {
		if !c.closed.Load() {
			list = append(list, c)
		}
	}
	m.mu.Unlock()

	var wg sync.WaitGroup
	for _, c := range list {
		wg.Add(1)
		go func(cl *CdpClient) {
			defer wg.Done()
			_ = cl.Evaluate(expr)
		}(c)
	}
	wg.Wait()
}

func (m *CdpManager) BroadcastFull() {
	if m.getFullPush == nil {
		return
	}
	m.broadcastExpr(m.getFullPush())
}

func (m *CdpManager) BroadcastCSSOnly() {
	if m.getCSSPush == nil {
		return
	}
	m.broadcastExpr(m.getCSSPush())
}

func (m *CdpManager) CleanupAll() int {
	m.mu.Lock()
	count := len(m.clients)
	m.mu.Unlock()
	m.broadcastExpr(`window.__AGY_THEMES_PLUGIN__?.cleanup?.()`)
	return count
}
