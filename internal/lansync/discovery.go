package lansync

import (
	"encoding/json"
	"fmt"
	"net"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultDiscoveryPort is the default UDP port for event-driven LAN peer discovery.
	DefaultDiscoveryPort = 19848

	discoveryMaxPacketBytes = 1024
	discoveryCatchUpLimit   = 20
	discoveryPeerTTL        = 5 * time.Minute
	discoveryMaxPeers       = 64
)

// DiscoveredPeer describes a peer observed via LAN UDP discovery.
type DiscoveredPeer struct {
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	Addr       string `json:"addr"`
	Pairing    bool   `json:"pairing"`
	LastSeen   int64  `json:"last_seen"`
}

type discoveryPacket struct {
	Type       string `json:"type"` // "probe" | "announce"
	Protocol   string `json:"protocol"`
	DeviceID   string `json:"device_id"`
	DeviceName string `json:"device_name"`
	Port       int    `json:"port"`
	Pairing    bool   `json:"pairing"`
}

func (s *Service) startDiscoveryLocked() {
	if s.cfg.DiscoveryPort < 0 {
		return
	}
	bindAddr := strings.TrimSpace(s.cfg.DiscoveryBindAddr)
	if bindAddr == "" {
		port := s.cfg.DiscoveryPort
		if port == 0 {
			port = DefaultDiscoveryPort
		}
		bindAddr = fmt.Sprintf("0.0.0.0:%d", port)
	}
	udpAddr, err := net.ResolveUDPAddr("udp4", bindAddr)
	if err != nil {
		return
	}
	conn, err := net.ListenUDP("udp4", udpAddr)
	if err != nil {
		// Port busy or UDP unavailable: gracefully degrade to manual/known peers without failing TCP sync.
		return
	}
	s.udpConn = conn
	go s.discoveryReadLoop(conn)
}

func (s *Service) stopDiscoveryLocked() {
	if s.udpConn != nil {
		_ = s.udpConn.Close()
		s.udpConn = nil
	}
}

// DiscoveryAddr returns the bound UDP discovery address, or empty string if discovery is inactive.
func (s *Service) DiscoveryAddr() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.udpConn == nil {
		return ""
	}
	return s.udpConn.LocalAddr().String()
}

// DiscoveredPeers returns recently discovered LAN peers sorted by LastSeen descending.
func (s *Service) DiscoveredPeers() []DiscoveredPeer {
	cutoff := s.now().Add(-discoveryPeerTTL).UnixMilli()
	s.mu.RLock()
	out := make([]DiscoveredPeer, 0, len(s.discovered))
	for _, p := range s.discovered {
		if p.LastSeen >= cutoff {
			out = append(out, p)
		}
	}
	s.mu.RUnlock()
	sort.Slice(out, func(i, j int) bool {
		if out[i].LastSeen != out[j].LastSeen {
			return out[i].LastSeen > out[j].LastSeen
		}
		return out[i].DeviceID < out[j].DeviceID
	})
	return out
}

// TriggerDiscovery sends a single one-shot UDP probe broadcast (event-driven, no polling).
func (s *Service) TriggerDiscovery() {
	s.sendDiscoveryBroadcast("probe")
}

// AnnounceOnline sends a single one-shot UDP announce broadcast (event-driven, no polling).
func (s *Service) AnnounceOnline() {
	s.sendDiscoveryBroadcast("announce")
}

func (s *Service) buildDiscoveryPacket(kind string) ([]byte, bool) {
	_, _, pairing := s.PairingStatus()
	port := s.ListenPort()
	s.mu.RLock()
	running := s.running
	selfID := s.cfg.DeviceID
	selfName := s.cfg.DeviceName
	s.mu.RUnlock()
	if !running || selfID == "" {
		return nil, false
	}
	// Do not expose hostname on unauthenticated broadcasts unless actively pairing.
	pubName := ""
	if pairing {
		pubName = selfName
	}
	b, err := json.Marshal(discoveryPacket{
		Type:       kind,
		Protocol:   protocolVersion,
		DeviceID:   selfID,
		DeviceName: pubName,
		Port:       port,
		Pairing:    pairing,
	})
	if err != nil {
		return nil, false
	}
	return b, true
}

func (s *Service) sendDiscoveryBroadcast(kind string) {
	data, ok := s.buildDiscoveryPacket(kind)
	if !ok {
		return
	}
	s.mu.RLock()
	conn := s.udpConn
	customTargets := append([]string(nil), s.cfg.DiscoveryTargets...)
	port := s.cfg.DiscoveryPort
	s.mu.RUnlock()
	if conn == nil {
		return
	}
	if port <= 0 {
		port = DefaultDiscoveryPort
	}

	var targets []string
	if len(customTargets) > 0 {
		targets = customTargets
	} else {
		targets = localBroadcastAddrs(port)
	}
	for _, t := range targets {
		addr, err := net.ResolveUDPAddr("udp4", t)
		if err != nil {
			continue
		}
		_, _ = conn.WriteToUDP(data, addr)
	}
}

func (s *Service) discoveryReadLoop(conn *net.UDPConn) {
	buf := make([]byte, discoveryMaxPacketBytes)
	for {
		n, from, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if n <= 0 || from == nil || !IsPrivateOrLocalIP(from.IP) {
			continue
		}
		pktCopy := make([]byte, n)
		copy(pktCopy, buf[:n])
		s.handleDiscoveryPacket(conn, pktCopy, from)
	}
}

func (s *Service) handleDiscoveryPacket(conn *net.UDPConn, raw []byte, from *net.UDPAddr) {
	var pkt discoveryPacket
	if err := json.Unmarshal(raw, &pkt); err != nil {
		return
	}
	if pkt.Protocol != protocolVersion || pkt.DeviceID == "" || pkt.Port <= 0 || pkt.Port > 65535 {
		return
	}
	s.mu.RLock()
	selfID := s.cfg.DeviceID
	_, isTrusted := s.trusted[pkt.DeviceID]
	onDiscovered := s.cfg.OnDiscovered
	s.mu.RUnlock()
	if pkt.DeviceID == selfID {
		return
	}

	peerAddr := net.JoinHostPort(from.IP.String(), strconv.Itoa(pkt.Port))
	nowMs := s.now().UnixMilli()
	dp := DiscoveredPeer{
		DeviceID:   pkt.DeviceID,
		DeviceName: strings.TrimSpace(pkt.DeviceName),
		Addr:       peerAddr,
		Pairing:    pkt.Pairing,
		LastSeen:   nowMs,
	}

	cutoff := s.now().Add(-discoveryPeerTTL).UnixMilli()
	s.mu.Lock()
	if existing, ok := s.discovered[dp.DeviceID]; ok && dp.DeviceName == "" {
		dp.DeviceName = existing.DeviceName
	}
	if tp, ok := s.trusted[dp.DeviceID]; ok && dp.DeviceName == "" {
		dp.DeviceName = tp.DeviceName
	}
	if len(s.discovered) >= discoveryMaxPeers {
		for id, cur := range s.discovered {
			if cur.LastSeen < cutoff {
				delete(s.discovered, id)
			}
		}
		if len(s.discovered) >= discoveryMaxPeers {
			var oldestID string
			var oldestSeen int64
			for id, cur := range s.discovered {
				if oldestID == "" || cur.LastSeen < oldestSeen {
					oldestID = id
					oldestSeen = cur.LastSeen
				}
			}
			if oldestID != "" {
				delete(s.discovered, oldestID)
			}
		}
	}
	s.discovered[dp.DeviceID] = dp
	s.mu.Unlock()

	if onDiscovered != nil {
		onDiscovered(dp)
	}

	switch pkt.Type {
	case "probe":
		if reply, ok := s.buildDiscoveryPacket("announce"); ok {
			_, _ = conn.WriteToUDP(reply, from)
		}
	case "announce":
		if isTrusted {
			go s.verifyAndCatchUpPeer(dp.DeviceID, peerAddr)
		}
	}
}

// CatchUpAllPeers performs a single event-driven incremental catch-up against all trusted peers.
func (s *Service) CatchUpAllPeers() {
	peers := s.TrustedPeers()
	for _, peer := range peers {
		if peer.Addr == "" {
			continue
		}
		p := peer
		go s.verifyAndCatchUpPeer(p.DeviceID, p.Addr)
	}
}

// verifyAndCatchUpPeer authenticates candidateAddr via HMAC /sync/ping before updating a trusted
// peer's IP (preventing UDP IP spoofing) and pulls missed items via /sync/since if LatestSeq advanced.
func (s *Service) verifyAndCatchUpPeer(deviceID, candidateAddr string) {
	s.catchUpMu.Lock()
	if s.catchingUp[deviceID] {
		s.catchUpMu.Unlock()
		return
	}
	s.catchingUp[deviceID] = true
	s.catchUpMu.Unlock()
	defer func() {
		s.catchUpMu.Lock()
		delete(s.catchingUp, deviceID)
		s.catchUpMu.Unlock()
	}()

	s.mu.RLock()
	peer, ok := s.trusted[deviceID]
	onPeerSeen := s.cfg.OnPeerSeen
	onCatchUp := s.cfg.OnCatchUpReceive
	s.mu.RUnlock()
	if !ok {
		return
	}

	probePeer := peer
	if candidateAddr != "" {
		probePeer.Addr = NormalizePeerAddr(candidateAddr, DefaultPort)
	}
	if probePeer.Addr == "" {
		return
	}

	pingRes, err := s.PingPeer(probePeer)
	if err != nil || pingRes.DeviceID != deviceID {
		return
	}

	nowMs := s.now().UnixMilli()
	s.mu.Lock()
	if cur, exists := s.trusted[deviceID]; exists {
		cur.Addr = probePeer.Addr
		cur.LastSeen = nowMs
		if pingRes.DeviceName != "" {
			cur.DeviceName = pingRes.DeviceName
		}
		s.trusted[deviceID] = cur
		probePeer = cur
	}
	s.mu.Unlock()

	if onPeerSeen != nil {
		onPeerSeen(deviceID, probePeer.Addr, nowMs)
	}

	if pingRes.LatestSeq <= probePeer.LastSeq {
		return
	}
	items, err := s.FetchSince(probePeer, probePeer.LastSeq, discoveryCatchUpLimit)
	if err != nil || len(items) == 0 {
		return
	}
	var maxSeq int64 = probePeer.LastSeq
	for _, it := range items {
		if it.Seq > maxSeq {
			maxSeq = it.Seq
		}
		if onCatchUp != nil {
			onCatchUp(it)
		}
	}
	if maxSeq > probePeer.LastSeq {
		s.mu.Lock()
		if cur, exists := s.trusted[deviceID]; exists && maxSeq > cur.LastSeq {
			cur.LastSeq = maxSeq
			s.trusted[deviceID] = cur
		}
		s.mu.Unlock()
	}
}

func localBroadcastAddrs(port int) []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(ip string) {
		addr := net.JoinHostPort(ip, strconv.Itoa(port))
		if _, ok := seen[addr]; !ok {
			seen[addr] = struct{}{}
			out = append(out, addr)
		}
	}
	ifaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range ifaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 || iface.Flags&net.FlagBroadcast == 0 {
				continue
			}
			if isVirtualInterfaceName(iface.Name) {
				continue
			}
			addrs, err := iface.Addrs()
			if err != nil {
				continue
			}
			for _, a := range addrs {
				ipNet, ok := a.(*net.IPNet)
				if !ok {
					continue
				}
				ip4 := ipNet.IP.To4()
				if ip4 == nil || !ip4.IsPrivate() || len(ipNet.Mask) != 4 {
					continue
				}
				bcast := make(net.IP, 4)
				for i := 0; i < 4; i++ {
					bcast[i] = ip4[i] | ^ipNet.Mask[i]
				}
				add(bcast.String())
			}
		}
	}
	add("255.255.255.255")
	return out
}
