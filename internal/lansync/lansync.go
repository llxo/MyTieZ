package lansync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultPort is the default TCP port for LAN clipboard sync.
	DefaultPort = 19847

	protocolVersion = "mytiez-lan-v1"
	maxPayloadBytes = 16 << 20
	pushTimeout     = 3 * time.Second
)

// Payload represents a single clipboard item sent between LAN peers.
type Payload struct {
	OriginDeviceID string `json:"origin_device_id"`
	OriginName     string `json:"origin_name"`
	Kind           string `json:"kind"`
	Content        string `json:"content,omitempty"`
	HTMLContent    string `json:"html_content,omitempty"`
	ImageBase64    string `json:"image_base64,omitempty"`
	CreatedAt      int64  `json:"created_at"`
}

// HealthResponse is returned by GET /health for peer verification.
type HealthResponse struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	Protocol   string `json:"protocol"`
}

// Config configures a LAN sync Service.
type Config struct {
	Port       int
	DeviceID   string
	DeviceName string
	Peers      []string
	OnReceive  func(Payload)
}

// Service runs an event-driven HTTP listener for LAN clipboard synchronization.
type Service struct {
	mu      sync.RWMutex
	cfg     Config
	ln      net.Listener
	srv     *http.Server
	client  *http.Client
	running bool
}

// NewService creates a stopped LAN sync Service.
func NewService(cfg Config) *Service {
	return &Service{
		cfg:    normalizeConfig(cfg),
		client: &http.Client{Timeout: pushTimeout},
	}
}

func normalizeConfig(cfg Config) Config {
	if strings.TrimSpace(cfg.DeviceName) == "" {
		if host, err := os.Hostname(); err == nil && strings.TrimSpace(host) != "" {
			cfg.DeviceName = host
		} else {
			cfg.DeviceName = "MyTieZ"
		}
	}
	if strings.TrimSpace(cfg.DeviceID) == "" {
		cfg.DeviceID = cfg.DeviceName
	}
	return cfg
}

// Start binds the HTTP listener and begins serving sync requests.
func (s *Service) Start() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return nil
	}
	port := s.cfg.Port
	if port < 0 {
		port = DefaultPort
	}
	ln, err := net.Listen("tcp", fmt.Sprintf("0.0.0.0:%d", port))
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/sync/push", s.handlePush)
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	s.ln = ln
	s.srv = srv
	s.running = true
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = err
		}
	}()
	return nil
}

// Stop gracefully shuts down the HTTP listener.
func (s *Service) Stop() {
	s.mu.Lock()
	srv := s.srv
	s.srv = nil
	s.ln = nil
	s.running = false
	s.mu.Unlock()

	if srv != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(ctx)
	}
}

// Running reports whether the HTTP listener is active.
func (s *Service) Running() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

// Addr returns the bound listener address, or empty string if stopped.
func (s *Service) Addr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ln == nil {
		return ""
	}
	return s.ln.Addr().String()
}

// UpdateConfig updates the service configuration, restarting the listener only if the port changed while running.
func (s *Service) UpdateConfig(cfg Config) error {
	cfg = normalizeConfig(cfg)
	s.mu.Lock()
	wasRunning := s.running
	portChanged := s.cfg.Port != cfg.Port
	s.cfg = cfg
	s.mu.Unlock()

	if wasRunning && portChanged {
		s.Stop()
		return s.Start()
	}
	return nil
}

// Push asynchronously sends p to all configured peers.
func (s *Service) Push(p Payload) {
	s.mu.RLock()
	running := s.running
	cfg := s.cfg
	s.mu.RUnlock()

	if !running || len(cfg.Peers) == 0 {
		return
	}
	if p.OriginDeviceID == "" {
		p.OriginDeviceID = cfg.DeviceID
	}
	if p.OriginName == "" {
		p.OriginName = cfg.DeviceName
	}
	if p.CreatedAt == 0 {
		p.CreatedAt = time.Now().UnixMilli()
	}
	body, err := json.Marshal(p)
	if err != nil || len(body) > maxPayloadBytes {
		return
	}
	for _, peer := range cfg.Peers {
		target := NormalizePeerAddr(peer, DefaultPort)
		if target == "" {
			continue
		}
		go s.postToPeer(target, body)
	}
}

func (s *Service) postToPeer(peer string, body []byte) {
	req, err := http.NewRequest(http.MethodPost, "http://"+peer+"/sync/push", bytes.NewReader(body))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

// CheckPeer queries GET /health on a peer address.
func (s *Service) CheckPeer(peer string) (HealthResponse, error) {
	target := NormalizePeerAddr(peer, DefaultPort)
	if target == "" {
		return HealthResponse{}, errors.New("empty peer address")
	}
	req, err := http.NewRequest(http.MethodGet, "http://"+target+"/health", nil)
	if err != nil {
		return HealthResponse{}, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return HealthResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return HealthResponse{}, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var out HealthResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&out); err != nil {
		return HealthResponse{}, err
	}
	return out, nil
}

func (s *Service) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(HealthResponse{
		DeviceID:   cfg.DeviceID,
		DeviceName: cfg.DeviceName,
		Protocol:   protocolVersion,
	})
}

func (s *Service) handlePush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var p Payload
	dec := json.NewDecoder(io.LimitReader(r.Body, maxPayloadBytes))
	if err := dec.Decode(&p); err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	if p.OriginDeviceID == "" || p.OriginDeviceID == cfg.DeviceID {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if cfg.OnReceive != nil {
		cfg.OnReceive(p)
	}
	w.WriteHeader(http.StatusOK)
}

// ParsePeers splits raw peer input (comma, semicolon, or newline separated) into normalized host:port entries.
func ParsePeers(raw string, defaultPort int) []string {
	if defaultPort <= 0 {
		defaultPort = DefaultPort
	}
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == '\n' || r == '\r' || r == ' ' || r == '\t'
	})
	seen := make(map[string]struct{}, len(fields))
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		norm := NormalizePeerAddr(f, defaultPort)
		if norm == "" {
			continue
		}
		if _, ok := seen[norm]; ok {
			continue
		}
		seen[norm] = struct{}{}
		out = append(out, norm)
	}
	return out
}

// NormalizePeerAddr normalizes a peer address into host:port form.
func NormalizePeerAddr(raw string, defaultPort int) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "http://")
	s = strings.TrimPrefix(s, "https://")
	s = strings.TrimSuffix(s, "/")
	if s == "" {
		return ""
	}
	if defaultPort <= 0 {
		defaultPort = DefaultPort
	}
	if host, port, err := net.SplitHostPort(s); err == nil {
		if host == "" {
			return ""
		}
		if port == "" {
			return net.JoinHostPort(host, fmt.Sprintf("%d", defaultPort))
		}
		return net.JoinHostPort(host, port)
	}
	return net.JoinHostPort(strings.Trim(s, "[]"), fmt.Sprintf("%d", defaultPort))
}

// NormalizeText normalizes line endings to LF so Windows and macOS peers compute identical content hashes.
func NormalizeText(s string) string {
	if !strings.ContainsRune(s, '\r') {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

func isVirtualInterfaceName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return false
	}
	for _, kw := range []string{
		"docker", "wsl", "vethernet", "hyper-v", "virtualbox", "vbox",
		"vmware", "vmnet", "utun", "tun", "tap", "tailscale", "zerotier",
		"clash", "mihomo", "meta", "wireguard", "wg", "loopback", "bridge",
		"npcap", "teredo", "isatap", "hamachi",
	} {
		if strings.Contains(lower, kw) {
			return true
		}
	}
	return false
}

// IsPrivateOrLocalIP reports whether ip is a loopback, link-local, or private (RFC1918 / RFC4193) address.
func IsPrivateOrLocalIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()
}

// LocalIPv4Addrs returns non-loopback local IPv4 addresses for display in settings,
// filtering out common virtual/VPN adapters and prioritizing RFC1918 private LAN addresses.
func LocalIPv4Addrs() []string {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil
	}
	var preferred, fallback []string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		virtual := isVirtualInterfaceName(iface.Name)
		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}
			ip4 := ipNet.IP.To4()
			if ip4 == nil || ip4.IsLoopback() || ip4.IsLinkLocalUnicast() {
				continue
			}
			s := ip4.String()
			if !virtual && ip4.IsPrivate() {
				preferred = append(preferred, s)
			} else if ip4.IsPrivate() {
				fallback = append(fallback, s)
			}
		}
	}
	if len(preferred) > 0 {
		return preferred
	}
	return fallback
}
