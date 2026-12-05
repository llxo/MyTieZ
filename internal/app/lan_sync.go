package app

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"log"
	"os"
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

type lanSyncState struct {
	svc         *lansync.Service
	peersBuf    string
	peersLoaded bool
	portBuf     string
	portLoaded  bool
	testing     bool

	mu              sync.Mutex
	lastRemoteHash  string
	lastRemoteUntil time.Time
}

func (s *lanSyncState) markReceived(h string) {
	if h == "" {
		return
	}
	s.mu.Lock()
	s.lastRemoteHash = h
	s.lastRemoteUntil = time.Now().Add(5 * time.Second)
	s.mu.Unlock()
}

func (s *lanSyncState) wasRecentlyReceived(h string) bool {
	if h == "" {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastRemoteHash != "" && h == s.lastRemoteHash && time.Now().Before(s.lastRemoteUntil)
}

func (a *clipApp) lanSyncConfig() lansync.Config {
	port := a.settings.LanSyncPort
	if port <= 0 || port > 65535 {
		port = lansync.DefaultPort
	}
	return lansync.Config{
		Port:      port,
		DeviceID:  a.settings.LanSyncDeviceID,
		Peers:     lansync.ParsePeers(a.settings.LanSyncPeers, port),
		OnReceive: a.onLanSyncReceive,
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

func (a *clipApp) pushItemToLanSync(id int64) {
	if !a.settings.LanSyncEnabled || a.lanSync.svc == nil || a.store == nil || id <= 0 {
		return
	}
	item, err := a.store.GetByID(id)
	if err != nil {
		return
	}
	if a.lanSync.wasRecentlyReceived(item.Hash) {
		return
	}
	var payload lansync.Payload
	switch item.Kind {
	case store.KindText, store.KindRichText, store.KindURL, store.KindCode:
		if strings.TrimSpace(item.Text) == "" {
			return
		}
		payload = lansync.Payload{
			Kind:        string(item.Kind),
			Content:     item.Text,
			HTMLContent: item.HTML,
		}
	case store.KindImage:
		if item.ImagePath == "" {
			return
		}
		raw, err := os.ReadFile(item.ImagePath)
		if err != nil || len(raw) == 0 {
			return
		}
		payload = lansync.Payload{
			Kind:        string(store.KindImage),
			ImageBase64: base64.StdEncoding.EncodeToString(raw),
		}
	default:
		return
	}
	a.lanSync.svc.Push(payload)
}

func (a *clipApp) onLanSyncReceive(p lansync.Payload) {
	if a.store == nil {
		return
	}
	opts := store.SaveOptions{
		Deduplicate: a.settings.Deduplicate,
		MaxHistory:  a.settings.MaxHistory,
		SourceApp:   p.OriginName,
	}
	var item store.ClipItem
	var err error

	switch store.ClipKind(p.Kind) {
	case store.KindImage:
		raw, decErr := base64.StdEncoding.DecodeString(p.ImageBase64)
		if decErr != nil || len(raw) == 0 {
			return
		}
		sum := sha256.Sum256(raw)
		a.lanSync.markReceived(hex.EncodeToString(sum[:]))
		item, err = a.store.SaveImage(raw, opts)
	default:
		if strings.TrimSpace(p.Content) == "" {
			return
		}
		opts.HTML = p.HTMLContent
		a.lanSync.markReceived(store.TextContentHash(p.Content, p.HTMLContent))
		item, err = a.store.SaveText(p.Content, opts)
	}
	if err != nil {
		log.Printf("lan sync save received item: %v", err)
		return
	}
	a.lanSync.markReceived(item.Hash)

	applyReceived := func() {
		a.clipWatch.markSelfCopyHash(item.Hash)
		if mygo.App.IsReady() || writeClipItemFn != nil {
			if err := writeClipItemFn(item, false); err != nil {
				log.Printf("lan sync write clipboard: %v", err)
			} else {
				a.clipWatch.captureIgnoreSeq()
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

func (a *clipApp) applyLanSyncPeersFromInput(raw string) {
	a.settings.LanSyncPeers = strings.TrimSpace(raw)
	a.persistSettings()
	a.syncLanSyncConfig()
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

func (a *clipApp) testLanSyncPeers() {
	if a.lanSync.testing {
		return
	}
	if a.lanSync.svc == nil {
		a.lanSync.svc = lansync.NewService(a.lanSyncConfig())
	}
	peers := lansync.ParsePeers(a.settings.LanSyncPeers, a.settings.LanSyncPort)
	if len(peers) == 0 {
		a.setStatus(locales.SettingsLanSyncTestEmpty())
		return
	}
	a.lanSync.testing = true
	svc := a.lanSync.svc
	go func() {
		var msg string
		for _, peer := range peers {
			res, err := svc.CheckPeer(peer)
			if err != nil {
				msg = locales.SettingsLanSyncTestErr(peer, err.Error())
				break
			}
			msg = locales.SettingsLanSyncTestOK(peer, res.DeviceName)
		}
		if a.panel != nil {
			a.panel.Update(func() {
				a.lanSync.testing = false
				a.setStatus(msg)
			})
		} else {
			a.lanSync.testing = false
			a.setStatus(msg)
		}
	}()
}

func (a *clipApp) renderLanSyncSettings(c *ui.Context, msgs locales.Messages) {
	t := c.Theme()
	m := a.themeMetrics()
	a.renderSwitchRow(c, msgs.SettingsLanSync(), msgs.SettingsLanSyncDesc(), &a.settings.LanSyncEnabled, func(bool) {
		a.persistSettings()
		a.syncLanSyncConfig()
	})
	if !a.lanSync.portLoaded {
		a.lanSync.portBuf = strconv.Itoa(a.settings.LanSyncPort)
		a.lanSync.portLoaded = true
	}
	if !a.lanSync.peersLoaded {
		a.lanSync.peersBuf = a.settings.LanSyncPeers
		a.lanSync.peersLoaded = true
	}

	ui.Column(c).FillWidth().Padding(2, 16, 10, 16).Gap(8).Children(func() {
		if ips := lansync.LocalIPv4Addrs(); len(ips) > 0 {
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
			if portBox.Changed() {
				a.applyLanSyncPortFromInput(a.lanSync.portBuf)
			}
		})

		ui.Column(c).FillWidth().Gap(4).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
				ui.Text(c, msgs.SettingsLanSyncPeers()).FontSize(13).TextColor(t.Text).Grow(1)
				btn := ui.ButtonBase(c).Padding(4, 10).Height(28).Center().Radius(m.ControlRadius(28)).
					Label(msgs.SettingsLanSyncTestBtn()).
					Background(surfaceBg(t, false)).Border(1, t.Border)
				if btn.Hovered() {
					btn.Background(t.SurfaceHover)
				}
				btn.OnClick(func() {
					a.testLanSyncPeers()
				}).Children(func() {
					ui.Text(c, msgs.SettingsLanSyncTestBtn()).FontSize(12).FontWeight(500).TextColor(t.Text)
				})
			})
			ui.Text(c, msgs.SettingsLanSyncPeersDesc()).FontSize(11.5).TextColor(t.TextMuted).Wrap()
			peersBox := ui.TextArea(c, &a.lanSync.peersBuf).
				FillWidth().Height(60).Padding(8, 10).Radius(m.RadiusControl).
				FontSize(12.5).Background(t.Background).Border(1, t.Border).
				NoWrap().
				Placeholder(msgs.SettingsLanSyncPeersPlaceholder()).
				Label(msgs.SettingsLanSyncPeers()).
				ObserveInput(func(ev ui.InputEvent) {
					if ev.Kind == ui.InputPointerDown {
						a.activatePanelForInput()
					}
				})
			if peersBox.Changed() {
				a.applyLanSyncPeersFromInput(a.lanSync.peersBuf)
			}
		})
	})
}
