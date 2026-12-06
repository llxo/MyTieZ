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

	// Bind ephemeral ports for test isolation.
	a.lanSync.svc = lansync.NewService(lansync.Config{
		Port:      0,
		DeviceID:  a.settings.LanSyncDeviceID,
		OnReceive: a.onLanSyncReceive,
	})
	b.lanSync.svc = lansync.NewService(lansync.Config{
		Port:      0,
		DeviceID:  b.settings.LanSyncDeviceID,
		OnReceive: b.onLanSyncReceive,
	})
	if err := a.lanSync.svc.Start(); err != nil {
		t.Fatalf("start a: %v", err)
	}
	defer a.stopLanSync()
	if err := b.lanSync.svc.Start(); err != nil {
		t.Fatalf("start b: %v", err)
	}
	defer b.stopLanSync()

	if err := a.lanSync.svc.UpdateConfig(lansync.Config{
		Port:      0,
		DeviceID:  a.settings.LanSyncDeviceID,
		Peers:     []string{b.lanSync.svc.Addr()},
		OnReceive: a.onLanSyncReceive,
	}); err != nil {
		t.Fatal(err)
	}
	if err := b.lanSync.svc.UpdateConfig(lansync.Config{
		Port:      0,
		DeviceID:  b.settings.LanSyncDeviceID,
		Peers:     []string{a.lanSync.svc.Addr()},
		OnReceive: b.onLanSyncReceive,
	}); err != nil {
		t.Fatal(err)
	}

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

	// Verify paused watcher stops outgoing push but still allows background receive.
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

	// Verify Settings UI renders LAN sync as a top-level group cleanly.
	a.showSettings = true
	a.expanded.lanSync = true
	tt := ui.NewTester(a.view, panelWidth, panelHeight)
	tt.SetLocale("zh-Hans")
	tt.Frame()
}
