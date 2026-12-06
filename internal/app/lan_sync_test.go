package app

import (
	"testing"
	"time"

	"mytiez/internal/lansync"
	"mytiez/internal/store"

	"github.com/egoist/mygo/ui"
)

func TestLanSyncAppRoundTripAndSettingsUI(t *testing.T) {
	stA, err := store.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer stA.Close()

	stB, err := store.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer stB.Close()

	a := newClipApp(stA, nil)
	b := newClipApp(stB, nil)
	a.settings.LanSyncEnabled = true
	a.settings.LanSyncDeviceID = "app-a"
	b.settings.LanSyncEnabled = true
	b.settings.LanSyncDeviceID = "app-b"

	a.lanSync.svc = lansync.NewService(lansync.Config{
		Port:        0,
		DeviceID:    a.settings.LanSyncDeviceID,
		DeviceName:  "App-A",
		OnReceive:   a.onLanSyncReceive,
		OnPaired:    a.onLanSyncPaired,
		OnPeerSeen:  a.onLanSyncPeerSeen,
		OnListSince: a.onLanSyncListSince,
		OnLatestSeq: a.onLanSyncLatestSeq,
	})
	b.lanSync.svc = lansync.NewService(lansync.Config{
		Port:        0,
		DeviceID:    b.settings.LanSyncDeviceID,
		DeviceName:  "App-B",
		OnReceive:   b.onLanSyncReceive,
		OnPaired:    b.onLanSyncPaired,
		OnPeerSeen:  b.onLanSyncPeerSeen,
		OnListSince: b.onLanSyncListSince,
		OnLatestSeq: b.onLanSyncLatestSeq,
	})
	if err := a.lanSync.svc.Start(); err != nil {
		t.Fatalf("start a: %v", err)
	}
	defer a.stopLanSync()
	if err := b.lanSync.svc.Start(); err != nil {
		t.Fatalf("start b: %v", err)
	}
	defer b.stopLanSync()

	// Pair A with B using 6-digit one-time pairing code.
	code, _, err := b.lanSync.svc.StartPairing(lansync.DefaultPairingTTL)
	if err != nil {
		t.Fatalf("start pairing: %v", err)
	}
	peerB, err := a.lanSync.svc.PairWithPeer(b.lanSync.svc.Addr(), code)
	if err != nil {
		t.Fatalf("pair A->B: %v", err)
	}
	a.upsertTrustedPeer(peerB)

	itemA, err := stA.SaveText("lan synced note", store.SaveOptions{Deduplicate: true, MaxHistory: 50})
	if err != nil {
		t.Fatal(err)
	}
	a.pushItemToLanSync(itemA.ID)

	deadline := time.Now().Add(2 * time.Second)
	var itemsB []store.ClipItem
	for time.Now().Before(deadline) {
		itemsB, err = stB.List("", "", 10)
		if err == nil && len(itemsB) == 1 {
			break
		}
		time.Sleep(15 * time.Millisecond)
	}
	if len(itemsB) != 1 || itemsB[0].Text != "lan synced note" {
		t.Fatalf("expected B to receive synced note, got %+v (err=%v)", itemsB, err)
	}
	if itemsB[0].OriginDeviceID != "app-a" {
		t.Fatalf("expected OriginDeviceID=app-a, got %q", itemsB[0].OriginDeviceID)
	}
	if !b.lanSync.wasRecentlyReceived(itemsB[0].Hash) {
		t.Fatalf("expected B to mark received hash to prevent re-broadcast loop")
	}

	// Verify multi-entry recent-hash buffer resists burst loop races.
	b.lanSync.markReceived("burst-1")
	b.lanSync.markReceived("burst-2")
	if !b.lanSync.wasRecentlyReceived("burst-1") || !b.lanSync.wasRecentlyReceived("burst-2") {
		t.Fatalf("expected both burst hashes to remain tracked in TTL set")
	}

	// Verify paused watcher stops outgoing push.
	a.clipWatch.paused = true
	itemPaused, err := stA.SaveText("paused-not-pushed", store.SaveOptions{Deduplicate: true, MaxHistory: 50})
	if err != nil {
		t.Fatal(err)
	}
	a.pushItemToLanSync(itemPaused.ID)
	time.Sleep(80 * time.Millisecond)
	if itemsCheck, _ := stB.List("", "", 10); len(itemsCheck) != 1 {
		t.Fatalf("expected paused device not to push outgoing items, got %d items on B", len(itemsCheck))
	}
	a.clipWatch.paused = false

	// Verify Settings UI renders LAN sync top-level group cleanly with paired device list.
	a.showSettings = true
	a.expanded.lanSync = true
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	tt.SetLocale("zh-Hans")
	tt.Frame()
}
