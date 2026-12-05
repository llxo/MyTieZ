package lansync

import (
	"encoding/base64"
	"sync"
	"testing"
	"time"
)

func TestServicePushReceiveAndAntiLoop(t *testing.T) {
	var mu sync.Mutex
	var gotA, gotB []Payload
	chB := make(chan Payload, 4)

	svcA := NewService(Config{
		Port:       0,
		DeviceID:   "dev-a",
		DeviceName: "Desktop-A",
		OnReceive: func(p Payload) {
			mu.Lock()
			gotA = append(gotA, p)
			mu.Unlock()
		},
	})
	svcB := NewService(Config{
		Port:       0,
		DeviceID:   "dev-b",
		DeviceName: "Laptop-B",
		OnReceive: func(p Payload) {
			mu.Lock()
			gotB = append(gotB, p)
			mu.Unlock()
			chB <- p
		},
	})

	if err := svcA.Start(); err != nil {
		t.Fatalf("start svcA: %v", err)
	}
	defer svcA.Stop()
	if err := svcB.Start(); err != nil {
		t.Fatalf("start svcB: %v", err)
	}
	defer svcB.Stop()

	if err := svcA.UpdateConfig(Config{
		Port:       0,
		DeviceID:   "dev-a",
		DeviceName: "Desktop-A",
		Peers:      []string{svcB.Addr(), svcA.Addr()},
		OnReceive: func(p Payload) {
			mu.Lock()
			gotA = append(gotA, p)
			mu.Unlock()
		},
	}); err != nil {
		t.Fatalf("update svcA config: %v", err)
	}

	// Verify health check.
	health, err := svcA.CheckPeer(svcB.Addr())
	if err != nil {
		t.Fatalf("check peer B: %v", err)
	}
	if health.DeviceID != "dev-b" || health.DeviceName != "Laptop-B" || health.Protocol != protocolVersion {
		t.Fatalf("unexpected health response: %+v", health)
	}

	// Push text from A -> B (and self-address should be ignored by anti-loop).
	svcA.Push(Payload{
		Kind:    "text",
		Content: "hello from A",
	})

	select {
	case p := <-chB:
		if p.OriginDeviceID != "dev-a" || p.Content != "hello from A" || p.Kind != "text" {
			t.Fatalf("unexpected payload on B: %+v", p)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for text push on B")
	}

	// Push image from A -> B.
	rawPNG := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a}
	svcA.Push(Payload{
		Kind:        "image",
		ImageBase64: base64.StdEncoding.EncodeToString(rawPNG),
	})

	select {
	case p := <-chB:
		if p.Kind != "image" {
			t.Fatalf("expected image kind, got %q", p.Kind)
		}
		decoded, err := base64.StdEncoding.DecodeString(p.ImageBase64)
		if err != nil || string(decoded) != string(rawPNG) {
			t.Fatalf("decoded image mismatch: %v %x", err, decoded)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for image push on B")
	}

	// Give any self-push a moment, then confirm A received nothing from itself.
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if len(gotA) != 0 {
		t.Fatalf("expected anti-loop to ignore self-originated payloads, got %+v", gotA)
	}
	if len(gotB) != 2 {
		t.Fatalf("expected 2 payloads on B, got %d", len(gotB))
	}
}

func TestParseAndNormalizePeers(t *testing.T) {
	got := ParsePeers("192.168.1.10, http://192.168.1.11:20000/\n192.168.1.10; 10.0.0.5", DefaultPort)
	want := []string{"192.168.1.10:19847", "192.168.1.11:20000", "10.0.0.5:19847"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got[%d]=%q, want %q", i, got[i], want[i])
		}
	}
}
