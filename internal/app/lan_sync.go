package app

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"log"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"mytiez/internal/lansync"
	"mytiez/internal/store"
	"mytiez/locales"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

type recentHashEntry struct {
	hash  string
	until time.Time
}

const (
	lanSyncRecentHashLimit = 32
	lanSyncRecentHashTTL   = 5 * time.Second
)

type lanSyncRuntimeOpts struct {
	deduplicate bool
	maxHistory  int
	syncImages  bool
}

type lanSyncState struct {
	svc           *lansync.Service
	portBuf       string
	portLoaded    bool
	pairAddrBuf   string
	pairCodeBuf   string
	pairingBusy   bool
	testingPeerID string
	lastAutoScan  time.Time
	localIPs      []string
	localIPsAt    time.Time

	mu           sync.Mutex
	recentRemote []recentHashEntry
	opts         lanSyncRuntimeOpts
}

func (a *clipApp) refreshLanSyncRuntimeOpts() {
	a.lanSync.mu.Lock()
	a.lanSync.opts = lanSyncRuntimeOpts{
		deduplicate: a.settings.Deduplicate,
		maxHistory:  a.settings.MaxHistory,
		syncImages:  a.settings.LanSyncImages,
	}
	a.lanSync.mu.Unlock()
}

func (s *lanSyncState) runtimeOpts() lanSyncRuntimeOpts {
	s.mu.Lock()
	opts := s.opts
	s.mu.Unlock()
	return opts
}

func (s *lanSyncState) markReceived(h string) {
	if h == "" {
		return
	}
	now := time.Now()
	until := now.Add(lanSyncRecentHashTTL)
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.recentRemote[:0]
	for _, e := range s.recentRemote {
		if now.Before(e.until) && e.hash != h {
			kept = append(kept, e)
		}
	}
	kept = append(kept, recentHashEntry{hash: h, until: until})
	if len(kept) > lanSyncRecentHashLimit {
		kept = kept[len(kept)-lanSyncRecentHashLimit:]
	}
	s.recentRemote = kept
}

func (s *lanSyncState) wasRecentlyReceived(h string) bool {
	if h == "" {
		return false
	}
	now := time.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, e := range s.recentRemote {
		if e.hash == h && now.Before(e.until) {
			return true
		}
	}
	return false
}

func storePeersToService(in []store.LanTrustedPeer) []lansync.TrustedPeer {
	if len(in) == 0 {
		return nil
	}
	out := make([]lansync.TrustedPeer, len(in))
	for i, p := range in {
		out[i] = lansync.TrustedPeer{
			DeviceID:   p.DeviceID,
			DeviceName: p.DeviceName,
			Addr:       p.Addr,
			KeyBase64:  p.KeyBase64,
			LastSeen:   p.LastSeen,
			LastSeq:    p.LastSeq,
		}
	}
	return out
}

func (a *clipApp) lanSyncConfig() lansync.Config {
	port := a.settings.LanSyncPort
	if port <= 0 || port > 65535 {
		port = lansync.DefaultPort
	}
	return lansync.Config{
		Port:             port,
		DeviceID:         a.settings.LanSyncDeviceID,
		TrustedPeers:     storePeersToService(a.settings.LanSyncTrustedPeers),
		OnReceive:        a.onLanSyncReceive,
		OnCatchUpReceive: a.onLanSyncCatchUpReceive,
		OnPaired:         a.onLanSyncPaired,
		OnPeerSeen:       a.onLanSyncPeerSeen,
		OnDiscovered:     a.onLanSyncDiscovered,
		OnListSince:      a.onLanSyncListSince,
		OnLatestSeq:      a.onLanSyncLatestSeq,
	}
}

func (a *clipApp) initLanSync() {
	if a.lanSync.svc == nil {
		a.lanSync.svc = lansync.NewService(a.lanSyncConfig())
	}
	a.syncLanSyncConfig()
}

func (a *clipApp) syncLanSyncConfig() {
	if a.lanSync.svc == nil {
		a.lanSync.svc = lansync.NewService(a.lanSyncConfig())
	} else if err := a.lanSync.svc.UpdateConfig(a.lanSyncConfig()); err != nil {
		log.Printf("lan sync update config: %v", err)
		a.setStatus(locales.SettingsLanSyncStartErr(err.Error()))
		return
	}
	if a.settings.LanSyncEnabled {
		if err := a.lanSync.svc.Start(); err != nil {
			log.Printf("lan sync start: %v", err)
			a.settings.LanSyncEnabled = false
			a.persistSettings()
			a.setStatus(locales.SettingsLanSyncStartErr(err.Error()))
		}
		return
	}
	a.lanSync.svc.Stop()
}

func (a *clipApp) stopLanSync() {
	if a.lanSync.svc != nil {
		a.lanSync.svc.Stop()
	}
}

func (a *clipApp) upsertTrustedPeer(peer lansync.TrustedPeer) {
	sp := store.LanTrustedPeer{
		DeviceID:   peer.DeviceID,
		DeviceName: peer.DeviceName,
		Addr:       peer.Addr,
		KeyBase64:  peer.KeyBase64,
		LastSeen:   peer.LastSeen,
		LastSeq:    peer.LastSeq,
	}
	idx := slices.IndexFunc(a.settings.LanSyncTrustedPeers, func(p store.LanTrustedPeer) bool {
		return p.DeviceID == sp.DeviceID
	})
	if idx >= 0 {
		if sp.LastSeq == 0 {
			sp.LastSeq = a.settings.LanSyncTrustedPeers[idx].LastSeq
		}
		a.settings.LanSyncTrustedPeers[idx] = sp
	} else {
		a.settings.LanSyncTrustedPeers = append(a.settings.LanSyncTrustedPeers, sp)
	}
	if a.lanSync.svc != nil {
		a.lanSync.svc.UpsertTrustedPeer(peer)
	}
	a.persistSettings()
}

func (a *clipApp) removeTrustedPeer(deviceID string) {
	a.settings.LanSyncTrustedPeers = slices.DeleteFunc(a.settings.LanSyncTrustedPeers, func(p store.LanTrustedPeer) bool {
		return p.DeviceID == deviceID
	})
	if a.lanSync.svc != nil {
		a.lanSync.svc.RemoveTrustedPeer(deviceID)
	}
	a.persistSettings()
}

func (a *clipApp) updatePeerProgress(deviceID, addr string, lastSeen, seq int64) {
	idx := slices.IndexFunc(a.settings.LanSyncTrustedPeers, func(p store.LanTrustedPeer) bool {
		return p.DeviceID == deviceID
	})
	if idx < 0 {
		return
	}
	changed := false
	p := a.settings.LanSyncTrustedPeers[idx]
	if addr != "" && addr != p.Addr {
		p.Addr = addr
		changed = true
	}
	if lastSeen > p.LastSeen {
		p.LastSeen = lastSeen
		changed = true
	}
	if seq > p.LastSeq {
		p.LastSeq = seq
		changed = true
	}
	if !changed {
		return
	}
	a.settings.LanSyncTrustedPeers[idx] = p
	if a.lanSync.svc != nil {
		a.lanSync.svc.UpsertTrustedPeer(lansync.TrustedPeer{
			DeviceID:   p.DeviceID,
			DeviceName: p.DeviceName,
			Addr:       p.Addr,
			KeyBase64:  p.KeyBase64,
			LastSeen:   p.LastSeen,
			LastSeq:    p.LastSeq,
		})
	}
	a.schedulePersistSettings()
}

func (a *clipApp) onLanSyncPaired(peer lansync.TrustedPeer) {
	apply := func() {
		a.upsertTrustedPeer(peer)
		a.setStatus(locales.SettingsLanSyncPairOK(peer.DeviceName))
	}
	if a.panel != nil {
		a.panel.Update(apply)
	} else {
		apply()
	}
}

func (a *clipApp) onLanSyncPeerSeen(deviceID, addr string, lastSeen int64) {
	apply := func() {
		a.updatePeerProgress(deviceID, addr, lastSeen, 0)
	}
	if a.panel != nil {
		a.panel.Update(apply)
	} else {
		apply()
	}
}

func (a *clipApp) onLanSyncLatestSeq() int64 {
	if a.store == nil {
		return 0
	}
	id, err := a.store.LatestLocalID()
	if err != nil {
		return 0
	}
	return id
}

func (a *clipApp) onLanSyncListSince(afterSeq int64, limit int) []lansync.Payload {
	if a.store == nil {
		return nil
	}
	items, err := a.store.ListLocalSinceID(afterSeq, limit)
	if err != nil || len(items) == 0 {
		return nil
	}
	syncImages := a.lanSync.runtimeOpts().syncImages
	out := make([]lansync.Payload, 0, len(items))
	for _, it := range items {
		p, ok := buildLanSyncPayload(it, syncImages)
		if !ok {
			continue
		}
		out = append(out, p)
	}
	return out
}

func buildLanSyncPayload(item store.ClipItem, syncImages bool) (lansync.Payload, bool) {
	switch item.Kind {
	case store.KindText, store.KindRichText, store.KindURL, store.KindCode:
		normText := lansync.NormalizeText(item.Text)
		if strings.TrimSpace(normText) == "" {
			return lansync.Payload{}, false
		}
		return lansync.Payload{
			Seq:         item.ID,
			Kind:        string(item.Kind),
			Content:     normText,
			HTMLContent: lansync.NormalizeText(item.HTML),
			CreatedAt:   item.CreatedAt.UnixMilli(),
		}, true
	case store.KindImage:
		if !syncImages || item.ImagePath == "" {
			return lansync.Payload{}, false
		}
		raw, err := os.ReadFile(item.ImagePath)
		if err != nil || len(raw) == 0 {
			return lansync.Payload{}, false
		}
		return lansync.Payload{
			Seq:        item.ID,
			Kind:       string(store.KindImage),
			ImageBytes: raw,
			CreatedAt:  item.CreatedAt.UnixMilli(),
		}, true
	default:
		return lansync.Payload{}, false
	}
}

func (a *clipApp) pushItemToLanSync(id int64) {
	a.pushItemToLanSyncWithMode(id, false)
}

func (a *clipApp) pushHistoryItemToLanSync(id int64) {
	a.pushItemToLanSyncWithMode(id, true)
}

func (a *clipApp) pushItemToLanSyncWithMode(id int64, fromHistory bool) {
	if !a.settings.LanSyncEnabled || a.clipWatch.paused || a.lanSync.svc == nil || a.store == nil || id <= 0 {
		return
	}
	item, err := a.store.GetByID(id)
	if err != nil {
		return
	}
	if !fromHistory {
		if item.OriginDeviceID != "" {
			return
		}
		if a.lanSync.wasRecentlyReceived(item.Hash) {
			return
		}
		if item.Kind != store.KindImage && a.lanSync.wasRecentlyReceived(store.TextContentHash(lansync.NormalizeText(item.Text), lansync.NormalizeText(item.HTML))) {
			return
		}
	}
	payload, ok := buildLanSyncPayload(item, a.settings.LanSyncImages)
	if !ok {
		return
	}
	if err := a.lanSync.svc.Push(payload); errors.Is(err, lansync.ErrPayloadTooLarge) {
		a.setStatus(locales.SettingsLanSyncOversize())
	}
}

func (a *clipApp) onLanSyncReceive(p lansync.Payload) {
	a.handleLanSyncPayload(p, true)
}

func (a *clipApp) onLanSyncCatchUpReceive(p lansync.Payload) {
	// Catch-up sync only persists to history and never overwrites the local system clipboard.
	a.handleLanSyncPayload(p, false)
}

func (a *clipApp) onLanSyncDiscovered(_ lansync.DiscoveredPeer) {
	if a.panel == nil {
		return
	}
	a.panel.Update(func() {
		if a.panel.IsVisible() && a.showSettings {
			a.panel.Invalidate()
		}
	})
}

func (a *clipApp) refreshLanSyncDiscovery() {
	if a.lanSync.svc == nil || !a.lanSync.svc.Running() {
		return
	}
	go func() {
		a.lanSync.svc.TriggerDiscovery()
		a.lanSync.svc.CatchUpAllPeers()
	}()
}

func (a *clipApp) handleLanSyncPayload(p lansync.Payload, allowWriteClipboard bool) {
	if a.store == nil {
		return
	}
	rtOpts := a.lanSync.runtimeOpts()
	opts := store.SaveOptions{
		Deduplicate:      rtOpts.deduplicate,
		MaxHistory:       rtOpts.maxHistory,
		SourceApp:        p.OriginName,
		OriginDeviceID:   p.OriginDeviceID,
		OriginDeviceName: p.OriginName,
	}
	var item store.ClipItem
	var err error

	switch store.ClipKind(p.Kind) {
	case store.KindImage:
		if !rtOpts.syncImages {
			return
		}
		raw := p.ImageBytes
		if len(raw) == 0 && p.ImageBase64 != "" {
			raw, _ = base64.StdEncoding.DecodeString(p.ImageBase64)
		}
		if len(raw) == 0 {
			return
		}
		sum := sha256.Sum256(raw)
		a.lanSync.markReceived(hex.EncodeToString(sum[:]))
		item, err = a.store.SaveImage(raw, opts)
	default:
		normText := lansync.NormalizeText(p.Content)
		normHTML := lansync.NormalizeText(p.HTMLContent)
		if strings.TrimSpace(normText) == "" {
			return
		}
		opts.HTML = normHTML
		a.lanSync.markReceived(store.TextContentHash(normText, normHTML))
		item, err = a.store.SaveText(normText, opts)
	}
	if err != nil {
		log.Printf("lan sync save received item: %v", err)
		return
	}
	a.lanSync.markReceived(item.Hash)

	applyReceived := func() {
		if p.OriginDeviceID != "" {
			a.updatePeerProgress(p.OriginDeviceID, "", time.Now().UnixMilli(), p.Seq)
		}
		shouldWriteClip := allowWriteClipboard && a.settings.LanSyncWriteClip && !a.clipWatch.paused
		if shouldWriteClip {
			a.clipWatch.markSelfCopyHash(item.Hash)
			if mygo.App.IsReady() || writeClipItemFn != nil {
				if err := writeClipItemFn(item, false); err != nil {
					log.Printf("lan sync write clipboard: %v", err)
				} else {
					a.clipWatch.captureIgnoreSeq()
				}
			}
		}
		if a.panel != nil && a.panel.IsVisible() {
			a.reload()
		}
	}

	if a.panel != nil {
		a.panel.Update(applyReceived)
	} else {
		applyReceived()
	}
}

func (a *clipApp) applyLanSyncPortFromInput(raw string) {
	port, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil || port <= 0 || port > 65535 {
		port = lansync.DefaultPort
	}
	a.lanSync.portBuf = strconv.Itoa(port)
	if a.settings.LanSyncPort == port {
		return
	}
	a.settings.LanSyncPort = port
	a.persistSettings()
	a.syncLanSyncConfig()
}

func (a *clipApp) startLanSyncPairing() {
	if !a.settings.LanSyncEnabled {
		a.settings.LanSyncEnabled = true
		a.persistSettings()
		a.syncLanSyncConfig()
	}
	if a.lanSync.svc == nil || !a.lanSync.svc.Running() {
		return
	}
	if _, _, err := a.lanSync.svc.StartPairing(lansync.DefaultPairingTTL); err != nil {
		a.setStatus(locales.SettingsLanSyncPairErr(err.Error()))
	}
}

func (a *clipApp) pairWithLanPeer(addr, code string) {
	if a.lanSync.pairingBusy {
		return
	}
	addr = strings.TrimSpace(addr)
	code = strings.TrimSpace(code)
	if addr == "" {
		a.setStatus(locales.SettingsLanSyncTestEmpty())
		return
	}
	if len(code) != 6 {
		a.setStatus(locales.SettingsLanSyncPairInvalidCode())
		return
	}
	if a.lanSync.svc == nil {
		a.lanSync.svc = lansync.NewService(a.lanSyncConfig())
	}
	a.lanSync.pairingBusy = true
	svc := a.lanSync.svc
	go func() {
		peer, err := svc.PairWithPeer(addr, code)
		done := func() {
			a.lanSync.pairingBusy = false
			if err != nil {
				switch {
				case errors.Is(err, lansync.ErrPairingClosed):
					a.setStatus(locales.SettingsLanSyncPairClosed())
				case errors.Is(err, lansync.ErrInvalidCode):
					a.setStatus(locales.SettingsLanSyncPairInvalidCode())
				default:
					a.setStatus(locales.SettingsLanSyncPairErr(err.Error()))
				}
				return
			}
			a.lanSync.pairCodeBuf = ""
			a.upsertTrustedPeer(peer)
			a.setStatus(locales.SettingsLanSyncPairOK(peer.DeviceName))
		}
		if a.panel != nil {
			a.panel.Update(done)
		} else {
			done()
		}
	}()
}

func (a *clipApp) testTrustedPeer(p store.LanTrustedPeer) {
	if a.lanSync.testingPeerID != "" {
		return
	}
	if a.lanSync.svc == nil {
		a.lanSync.svc = lansync.NewService(a.lanSyncConfig())
	}
	a.lanSync.testingPeerID = p.DeviceID
	svc := a.lanSync.svc
	tp := lansync.TrustedPeer{
		DeviceID:   p.DeviceID,
		DeviceName: p.DeviceName,
		Addr:       p.Addr,
		KeyBase64:  p.KeyBase64,
		LastSeen:   p.LastSeen,
		LastSeq:    p.LastSeq,
	}
	go func() {
		res, err := svc.PingPeer(tp)
		done := func() {
			a.lanSync.testingPeerID = ""
			if err != nil {
				a.setStatus(locales.SettingsLanSyncTestErr(p.Addr, err.Error()))
				return
			}
			a.updatePeerProgress(p.DeviceID, "", time.Now().UnixMilli(), 0)
			a.setStatus(locales.SettingsLanSyncTestOK(p.Addr, res.DeviceName))
		}
		if a.panel != nil {
			a.panel.Update(done)
		} else {
			done()
		}
	}()
}

func (a *clipApp) formatLanSyncLastSeen(ms int64, msgs locales.Messages) string {
	if ms <= 0 {
		return ""
	}
	t := time.UnixMilli(ms)
	diff := time.Since(t)
	if diff < time.Minute {
		return msgs.SettingsLanSyncLastSeen(msgs.SettingsLanSyncJustNow())
	}
	return msgs.SettingsLanSyncLastSeen(t.Local().Format("01-02 15:04"))
}

func (a *clipApp) renderLanSyncSettings(c *ui.Context, msgs locales.Messages) {
	t := c.Theme()
	m := a.themeMetrics()
	if a.settings.LanSyncEnabled && a.lanSync.svc != nil && a.lanSync.svc.Running() && time.Since(a.lanSync.lastAutoScan) > 15*time.Second {
		a.lanSync.lastAutoScan = time.Now()
		a.refreshLanSyncDiscovery()
	}
	a.renderSwitchRow(c, msgs.SettingsLanSync(), msgs.SettingsLanSyncDesc(), &a.settings.LanSyncEnabled, func(bool) {
		a.persistSettings()
		a.syncLanSyncConfig()
	})
	a.renderSwitchRow(c, msgs.SettingsLanSyncWriteClip(), msgs.SettingsLanSyncWriteClipDesc(), &a.settings.LanSyncWriteClip, func(bool) {
		a.persistSettings()
	})
	a.renderSwitchRow(c, msgs.SettingsLanSyncImages(), msgs.SettingsLanSyncImagesDesc(), &a.settings.LanSyncImages, func(bool) {
		a.persistSettings()
	})
	if !a.lanSync.portLoaded {
		a.lanSync.portBuf = strconv.Itoa(a.settings.LanSyncPort)
		a.lanSync.portLoaded = true
	}

	ui.Column(c).FillWidth().Padding(2, 16, 10, 16).Gap(10).Children(func() {
		if a.lanSync.localIPsAt.IsZero() || time.Since(a.lanSync.localIPsAt) > 15*time.Second {
			a.lanSync.localIPs = lansync.LocalIPv4Addrs()
			a.lanSync.localIPsAt = time.Now()
		}
		if ips := a.lanSync.localIPs; len(ips) > 0 {
			port := a.settings.LanSyncPort
			if port <= 0 {
				port = lansync.DefaultPort
			}
			addrs := make([]string, len(ips))
			for i, ip := range ips {
				addrs[i] = ip + ":" + strconv.Itoa(port)
			}
			ui.Text(c, msgs.SettingsLanSyncLocalIPs()+": "+strings.Join(addrs, ", ")).
				FontSize(12).TextColor(t.TextMuted).Wrap()
		}

		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, msgs.SettingsLanSyncListen()).FontSize(13).TextColor(t.Text).Grow(1)
			portBox := ui.TextInputBase(c, &a.lanSync.portBuf).
				Width(88).Height(30).Padding(4, 8).Radius(m.RadiusGroup).
				FontSize(12.5).Background(t.Background).Border(1, t.Border).
				Label(msgs.SettingsLanSyncListen()).
				ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						a.activatePanelForInput()
					}
				})
			if portBox.Submitted() {
				a.applyLanSyncPortFromInput(a.lanSync.portBuf)
			}
			applyBtn := ui.ButtonBase(c).Padding(4, 10).Height(30).Center().Radius(m.ControlRadius(30)).
				Label(msgs.SettingsLanSyncPortApply()).
				Background(surfaceBg(t, false)).Border(1, t.Border)
			if applyBtn.Hovered() {
				applyBtn.Background(t.SurfaceHover)
			}
			applyBtn.OnClick(func() {
				a.applyLanSyncPortFromInput(a.lanSync.portBuf)
			}).Children(func() {
				ui.Text(c, msgs.SettingsLanSyncPortApply()).FontSize(12).FontWeight(500).TextColor(t.Text)
			})
		})

		// Pairing section
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			var pairCode string
			var pairActive bool
			if a.lanSync.svc != nil {
				pairCode, _, pairActive = a.lanSync.svc.PairingStatus()
			}
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, msgs.SettingsLanSyncPairSection()).FontSize(13).FontWeight(600).TextColor(t.Text).Grow(1)
				btnLabel := msgs.SettingsLanSyncGenCodeBtn()
				if pairActive {
					btnLabel = msgs.SettingsLanSyncStopCodeBtn()
				}
				genBtn := ui.ButtonBase(c).Padding(4, 10).Height(28).Center().Radius(m.ControlRadius(28)).
					Label(btnLabel).Background(surfaceBg(t, false)).Border(1, t.Border)
				if genBtn.Hovered() {
					genBtn.Background(t.SurfaceHover)
				}
				genBtn.OnClick(func() {
					if pairActive && a.lanSync.svc != nil {
						a.lanSync.svc.StopPairing()
					} else {
						a.startLanSyncPairing()
					}
				}).Children(func() {
					ui.Text(c, btnLabel).FontSize(12).FontWeight(500).TextColor(t.Text)
				})
			})

			if pairActive {
				ui.Box(c).FillWidth().Padding(8, 10).Radius(m.RadiusControl).
					Background(t.SurfaceHover).Border(1, t.Accent).Children(func() {
					ui.Text(c, msgs.SettingsLanSyncCodeHint(pairCode)).FontSize(12.5).FontWeight(600).TextColor(t.Accent).Wrap()
				})
			}

			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
				ui.TextInputBase(c, &a.lanSync.pairAddrBuf).
					Grow(1).Height(30).Padding(4, 8).Radius(m.RadiusGroup).
					FontSize(12).Background(t.Background).Border(1, t.Border).
					Placeholder(msgs.SettingsLanSyncPairAddrPlaceholder()).
					Label(msgs.SettingsLanSyncPairAddrPlaceholder()).
					ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown {
							a.activatePanelForInput()
						}
					})
				codeBox := ui.TextInputBase(c, &a.lanSync.pairCodeBuf).
					Width(84).Height(30).Padding(4, 8).Radius(m.RadiusGroup).
					FontSize(12).Background(t.Background).Border(1, t.Border).
					Placeholder(msgs.SettingsLanSyncPairCodePlaceholder()).
					Label(msgs.SettingsLanSyncPairCodePlaceholder()).
					ObserveInput(func(ev ui.InputEvent) {
						if ev.Kind == ui.InputPointerDown {
							a.activatePanelForInput()
						}
					})
				if codeBox.Submitted() {
					a.pairWithLanPeer(a.lanSync.pairAddrBuf, a.lanSync.pairCodeBuf)
				}
				pairBtn := ui.ButtonBase(c).Padding(4, 10).Height(30).Center().Radius(m.ControlRadius(30)).
					Label(msgs.SettingsLanSyncPairBtn()).Background(t.Accent).Border(1, t.Accent)
				pairBtn.OnClick(func() {
					a.pairWithLanPeer(a.lanSync.pairAddrBuf, a.lanSync.pairCodeBuf)
				}).Children(func() {
					ui.Text(c, msgs.SettingsLanSyncPairBtn()).FontSize(12).FontWeight(500).TextColor(t.AccentText)
				})
			})
		})

		// Discovered peers section (event-driven, one-shot scan)
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, msgs.SettingsLanSyncDiscoveredTitle()).FontSize(13).FontWeight(600).TextColor(t.Text).Grow(1)
				scanBtn := ui.ButtonBase(c).Padding(4, 10).Height(28).Center().Radius(m.ControlRadius(28)).
					Label(msgs.SettingsLanSyncScanBtn()).Background(surfaceBg(t, false)).Border(1, t.Border)
				if scanBtn.Hovered() {
					scanBtn.Background(t.SurfaceHover)
				}
				scanBtn.OnClick(func() {
					a.lanSync.lastAutoScan = time.Now()
					a.lanSync.localIPsAt = time.Time{}
					a.refreshLanSyncDiscovery()
				}).Children(func() {
					ui.Text(c, msgs.SettingsLanSyncScanBtn()).FontSize(12).FontWeight(500).TextColor(t.Text)
				})
			})
			var discovered []lansync.DiscoveredPeer
			if a.lanSync.svc != nil {
				for _, dp := range a.lanSync.svc.DiscoveredPeers() {
					alreadyTrusted := slices.ContainsFunc(a.settings.LanSyncTrustedPeers, func(tp store.LanTrustedPeer) bool {
						return tp.DeviceID == dp.DeviceID
					})
					if !alreadyTrusted {
						discovered = append(discovered, dp)
					}
				}
			}
			if len(discovered) == 0 {
				ui.Text(c, msgs.SettingsLanSyncDiscoveredEmpty()).FontSize(11.5).TextColor(t.TextMuted).Wrap()
			} else {
				for _, dp := range discovered {
					d := dp
					ui.Row(c).Key("discovered-"+d.DeviceID).FillWidth().AlignItems(ui.Center).
						Padding(6, 10).Gap(8).Radius(m.RadiusControl).
						Background(surfaceBg(t, false)).Border(1, t.Border).Children(func() {
						ui.Column(c).Grow(1).Gap(2).Children(func() {
							name := d.DeviceName
							if name == "" {
								name = d.DeviceID
							}
							if d.Pairing {
								name += " · " + msgs.SettingsLanSyncPairingBadge()
							}
							ui.Text(c, name).FontSize(12.5).FontWeight(600).TextColor(t.Text).SingleLine()
							ui.Text(c, d.Addr).FontSize(11).TextColor(t.TextMuted).SingleLine()
						})
						fillBtn := ui.ButtonBase(c).Padding(3, 8).Height(26).Center().Radius(m.ControlRadius(26)).
							Label(msgs.SettingsLanSyncFillPairBtn()).Background(t.Background).Border(1, t.Border)
						if fillBtn.Hovered() {
							fillBtn.Background(t.SurfaceHover)
						}
						fillBtn.OnClick(func() {
							a.lanSync.pairAddrBuf = d.Addr
						}).Children(func() {
							ui.Text(c, msgs.SettingsLanSyncFillPairBtn()).FontSize(11.5).TextColor(t.Text)
						})
					})
				}
			}
		})

		// Trusted peers list
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, msgs.SettingsLanSyncTrustedTitle()).FontSize(13).FontWeight(600).TextColor(t.Text)
			if len(a.settings.LanSyncTrustedPeers) == 0 {
				ui.Text(c, msgs.SettingsLanSyncTrustedEmpty()).FontSize(11.5).TextColor(t.TextMuted).Wrap()
			} else {
				for _, peer := range a.settings.LanSyncTrustedPeers {
					p := peer
					ui.Row(c).Key("trusted-"+p.DeviceID).FillWidth().AlignItems(ui.Center).
						Padding(6, 10).Gap(8).Radius(m.RadiusControl).
						Background(surfaceBg(t, false)).Border(1, t.Border).Children(func() {
						ui.Column(c).Grow(1).Gap(2).Children(func() {
							name := p.DeviceName
							if name == "" {
								name = p.DeviceID
							}
							ui.Text(c, name).FontSize(12.5).FontWeight(600).TextColor(t.Text).SingleLine()
							meta := p.Addr
							if seen := a.formatLanSyncLastSeen(p.LastSeen, msgs); seen != "" {
								meta += " · " + seen
							}
							ui.Text(c, meta).FontSize(11).TextColor(t.TextMuted).SingleLine()
						})
						testBtn := ui.ButtonBase(c).Padding(3, 8).Height(26).Center().Radius(m.ControlRadius(26)).
							Label(msgs.SettingsLanSyncTestBtn()).Background(t.Background).Border(1, t.Border)
						if testBtn.Hovered() {
							testBtn.Background(t.SurfaceHover)
						}
						testBtn.OnClick(func() {
							a.testTrustedPeer(p)
						}).Children(func() {
							ui.Text(c, msgs.SettingsLanSyncTestBtn()).FontSize(11.5).TextColor(t.Text)
						})
						rmBtn := ui.ButtonBase(c).Padding(3, 8).Height(26).Center().Radius(m.ControlRadius(26)).
							Label(msgs.SettingsLanSyncRemoveBtn()).Background(t.Background).Border(1, t.Border)
						if rmBtn.Hovered() {
							rmBtn.Background(t.SurfaceHover)
						}
						rmBtn.OnClick(func() {
							a.removeTrustedPeer(p.DeviceID)
						}).Children(func() {
							ui.Text(c, msgs.SettingsLanSyncRemoveBtn()).FontSize(11.5).TextColor(t.Danger)
						})
					})
				}
			}
		})
	})
}
