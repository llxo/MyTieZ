package lansync

import (
	"bytes"
	"context"
	"crypto/ecdh"
	"crypto/hmac"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultPort is the default TCP port for LAN clipboard sync.
	DefaultPort = 19847

	protocolVersion = "mytiez-lan-v2"
	maxPayloadBytes = 16 << 20
	controlTimeout  = 4 * time.Second
	transferTimeout = 15 * time.Second
)

// TrustedPeer represents a paired remote peer with its own independent AES-256 key.
type TrustedPeer struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	Addr       string `json:"addr"`
	KeyBase64  string `json:"key_base64"`
	LastSeen   int64  `json:"last_seen,omitempty"`
	LastSeq    int64  `json:"last_seq,omitempty"`
}

// Payload represents a single clipboard item sent between LAN peers.
type Payload struct {
	Seq            int64  `json:"seq,omitempty"`
	OriginDeviceID string `json:"origin_device_id"`
	OriginName     string `json:"origin_name"`
	Kind           string `json:"kind"`
	Content        string `json:"content,omitempty"`
	HTMLContent    string `json:"html_content,omitempty"`
	ImageBytes     []byte `json:"-"`
	ImageBase64    string `json:"image_base64,omitempty"`
	CreatedAt      int64  `json:"created_at"`
}

// HealthResponse is returned by GET /health without exposing device hostname or ID.
type HealthResponse struct {
	Protocol string `json:"protocol"`
	Pairing  bool   `json:"pairing"`
}

// PingResponse is returned by authenticated GET /sync/ping for paired peer verification.
type PingResponse struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	Protocol   string `json:"protocol"`
	LatestSeq  int64  `json:"latest_seq"`
}

type pairRequest struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	PubKey     string `json:"pub_key"`
	Nonce      string `json:"nonce"`
	Proof      string `json:"proof"`
	ListenPort int    `json:"listen_port,omitempty"`
}

type pairResponse struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	PubKey     string `json:"pub_key"`
	Nonce      string `json:"nonce"`
	Proof      string `json:"proof"`
}

type pairingWindow struct {
	code      string
	expiresAt time.Time
	failures  int
}

// Config configures a LAN sync Service.
type Config struct {
	Port              int
	DiscoveryPort     int // 0 = DefaultDiscoveryPort, -1 = disabled, >0 = custom port
	DiscoveryBindAddr string
	DiscoveryTargets  []string
	DeviceID          string
	DeviceName        string
	TrustedPeers      []TrustedPeer
	OnReceive         func(Payload)
	OnCatchUpReceive  func(Payload)
	OnPaired          func(TrustedPeer)
	OnPeerSeen        func(deviceID, addr string, lastSeen int64)
	OnDiscovered      func(DiscoveredPeer)
	OnListSince       func(afterSeq int64, limit int) []Payload
	OnLatestSeq       func() int64
}

// Service runs an event-driven encrypted HTTP listener for LAN clipboard synchronization.
type Service struct {
	mu         sync.RWMutex
	cfg        Config
	trusted    map[string]TrustedPeer
	keys       map[string][]byte
	discovered map[string]DiscoveredPeer
	pairing    *pairingWindow
	nonces     *nonceCache
	ln         net.Listener
	srv        *http.Server
	udpConn    *net.UDPConn
	client     *http.Client
	dataClient *http.Client
	running    bool
	nowFn      func() time.Time

	catchUpMu  sync.Mutex
	catchingUp map[string]bool
}

// NewService creates a stopped LAN sync Service.
func NewService(cfg Config) *Service {
	s := &Service{
		cfg:        normalizeConfig(cfg),
		trusted:    make(map[string]TrustedPeer),
		keys:       make(map[string][]byte),
		discovered: make(map[string]DiscoveredPeer),
		catchingUp: make(map[string]bool),
		nonces:     newNonceCache(),
		client:     &http.Client{Timeout: controlTimeout},
		dataClient: &http.Client{Timeout: transferTimeout},
		nowFn:      time.Now,
	}
	s.applyTrustedPeersLocked(cfg.TrustedPeers)
	return s
}

func (s *Service) now() time.Time {
	if s.nowFn != nil {
		return s.nowFn()
	}
	return time.Now()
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

func (s *Service) applyTrustedPeersLocked(peers []TrustedPeer) {
	s.trusted = make(map[string]TrustedPeer, len(peers))
	s.keys = make(map[string][]byte, len(peers))
	for _, p := range peers {
		p.DeviceID = strings.TrimSpace(p.DeviceID)
		if p.DeviceID == "" || p.DeviceID == s.cfg.DeviceID {
			continue
		}
		key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(p.KeyBase64))
		if err != nil || len(key) != aes256KeySize {
			continue
		}
		p.Addr = NormalizePeerAddr(p.Addr, DefaultPort)
		s.trusted[p.DeviceID] = p
		s.keys[p.DeviceID] = key
	}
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
	mux.HandleFunc("/pair", s.handlePair)
	mux.HandleFunc("/sync/ping", s.handlePing)
	mux.HandleFunc("/sync/push", s.handlePush)
	mux.HandleFunc("/sync/since", s.handleSince)
	srv := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       20 * time.Second,
		WriteTimeout:      20 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	s.ln = ln
	s.srv = srv
	s.running = true
	s.startDiscoveryLocked()
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			_ = err
		}
	}()
	go func() {
		s.AnnounceOnline()
		s.CatchUpAllPeers()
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
	s.pairing = nil
	s.stopDiscoveryLocked()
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

// ListenPort returns the actual bound TCP port, or configured port if stopped.
func (s *Service) ListenPort() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.ln != nil {
		if ta, ok := s.ln.Addr().(*net.TCPAddr); ok {
			return ta.Port
		}
	}
	if s.cfg.Port > 0 {
		return s.cfg.Port
	}
	return DefaultPort
}

// UpdateConfig updates the service configuration, restarting the listener only if the port changed while running.
func (s *Service) UpdateConfig(cfg Config) error {
	cfg = normalizeConfig(cfg)
	s.mu.Lock()
	wasRunning := s.running
	portChanged := s.cfg.Port != cfg.Port
	s.cfg = cfg
	s.applyTrustedPeersLocked(cfg.TrustedPeers)
	s.mu.Unlock()

	if wasRunning && portChanged {
		s.Stop()
		return s.Start()
	}
	return nil
}

// UpsertTrustedPeer inserts or updates a trusted peer in memory.
func (s *Service) UpsertTrustedPeer(peer TrustedPeer) {
	peer.DeviceID = strings.TrimSpace(peer.DeviceID)
	if peer.DeviceID == "" {
		return
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(peer.KeyBase64))
	if err != nil || len(key) != aes256KeySize {
		return
	}
	peer.Addr = NormalizePeerAddr(peer.Addr, DefaultPort)
	s.mu.Lock()
	if peer.DeviceID != s.cfg.DeviceID {
		if existing, ok := s.trusted[peer.DeviceID]; ok {
			if peer.DeviceName == "" {
				peer.DeviceName = existing.DeviceName
			}
			if peer.Addr == "" {
				peer.Addr = existing.Addr
			}
			if peer.LastSeen < existing.LastSeen {
				peer.LastSeen = existing.LastSeen
			}
			if peer.LastSeq < existing.LastSeq {
				peer.LastSeq = existing.LastSeq
			}
		}
		s.trusted[peer.DeviceID] = peer
		s.keys[peer.DeviceID] = key
	}
	s.mu.Unlock()
}

// RemoveTrustedPeer revokes a trusted peer immediately.
func (s *Service) RemoveTrustedPeer(deviceID string) {
	s.mu.Lock()
	delete(s.trusted, deviceID)
	delete(s.keys, deviceID)
	s.mu.Unlock()
}

// TrustedPeers returns a snapshot of currently trusted peers.
func (s *Service) TrustedPeers() []TrustedPeer {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]TrustedPeer, 0, len(s.trusted))
	for _, p := range s.trusted {
		out = append(out, p)
	}
	return out
}

// StartPairing opens a time-limited one-time 6-digit pairing window.
func (s *Service) StartPairing(ttl time.Duration) (string, time.Time, error) {
	if ttl <= 0 {
		ttl = DefaultPairingTTL
	}
	code, err := generatePairingCode()
	if err != nil {
		return "", time.Time{}, err
	}
	exp := s.now().Add(ttl)
	s.mu.Lock()
	s.pairing = &pairingWindow{code: code, expiresAt: exp}
	s.mu.Unlock()
	return code, exp, nil
}

// StopPairing immediately closes any active pairing window.
func (s *Service) StopPairing() {
	s.mu.Lock()
	s.pairing = nil
	s.mu.Unlock()
}

// PairingStatus returns the current active pairing code and expiry, if still valid.
func (s *Service) PairingStatus() (string, time.Time, bool) {
	now := s.now()
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pairing == nil || !now.Before(s.pairing.expiresAt) {
		s.pairing = nil
		return "", time.Time{}, false
	}
	return s.pairing.code, s.pairing.expiresAt, true
}

// PairWithPeer performs a one-round-trip X25519 + HKDF-SHA256 authenticated pairing handshake.
func (s *Service) PairWithPeer(peerAddr, code string) (TrustedPeer, error) {
	target := NormalizePeerAddr(peerAddr, DefaultPort)
	if target == "" {
		return TrustedPeer{}, errors.New("empty peer address")
	}
	code = strings.TrimSpace(code)
	if len(code) != 6 {
		return TrustedPeer{}, ErrInvalidCode
	}
	cPriv, err := newX25519Key()
	if err != nil {
		return TrustedPeer{}, err
	}
	cPub := cPriv.PublicKey().Bytes()
	cNonce, err := randomBytes(16)
	if err != nil {
		return TrustedPeer{}, err
	}

	s.mu.RLock()
	selfID := s.cfg.DeviceID
	selfName := s.cfg.DeviceName
	s.mu.RUnlock()
	listenPort := s.ListenPort()

	proof := computePairProof(code, "pair-req", cPub, selfID, cNonce)
	reqBody, err := json.Marshal(pairRequest{
		DeviceID:   selfID,
		DeviceName: selfName,
		PubKey:     base64.StdEncoding.EncodeToString(cPub),
		Nonce:      base64.StdEncoding.EncodeToString(cNonce),
		Proof:      base64.StdEncoding.EncodeToString(proof),
		ListenPort: listenPort,
	})
	if err != nil {
		return TrustedPeer{}, err
	}

	req, err := http.NewRequest(http.MethodPost, "http://"+target+"/pair", bytes.NewReader(reqBody))
	if err != nil {
		return TrustedPeer{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return TrustedPeer{}, err
	}
	defer resp.Body.Close()

	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusForbidden:
		return TrustedPeer{}, ErrPairingClosed
	case http.StatusUnauthorized:
		return TrustedPeer{}, ErrInvalidCode
	default:
		return TrustedPeer{}, fmt.Errorf("pair failed with status %d", resp.StatusCode)
	}

	var pr pairResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&pr); err != nil {
		return TrustedPeer{}, err
	}
	if pr.DeviceID == "" || pr.DeviceID == selfID {
		return TrustedPeer{}, errors.New("invalid remote device id")
	}
	hPubBytes, err := base64.StdEncoding.DecodeString(pr.PubKey)
	if err != nil {
		return TrustedPeer{}, errors.New("invalid remote public key")
	}
	hNonce, err := base64.StdEncoding.DecodeString(pr.Nonce)
	if err != nil || len(hNonce) < 16 {
		return TrustedPeer{}, errors.New("invalid remote nonce")
	}
	hProof, err := base64.StdEncoding.DecodeString(pr.Proof)
	if err != nil {
		return TrustedPeer{}, errors.New("invalid remote proof")
	}
	expected := computePairProof(code, "pair-resp", hPubBytes, pr.DeviceID, hNonce, cNonce)
	if !hmac.Equal(hProof, expected) {
		return TrustedPeer{}, ErrInvalidCode
	}
	hPub, err := ecdh.X25519().NewPublicKey(hPubBytes)
	if err != nil {
		return TrustedPeer{}, err
	}
	shared, err := cPriv.ECDH(hPub)
	if err != nil {
		return TrustedPeer{}, err
	}
	key, err := derivePairKey(shared, cNonce, hNonce, code)
	if err != nil {
		return TrustedPeer{}, err
	}
	peer := TrustedPeer{
		DeviceID:   pr.DeviceID,
		DeviceName: pr.DeviceName,
		Addr:       target,
		KeyBase64:  base64.StdEncoding.EncodeToString(key),
		LastSeen:   s.now().UnixMilli(),
	}
	s.UpsertTrustedPeer(peer)
	return peer, nil
}

// Push encodes p in binary form and asynchronously sends AES-256-GCM encrypted copies to all trusted peers.
// Returns ErrPayloadTooLarge if p exceeds the 16 MiB limit.
func (s *Service) Push(p Payload) error {
	s.mu.RLock()
	running := s.running
	cfg := s.cfg
	peers := make([]TrustedPeer, 0, len(s.trusted))
	keys := make([][]byte, 0, len(s.trusted))
	for id, tp := range s.trusted {
		if tp.Addr == "" {
			continue
		}
		if k := s.keys[id]; len(k) == aes256KeySize {
			peers = append(peers, tp)
			keys = append(keys, k)
		}
	}
	s.mu.RUnlock()

	if !running || len(peers) == 0 {
		return nil
	}
	if p.OriginDeviceID == "" {
		p.OriginDeviceID = cfg.DeviceID
	}
	if p.OriginName == "" {
		p.OriginName = cfg.DeviceName
	}
	if p.CreatedAt == 0 {
		p.CreatedAt = s.now().UnixMilli()
	}
	plainFrame, err := encodePayloadBinary(p)
	if err != nil {
		return err
	}
	for i, peer := range peers {
		go s.postEncryptedPush(peer.Addr, cfg.DeviceID, keys[i], plainFrame)
	}
	return nil
}

func (s *Service) postEncryptedPush(addr, selfID string, key, plainFrame []byte) {
	nonce, err := randomBytes(gcmNonceSize)
	if err != nil {
		return
	}
	nonceB64 := base64.StdEncoding.EncodeToString(nonce)
	ts := strconv.FormatInt(s.now().UnixMilli(), 10)
	aad := buildPushAAD(selfID, ts, nonceB64)
	ciphertext, err := encryptAESGCM(key, nonce, plainFrame, aad)
	if err != nil {
		return
	}
	req, err := http.NewRequest(http.MethodPost, "http://"+addr+"/sync/push", bytes.NewReader(ciphertext))
	if err != nil {
		return
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set(headerVersion, "2")
	req.Header.Set(headerDeviceID, selfID)
	req.Header.Set(headerTimestamp, ts)
	req.Header.Set(headerNonce, nonceB64)
	resp, err := s.dataClient.Do(req)
	if err != nil {
		return
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	_ = resp.Body.Close()
}

// CheckHealth queries unauthenticated GET /health (returns protocol version and pairing state only).
func (s *Service) CheckHealth(peer string) (HealthResponse, error) {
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

// PingPeer sends an authenticated GET /sync/ping to verify connectivity with a paired peer.
func (s *Service) PingPeer(peer TrustedPeer) (PingResponse, error) {
	target := NormalizePeerAddr(peer.Addr, DefaultPort)
	if target == "" {
		return PingResponse{}, errors.New("empty peer address")
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(peer.KeyBase64))
	if err != nil || len(key) != aes256KeySize {
		return PingResponse{}, ErrUnauthorized
	}
	nonce, err := randomBytes(gcmNonceSize)
	if err != nil {
		return PingResponse{}, err
	}
	nonceB64 := base64.StdEncoding.EncodeToString(nonce)
	ts := strconv.FormatInt(s.now().UnixMilli(), 10)
	s.mu.RLock()
	selfID := s.cfg.DeviceID
	s.mu.RUnlock()

	path := "/sync/ping"
	req, err := http.NewRequest(http.MethodGet, "http://"+target+path, nil)
	if err != nil {
		return PingResponse{}, err
	}
	req.Header.Set(headerVersion, "2")
	req.Header.Set(headerDeviceID, selfID)
	req.Header.Set(headerTimestamp, ts)
	req.Header.Set(headerNonce, nonceB64)
	req.Header.Set(headerSignature, computeRequestSig(key, http.MethodGet, path, selfID, ts, nonceB64))

	resp, err := s.client.Do(req)
	if err != nil {
		return PingResponse{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return PingResponse{}, ErrUnauthorized
	}
	if resp.StatusCode != http.StatusOK {
		return PingResponse{}, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	var out PingResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&out); err != nil {
		return PingResponse{}, err
	}
	respTS := strings.TrimSpace(resp.Header.Get(headerTimestamp))
	respSig := strings.TrimSpace(resp.Header.Get(headerSignature))
	if respTS == "" || respSig == "" || !isTimestampWithinWindow(respTS, s.now()) {
		return PingResponse{}, ErrUnauthorized
	}
	expectedSig := computePingRespSig(key, out.DeviceID, nonceB64, respTS, out.LatestSeq)
	if !hmac.Equal([]byte(respSig), []byte(expectedSig)) {
		return PingResponse{}, ErrUnauthorized
	}
	return out, nil
}

// FetchSince retrieves up to limit locally-originated items from peer with seq > afterSeq.
func (s *Service) FetchSince(peer TrustedPeer, afterSeq int64, limit int) ([]Payload, error) {
	target := NormalizePeerAddr(peer.Addr, DefaultPort)
	if target == "" {
		return nil, errors.New("empty peer address")
	}
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(peer.KeyBase64))
	if err != nil || len(key) != aes256KeySize {
		return nil, ErrUnauthorized
	}
	if limit <= 0 {
		limit = 20
	}
	nonce, err := randomBytes(gcmNonceSize)
	if err != nil {
		return nil, err
	}
	nonceB64 := base64.StdEncoding.EncodeToString(nonce)
	ts := strconv.FormatInt(s.now().UnixMilli(), 10)
	s.mu.RLock()
	selfID := s.cfg.DeviceID
	s.mu.RUnlock()

	path := fmt.Sprintf("/sync/since?after=%d&limit=%d", afterSeq, limit)
	req, err := http.NewRequest(http.MethodGet, "http://"+target+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(headerVersion, "2")
	req.Header.Set(headerDeviceID, selfID)
	req.Header.Set(headerTimestamp, ts)
	req.Header.Set(headerNonce, nonceB64)
	req.Header.Set(headerSignature, computeRequestSig(key, http.MethodGet, path, selfID, ts, nonceB64))

	resp, err := s.dataClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, ErrUnauthorized
	}
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d", resp.StatusCode)
	}
	respNonceB64 := resp.Header.Get(headerNonce)
	respTS := resp.Header.Get(headerTimestamp)
	respNonce, err := base64.StdEncoding.DecodeString(respNonceB64)
	if err != nil || len(respNonce) != gcmNonceSize || !isTimestampWithinWindow(respTS, s.now()) {
		return nil, ErrUnauthorized
	}
	ct, err := io.ReadAll(io.LimitReader(resp.Body, maxPayloadBytes+1024))
	if err != nil {
		return nil, err
	}
	plain, err := decryptAESGCM(key, respNonce, ct, buildSinceAAD(peer.DeviceID, respTS, respNonceB64))
	if err != nil {
		return nil, ErrUnauthorized
	}
	return decodePayloadBatchBinary(plain)
}

func (s *Service) handleHealth(w http.ResponseWriter, r *http.Request) {
	if !isRemoteAddrAllowed(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	_, _, pairing := s.PairingStatus()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(HealthResponse{
		Protocol: protocolVersion,
		Pairing:  pairing,
	})
}

func (s *Service) handlePair(w http.ResponseWriter, r *http.Request) {
	if !isRemoteAddrAllowed(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req pairRequest
	if err := json.NewDecoder(io.LimitReader(r.Body, 8192)).Decode(&req); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	cPubBytes, err := base64.StdEncoding.DecodeString(req.PubKey)
	if err != nil {
		http.Error(w, "invalid public key", http.StatusBadRequest)
		return
	}
	cNonce, err := base64.StdEncoding.DecodeString(req.Nonce)
	if err != nil || len(cNonce) < 16 {
		http.Error(w, "invalid nonce", http.StatusBadRequest)
		return
	}
	cProof, err := base64.StdEncoding.DecodeString(req.Proof)
	if err != nil {
		http.Error(w, "invalid proof", http.StatusBadRequest)
		return
	}
	cPub, err := ecdh.X25519().NewPublicKey(cPubBytes)
	if err != nil {
		http.Error(w, "invalid public key", http.StatusBadRequest)
		return
	}

	now := s.now()
	s.mu.Lock()
	pw := s.pairing
	if pw == nil || !now.Before(pw.expiresAt) {
		s.pairing = nil
		s.mu.Unlock()
		http.Error(w, "pairing closed", http.StatusForbidden)
		return
	}
	selfID := s.cfg.DeviceID
	selfName := s.cfg.DeviceName
	onPaired := s.cfg.OnPaired
	if req.DeviceID == "" || req.DeviceID == selfID {
		s.mu.Unlock()
		http.Error(w, "invalid device id", http.StatusBadRequest)
		return
	}
	code := pw.code
	expected := computePairProof(code, "pair-req", cPubBytes, req.DeviceID, cNonce)
	if !hmac.Equal(cProof, expected) {
		pw.failures++
		if pw.failures >= maxPairingFailures {
			s.pairing = nil
		}
		s.mu.Unlock()
		http.Error(w, "invalid pairing code", http.StatusUnauthorized)
		return
	}
	// Atomically consume the one-time pairing window inside the lock so concurrent requests cannot reuse it.
	s.pairing = nil
	s.mu.Unlock()
	hPriv, err := newX25519Key()
	if err != nil {
		http.Error(w, "key error", http.StatusInternalServerError)
		return
	}
	hPub := hPriv.PublicKey().Bytes()
	hNonce, err := randomBytes(16)
	if err != nil {
		http.Error(w, "nonce error", http.StatusInternalServerError)
		return
	}
	shared, err := hPriv.ECDH(cPub)
	if err != nil {
		http.Error(w, "ecdh error", http.StatusBadRequest)
		return
	}
	key, err := derivePairKey(shared, cNonce, hNonce, code)
	if err != nil {
		http.Error(w, "kdf error", http.StatusInternalServerError)
		return
	}

	remoteHost, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		remoteHost = r.RemoteAddr
	}
	peerPort := req.ListenPort
	if peerPort <= 0 || peerPort > 65535 {
		peerPort = DefaultPort
	}
	peerAddr := net.JoinHostPort(strings.Trim(remoteHost, "[]"), strconv.Itoa(peerPort))
	peer := TrustedPeer{
		DeviceID:   req.DeviceID,
		DeviceName: req.DeviceName,
		Addr:       peerAddr,
		KeyBase64:  base64.StdEncoding.EncodeToString(key),
		LastSeen:   now.UnixMilli(),
	}

	s.mu.Lock()
	s.trusted[peer.DeviceID] = peer
	s.keys[peer.DeviceID] = key
	s.mu.Unlock()

	if onPaired != nil {
		onPaired(peer)
	}

	respProof := computePairProof(code, "pair-resp", hPub, selfID, hNonce, cNonce)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(pairResponse{
		DeviceID:   selfID,
		DeviceName: selfName,
		PubKey:     base64.StdEncoding.EncodeToString(hPub),
		Nonce:      base64.StdEncoding.EncodeToString(hNonce),
		Proof:      base64.StdEncoding.EncodeToString(respProof),
	})
}

func (s *Service) authenticateHMACRequest(r *http.Request) (senderID string, key []byte, ok bool) {
	senderID = strings.TrimSpace(r.Header.Get(headerDeviceID))
	ts := strings.TrimSpace(r.Header.Get(headerTimestamp))
	nonce := strings.TrimSpace(r.Header.Get(headerNonce))
	sig := strings.TrimSpace(r.Header.Get(headerSignature))
	if senderID == "" || ts == "" || nonce == "" || sig == "" {
		return "", nil, false
	}
	now := s.now()
	if !isTimestampWithinWindow(ts, now) {
		return "", nil, false
	}
	s.mu.RLock()
	k := s.keys[senderID]
	s.mu.RUnlock()
	if len(k) != aes256KeySize {
		return "", nil, false
	}
	expected := computeRequestSig(k, r.Method, r.URL.RequestURI(), senderID, ts, nonce)
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		return "", nil, false
	}
	if !s.nonces.checkAndMark(senderID, nonce, now) {
		return "", nil, false
	}
	return senderID, k, true
}

func (s *Service) handlePing(w http.ResponseWriter, r *http.Request) {
	if !isRemoteAddrAllowed(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	senderID, key, ok := s.authenticateHMACRequest(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	reqNonce := strings.TrimSpace(r.Header.Get(headerNonce))
	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	var latestSeq int64
	if cfg.OnLatestSeq != nil {
		latestSeq = cfg.OnLatestSeq()
	}
	now := s.now()
	if cfg.OnPeerSeen != nil {
		cfg.OnPeerSeen(senderID, "", now.UnixMilli())
	}
	respTS := strconv.FormatInt(now.UnixMilli(), 10)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set(headerVersion, "2")
	w.Header().Set(headerTimestamp, respTS)
	w.Header().Set(headerSignature, computePingRespSig(key, cfg.DeviceID, reqNonce, respTS, latestSeq))
	_ = json.NewEncoder(w).Encode(PingResponse{
		DeviceID:   cfg.DeviceID,
		DeviceName: cfg.DeviceName,
		Protocol:   protocolVersion,
		LatestSeq:  latestSeq,
	})
}

func (s *Service) handlePush(w http.ResponseWriter, r *http.Request) {
	if !isRemoteAddrAllowed(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	senderID := strings.TrimSpace(r.Header.Get(headerDeviceID))
	ts := strings.TrimSpace(r.Header.Get(headerTimestamp))
	nonceB64 := strings.TrimSpace(r.Header.Get(headerNonce))
	if senderID == "" || ts == "" || nonceB64 == "" {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	now := s.now()
	if !isTimestampWithinWindow(ts, now) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	nonce, err := base64.StdEncoding.DecodeString(nonceB64)
	if err != nil || len(nonce) != gcmNonceSize {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	s.mu.RLock()
	cfg := s.cfg
	key := s.keys[senderID]
	s.mu.RUnlock()
	if len(key) != aes256KeySize {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	ct, err := io.ReadAll(io.LimitReader(r.Body, maxPayloadBytes+1024))
	if err != nil || len(ct) == 0 {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	plain, err := decryptAESGCM(key, nonce, ct, buildPushAAD(senderID, ts, nonceB64))
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !s.nonces.checkAndMark(senderID, nonceB64, now) {
		http.Error(w, "replayed request", http.StatusUnauthorized)
		return
	}

	p, err := decodePayloadBinary(plain)
	if err != nil {
		http.Error(w, "invalid payload", http.StatusBadRequest)
		return
	}
	if p.OriginDeviceID == "" || p.OriginDeviceID == cfg.DeviceID || p.OriginDeviceID != senderID {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if cfg.OnPeerSeen != nil {
		cfg.OnPeerSeen(senderID, "", now.UnixMilli())
	}
	if cfg.OnReceive != nil {
		cfg.OnReceive(p)
	}
	w.WriteHeader(http.StatusOK)
}

func (s *Service) handleSince(w http.ResponseWriter, r *http.Request) {
	if !isRemoteAddrAllowed(r.RemoteAddr) {
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	senderID, key, ok := s.authenticateHMACRequest(r)
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	afterSeq, _ := strconv.ParseInt(r.URL.Query().Get("after"), 10, 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}

	s.mu.RLock()
	cfg := s.cfg
	s.mu.RUnlock()

	if cfg.OnPeerSeen != nil {
		cfg.OnPeerSeen(senderID, "", s.now().UnixMilli())
	}
	if cfg.OnListSince == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	items := cfg.OnListSince(afterSeq, limit)
	if len(items) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	for i := range items {
		if items[i].OriginDeviceID == "" {
			items[i].OriginDeviceID = cfg.DeviceID
		}
		if items[i].OriginName == "" {
			items[i].OriginName = cfg.DeviceName
		}
	}
	plainBatch, err := encodePayloadBatchBinary(items)
	if err != nil {
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
	respNonce, err := randomBytes(gcmNonceSize)
	if err != nil {
		http.Error(w, "nonce error", http.StatusInternalServerError)
		return
	}
	respNonceB64 := base64.StdEncoding.EncodeToString(respNonce)
	respTS := strconv.FormatInt(s.now().UnixMilli(), 10)
	ct, err := encryptAESGCM(key, respNonce, plainBatch, buildSinceAAD(cfg.DeviceID, respTS, respNonceB64))
	if err != nil {
		http.Error(w, "encrypt error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set(headerVersion, "2")
	w.Header().Set(headerTimestamp, respTS)
	w.Header().Set(headerNonce, respNonceB64)
	_, _ = w.Write(ct)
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
