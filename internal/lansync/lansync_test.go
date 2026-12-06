package lansync

import (
	"bytes"
	"encoding/base64"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"
)

func TestParsePeersAndNormalize(t *testing.T) {
	got := ParsePeers("192.168.1.10, http://192.168.1.11:20000/\n192.168.1.10:19847; 10.0.0.5", DefaultPort)
	want := []string{"192.168.1.10:19847", "192.168.1.11:20000", "10.0.0.5:19847"}
	if len(got) != len(want) {
		t.Fatalf("ParsePeers length = %d, want %d (%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("ParsePeers[%d] = %q, want %q", i, got[i], want[i])
		}
	}
}

func TestNormalizeTextAndPrivateIP(t *testing.T) {
	if got := NormalizeText("a\r\nb\rc\n"); got != "a\nb\nc\n" {
		t.Fatalf("NormalizeText = %q, want %q", got, "a\nb\nc\n")
	}
	if !IsPrivateOrLocalIP(net.ParseIP("192.168.1.5")) || !IsPrivateOrLocalIP(net.ParseIP("127.0.0.1")) {
		t.Fatalf("expected RFC1918 and loopback to be allowed")
	}
	if IsPrivateOrLocalIP(net.ParseIP("8.8.8.8")) {
		t.Fatalf("expected public IP 8.8.8.8 to be rejected")
	}
	if isRemoteAddrAllowed("8.8.8.8:12345") {
		t.Fatalf("expected public RemoteAddr to be rejected")
	}
	if !isRemoteAddrAllowed("10.0.0.8:5555") {
		t.Fatalf("expected private RemoteAddr to be allowed")
	}
}

func TestPairingEncryptedPushAndSecurity(t *testing.T) {
	recB := make(chan Payload, 4)
	pairedHost := make(chan TrustedPeer, 1)

	svcA := NewService(Config{
		Port:       0,
		DeviceID:   "dev-a",
		DeviceName: "Win-A",
	})
	svcB := NewService(Config{
		Port:       0,
		DeviceID:   "dev-b",
		DeviceName: "Mac-B",
		OnReceive:  func(p Payload) { recB <- p },
		OnPaired:   func(p TrustedPeer) { pairedHost <- p },
		OnLatestSeq: func() int64 {
			return 42
		},
		OnListSince: func(afterSeq int64, limit int) []Payload {
			if afterSeq >= 42 {
				return nil
			}
			return []Payload{
				{Seq: 41, Kind: "text", Content: "older-item"},
				{Seq: 42, Kind: "text", Content: "latest-item"},
			}
		},
	})
	if err := svcA.Start(); err != nil {
		t.Fatalf("start A: %v", err)
	}
	defer svcA.Stop()
	if err := svcB.Start(); err != nil {
		t.Fatalf("start B: %v", err)
	}
	defer svcB.Stop()

	// 1. /health exposes only protocol and pairing state (no hostname/device_id).
	h, err := svcA.CheckHealth(svcB.Addr())
	if err != nil {
		t.Fatalf("CheckHealth: %v", err)
	}
	if h.Protocol != protocolVersion || h.Pairing {
		t.Fatalf("unexpected health response: %+v", h)
	}

	// 2. Pairing fails when window is closed.
	if _, err := svcA.PairWithPeer(svcB.Addr(), "123456"); err != ErrPairingClosed {
		t.Fatalf("expected ErrPairingClosed, got %v", err)
	}

	// 3. Open 60s pairing window, wrong code fails, correct code succeeds once.
	code, _, err := svcB.StartPairing(DefaultPairingTTL)
	if err != nil {
		t.Fatalf("StartPairing: %v", err)
	}
	wrongCode := "000000"
	if code == wrongCode {
		wrongCode = "999999"
	}
	if _, err := svcA.PairWithPeer(svcB.Addr(), wrongCode); err != ErrInvalidCode {
		t.Fatalf("expected ErrInvalidCode, got %v", err)
	}

	peerB, err := svcA.PairWithPeer(svcB.Addr(), code)
	if err != nil {
		t.Fatalf("PairWithPeer: %v", err)
	}
	if peerB.DeviceID != "dev-b" || peerB.DeviceName != "Mac-B" || peerB.KeyBase64 == "" {
		t.Fatalf("unexpected paired peer B: %+v", peerB)
	}
	select {
	case peerA := <-pairedHost:
		if peerA.DeviceID != "dev-a" || peerA.KeyBase64 != peerB.KeyBase64 {
			t.Fatalf("mismatched derived keys or peer info: host=%+v client=%+v", peerA, peerB)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for OnPaired callback")
	}

	// Pairing window is one-time and closed after success.
	if _, err := svcA.PairWithPeer(svcB.Addr(), code); err != ErrPairingClosed {
		t.Fatalf("expected one-time pairing window to close, got %v", err)
	}

	// 4. Authenticated ping succeeds.
	pingRes, err := svcA.PingPeer(peerB)
	if err != nil {
		t.Fatalf("PingPeer: %v", err)
	}
	if pingRes.DeviceID != "dev-b" || pingRes.LatestSeq != 42 {
		t.Fatalf("unexpected PingResponse: %+v", pingRes)
	}

	// 5. Encrypted binary push (text + image raw bytes).
	imgBytes := []byte{0x89, 0x50, 0x4e, 0x47, 1, 2, 3, 4}
	if err := svcA.Push(Payload{
		Seq:        7,
		Kind:       "image",
		ImageBytes: imgBytes,
	}); err != nil {
		t.Fatalf("Push image: %v", err)
	}
	select {
	case got := <-recB:
		if got.OriginDeviceID != "dev-a" || got.Kind != "image" || got.Seq != 7 || !bytes.Equal(got.ImageBytes, imgBytes) {
			t.Fatalf("unexpected received image payload: %+v", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("timed out waiting for encrypted image push")
	}

	// 6. Oversize payload returns ErrPayloadTooLarge.
	oversize := make([]byte, maxPayloadBytes+10)
	if err := svcA.Push(Payload{Kind: "image", ImageBytes: oversize}); err != ErrPayloadTooLarge {
		t.Fatalf("expected ErrPayloadTooLarge, got %v", err)
	}

	// 7. Authenticated FetchSince returns encrypted batch.
	sinceItems, err := svcA.FetchSince(peerB, 40, 20)
	if err != nil {
		t.Fatalf("FetchSince: %v", err)
	}
	if len(sinceItems) != 2 || sinceItems[0].Seq != 41 || sinceItems[1].Content != "latest-item" {
		t.Fatalf("unexpected FetchSince items: %+v", sinceItems)
	}

	// 8. Revoking peer immediately causes 401 Unauthorized.
	svcB.RemoveTrustedPeer("dev-a")
	if _, err := svcA.PingPeer(peerB); err != ErrUnauthorized {
		t.Fatalf("expected ErrUnauthorized after revoke, got %v", err)
	}
}

func TestReplayAndTimestampAndBruteForceProtection(t *testing.T) {
	key, _ := randomBytes(aes256KeySize)
	svc := NewService(Config{
		DeviceID: "host",
		TrustedPeers: []TrustedPeer{
			{DeviceID: "client", KeyBase64: base64.StdEncoding.EncodeToString(key)},
		},
	})

	plain, err := encodePayloadBinary(Payload{
		OriginDeviceID: "client",
		OriginName:     "Client",
		Kind:           "text",
		Content:        "hello",
		CreatedAt:      time.Now().UnixMilli(),
	})
	if err != nil {
		t.Fatal(err)
	}
	nonce, _ := randomBytes(gcmNonceSize)
	nonceB64 := base64.StdEncoding.EncodeToString(nonce)
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	ct, err := encryptAESGCM(key, nonce, plain, buildPushAAD("client", ts, nonceB64))
	if err != nil {
		t.Fatal(err)
	}

	doPush := func(remoteAddr, reqTS string) int {
		req := httptest.NewRequest(http.MethodPost, "/sync/push", bytes.NewReader(ct))
		req.RemoteAddr = remoteAddr
		req.Header.Set(headerDeviceID, "client")
		req.Header.Set(headerTimestamp, reqTS)
		req.Header.Set(headerNonce, nonceB64)
		w := httptest.NewRecorder()
		svc.handlePush(w, req)
		return w.Code
	}

	// Public IP rejected with 403.
	if code := doPush("8.8.8.8:1234", ts); code != http.StatusForbidden {
		t.Fatalf("expected 403 for public IP, got %d", code)
	}
	// Expired timestamp (>5m) rejected with 401.
	oldTS := strconv.FormatInt(time.Now().Add(-10*time.Minute).UnixMilli(), 10)
	if code := doPush("127.0.0.1:1234", oldTS); code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for stale timestamp, got %d", code)
	}
	// Fresh request succeeds.
	if code := doPush("127.0.0.1:1234", ts); code != http.StatusOK {
		t.Fatalf("expected 200 for valid push, got %d", code)
	}
	// Exact replay rejected with 401.
	if code := doPush("127.0.0.1:1234", ts); code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for replayed push, got %d", code)
	}

	// Brute-force pairing closes window after maxPairingFailures attempts.
	_, _, err = svc.StartPairing(DefaultPairingTTL)
	if err != nil {
		t.Fatal(err)
	}
	cPriv, _ := newX25519Key()
	cPub := base64.StdEncoding.EncodeToString(cPriv.PublicKey().Bytes())
	cNonce := base64.StdEncoding.EncodeToString(make([]byte, 16))
	for i := 0; i < maxPairingFailures; i++ {
		body := []byte(`{"device_id":"intruder","device_name":"X","pub_key":"` + cPub + `","nonce":"` + cNonce + `","proof":"AAAA"}`)
		req := httptest.NewRequest(http.MethodPost, "/pair", bytes.NewReader(body))
		req.RemoteAddr = "127.0.0.1:1234"
		w := httptest.NewRecorder()
		svc.handlePair(w, req)
		if w.Code != http.StatusUnauthorized {
			t.Fatalf("attempt %d: expected 401, got %d", i+1, w.Code)
		}
	}
	if _, _, active := svc.PairingStatus(); active {
		t.Fatalf("expected pairing window to lock after %d failures", maxPairingFailures)
	}
}
